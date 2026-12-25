package bulkoperation

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/repository"
)

type chunk struct {
	action     entity.BulkAction
	decision   entity.Decision
	now        time.Time
	issues     map[uuid.UUID]entity.Issue
	sources    map[uuid.UUID]uuid.UUID
	cycles     map[uuid.UUID]entity.Cycle
	state      entity.WorkflowState
	label      entity.Label
	labels     map[uuid.UUID][]entity.Label
	open       map[uuid.UUID][]entity.Issue
	assignable error
}

type plan struct {
	issue      entity.Issue
	version    int
	labelled   bool
	edited     bool
	leaving    bool
	timestamps *entity.StateTimestamps
	lifecycle  *entity.IssueLifecycle
	entries    []entity.Activity
	scope      []entity.CycleScopeChange
}

func (s *operationsService) process(
	ctx context.Context,
	action entity.BulkAction,
	decision entity.Decision,
	issueIDs []uuid.UUID,
) ([]entity.BulkActionOutcome, error) {
	recorded := make([]entity.BulkActionOutcome, 0, len(issueIDs))

	for _, ids := range entity.Chunks(issueIDs, entity.BulkChunkSize) {
		var outcomes []entity.BulkActionOutcome

		err := s.transactor.WithTx(ctx, func(ctx context.Context) error {
			held, err := s.hold(ctx, action, decision, ids)
			if err != nil {
				return err
			}

			if outcomes, err = s.apply(ctx, held, ids); err != nil {
				return err
			}

			if err := s.actions.RecordOutcomes(ctx, action.ID, outcomes); err != nil {
				return err
			}

			return s.actions.Advance(ctx, action.ID, len(ids))
		})
		if err != nil {
			return nil, err
		}

		recorded = append(recorded, outcomes...)
	}

	return recorded, nil
}

func (s *operationsService) hold(
	ctx context.Context,
	action entity.BulkAction,
	decision entity.Decision,
	ids []uuid.UUID,
) (*chunk, error) {
	held := &chunk{
		action:   action,
		decision: decision,
		now:      time.Now().UTC(),
		issues:   make(map[uuid.UUID]entity.Issue, len(ids)),
		cycles:   map[uuid.UUID]entity.Cycle{},
		labels:   map[uuid.UUID][]entity.Label{},
		open:     map[uuid.UUID][]entity.Issue{},
	}

	if action.Change.StateID != nil {
		states, err := s.states.ShareByIDs(ctx, []uuid.UUID{*action.Change.StateID})
		if err != nil {
			return nil, err
		}

		if len(states) > 0 {
			held.state = states[0]
		}
	}

	sources, err := s.issues.CyclesOf(ctx, action.WorkspaceID, ids, decision.Scope)
	if err != nil {
		return nil, err
	}

	held.sources = sources

	wanted := make([]uuid.UUID, 0, len(sources)+1)
	for _, cycleID := range sources {
		wanted = append(wanted, cycleID)
	}

	if action.Change.CycleID != nil {
		wanted = append(wanted, *action.Change.CycleID)
	}

	if len(wanted) > 0 {
		if held.cycles, err = s.cycles.LockByIDs(ctx, wanted); err != nil {
			return nil, err
		}
	}

	locked, err := s.issues.LockByIDs(ctx, action.WorkspaceID, ids, decision.Scope)
	if err != nil {
		return nil, err
	}

	for _, issue := range locked {
		held.issues[issue.ID] = issue
	}

	return held, s.gather(ctx, held, locked)
}

func (s *operationsService) gather(ctx context.Context, held *chunk, locked []entity.Issue) error {
	ids := make([]uuid.UUID, 0, len(locked))
	completing := make([]uuid.UUID, 0, len(locked))

	for _, issue := range locked {
		ids = append(ids, issue.ID)

		if held.state.Category == entity.StateCategoryComplete &&
			issue.State.Category != entity.StateCategoryComplete {
			completing = append(completing, issue.ID)
		}
	}

	change, workspaceID, scope := held.action.Change, held.action.WorkspaceID, held.decision.Scope

	if len(completing) > 0 {
		children, err := s.issues.ListChildrenOf(ctx, workspaceID, completing, scope)
		if err != nil {
			return err
		}

		for _, child := range entity.OpenIssues(children) {
			held.open[child.ParentIssueID] = append(held.open[child.ParentIssueID], child)
		}
	}

	if change.AssigneeID != nil {
		held.assignable = s.assignable(ctx, workspaceID, *change.AssigneeID)
	}

	if change.AddLabelID == nil {
		return nil
	}

	found, err := s.labels.ListByIDs(ctx, workspaceID, []uuid.UUID{*change.AddLabelID})
	if err != nil {
		return err
	}

	if len(found) > 0 {
		held.label = found[0]
	}

	current, err := s.issues.ListVisibleByIDs(ctx, scope, ids)
	if err != nil {
		return err
	}

	for _, issue := range current {
		held.labels[issue.ID] = issue.Labels
	}

	return nil
}

func (s *operationsService) assignable(ctx context.Context, workspaceID, accountID uuid.UUID) error {
	unsupported := entity.NewValidationError(entity.FieldError{
		Field: "assigneeId",
		Code:  entity.ValidationCodeUnsupportedValue,
	})

	if _, err := s.members.Get(ctx, workspaceID, accountID); err != nil {
		return unsupported
	}

	account, err := s.accounts.GetByID(ctx, accountID)
	if err != nil {
		return err
	}

	if account.Kind.Machine() {
		return unsupported
	}

	return nil
}

func (s *operationsService) apply(
	ctx context.Context,
	held *chunk,
	ids []uuid.UUID,
) ([]entity.BulkActionOutcome, error) {
	outcomes := make([]entity.BulkActionOutcome, 0, len(ids))
	plans := make([]plan, 0, len(ids))
	seen := make(map[uuid.UUID]bool, len(ids))

	for _, issueID := range ids {
		if seen[issueID] {
			continue
		}

		seen[issueID] = true

		outcome := entity.BulkActionOutcome{IssueID: issueID, Outcome: entity.BulkOutcomeApplied}

		issue, found := held.issues[issueID]
		if !found {
			outcome.Outcome = entity.OutcomeFor(entity.ErrIssueNotFound)
			outcomes = append(outcomes, outcome)

			continue
		}

		outcome.Reference = issue.Reference()

		planned, err := held.plan(issue)
		if err != nil {
			outcome.Outcome = entity.OutcomeFor(err)
		} else if planned.changes() {
			plans = append(plans, planned)
			held.settle(planned)
		}

		outcomes = append(outcomes, outcome)
	}

	written, err := s.write(ctx, held, plans)
	if err != nil {
		return nil, err
	}

	for i, outcome := range outcomes {
		lost := slices.ContainsFunc(plans, func(planned plan) bool {
			return planned.issue.ID == outcome.IssueID && !written[outcome.IssueID]
		})

		if lost {
			outcomes[i].Outcome = entity.OutcomeFor(entity.ErrIssueStale)
		}
	}

	return outcomes, nil
}

func (c *chunk) settle(planned plan) {
	if !planned.edited || c.state.Category != entity.StateCategoryComplete {
		return
	}

	parentID := planned.issue.ParentIssueID

	c.open[parentID] = slices.DeleteFunc(c.open[parentID], func(child entity.Issue) bool {
		return child.ID == planned.issue.ID
	})
}

func (p plan) changes() bool {
	return p.labelled || p.edited || p.lifecycle != nil
}

func (c *chunk) plan(issue entity.Issue) (plan, error) {
	planned := plan{issue: issue, version: issue.Version}

	if issue.CycleID != c.sources[issue.ID] {
		return plan{}, entity.ErrIssueStale
	}

	if c.action.Change.Lifecycle() {
		err := c.restatus(&planned)

		return planned, err
	}

	if c.action.Change.AddLabelID != nil {
		if err := c.relabel(&planned); err != nil {
			return plan{}, err
		}
	}

	err := c.edit(&planned)

	return planned, err
}

func (c *chunk) restatus(planned *plan) error {
	issue, target := planned.issue, *c.action.Change.Status

	if target == entity.IssueStatusActive && issue.Status == entity.IssueStatusPendingDeletion {
		target = entity.RestoredIssueStatus(issue.ArchivedAt)
	}

	if issue.Status == target {
		return nil
	}

	if !issue.Status.CanTransitionTo(target) {
		return entity.ErrIssueStatusTransition
	}

	lifecycle := entity.ApplyIssueStatus(target, issue.ArchivedAt, c.now)
	planned.lifecycle = &lifecycle

	c.record(planned, entity.Activity{
		Kind:      statusKind(issue.Status, lifecycle.Status),
		Field:     entity.IssueFieldStatus,
		FromValue: string(issue.Status),
		ToValue:   string(lifecycle.Status),
	})

	return nil
}

func statusKind(from, to entity.IssueStatus) entity.ActivityKind {
	switch {
	case to == entity.IssueStatusArchived && from == entity.IssueStatusActive:
		return entity.ActivityKindArchived
	case to == entity.IssueStatusPendingDeletion:
		return entity.ActivityKindDeleted
	case from == entity.IssueStatusPendingDeletion:
		return entity.ActivityKindRestored
	default:
		return entity.ActivityKindUnarchived
	}
}

func (c *chunk) relabel(planned *plan) error {
	switch {
	case c.label.ID == uuid.Nil:
		return entity.ErrLabelNotFound
	case !c.label.AppliesTo(planned.issue.TeamID):
		return entity.ErrLabelOutOfScope
	case c.label.TeamID != uuid.Nil && !c.decision.Scope.Covers(c.label.TeamID):
		return entity.ErrLabelNotFound
	}

	current := c.labels[planned.issue.ID]

	for _, held := range current {
		if held.ID == c.label.ID {
			return nil
		}

		if held.GroupID != uuid.Nil && held.GroupID == c.label.GroupID {
			return entity.NewValidationError(entity.FieldError{
				Field: "addLabelId",
				Code:  entity.ValidationCodeUnsupportedValue,
			})
		}
	}

	planned.labelled = true

	c.record(planned, entity.Activity{
		Kind:      entity.ActivityKindPropertyChanged,
		Field:     entity.IssueFieldLabels,
		FromValue: labelNames(current),
		ToValue:   labelNames(append(slices.Clone(current), c.label)),
	})

	planned.version++

	return nil
}

func labelNames(labels []entity.Label) string {
	names := make([]string, 0, len(labels))

	for _, label := range labels {
		names = append(names, label.Name)
	}

	slices.Sort(names)

	return strings.Join(names, ", ")
}

func (c *chunk) edit(planned *plan) error {
	issue, change := planned.issue, c.action.Change

	if change.StateID != nil {
		if c.state.ID == uuid.Nil || c.state.TeamID != issue.TeamID {
			return entity.ErrWorkflowStateNotFound
		}

		if open := c.open[issue.ID]; len(open) > 0 {
			return entity.IssueChildrenOpenError{Children: open}
		}

		applied := entity.ApplyStateTransition(issue.State.Category, c.state.Category, issue.StateEnteredAt, c.now)
		planned.timestamps = &applied
	}

	if change.AssigneeID != nil && c.assignable != nil {
		return c.assignable
	}

	var joining entity.Cycle

	if change.CycleID != nil {
		found, err := c.joinable(issue)
		if err != nil {
			return err
		}

		joining = found
	}

	planned.leaving = change.ClearCycle && issue.CycleID != uuid.Nil
	planned.edited = change.StateID != nil || change.Priority != nil || change.AssigneeID != nil ||
		change.ClearAssignee || change.CycleID != nil || planned.leaving

	if c.state.ID != uuid.Nil && c.state.ID != issue.State.ID {
		c.record(planned, entity.Activity{
			Kind:         entity.ActivityKindStateChanged,
			FromState:    issue.State.Name,
			ToState:      c.state.Name,
			FromCategory: issue.State.Category,
			ToCategory:   c.state.Category,
		})
	}

	if change.Priority != nil {
		c.record(planned, entity.Activity{
			Kind:      entity.ActivityKindPropertyChanged,
			Field:     entity.IssueFieldPriority,
			FromValue: string(issue.Priority),
			ToValue:   string(*change.Priority),
		})
	}

	if change.AssigneeID != nil || change.ClearAssignee {
		c.record(planned, entity.Activity{
			Kind:  entity.ActivityKindPropertyChanged,
			Field: entity.IssueFieldAssignee,
		})
	}

	if joining.ID != uuid.Nil || planned.leaving {
		c.record(planned, entity.Activity{
			Kind:      entity.ActivityKindPropertyChanged,
			Field:     entity.IssueFieldCycle,
			FromValue: cycleName(issue.CycleNumber),
			ToValue:   cycleName(joining.Number),
		})
		c.rescope(planned, joining)
	}

	return nil
}

func (c *chunk) joinable(issue entity.Issue) (entity.Cycle, error) {
	cycle := c.cycles[*c.action.Change.CycleID]

	switch {
	case cycle.WorkspaceID != c.action.WorkspaceID || !c.decision.Scope.Covers(cycle.TeamID):
		return entity.Cycle{}, entity.ErrCycleNotFound
	case cycle.TeamID != issue.TeamID:
		return entity.Cycle{}, entity.ErrCycleTeamMismatch
	case cycle.Closed():
		return entity.Cycle{}, entity.ErrCycleClosed
	default:
		return cycle, nil
	}
}

func (c *chunk) rescope(planned *plan, joining entity.Cycle) {
	if joining.ID == planned.issue.CycleID {
		return
	}

	if planned.issue.CycleID != uuid.Nil {
		c.markScope(planned, c.cycles[planned.issue.CycleID], entity.CycleScopeChangeRemoved)
	}

	if joining.ID != uuid.Nil {
		c.markScope(planned, joining, entity.CycleScopeChangeAdded)
	}
}

func (c *chunk) markScope(planned *plan, cycle entity.Cycle, kind entity.CycleScopeChangeKind) {
	if planned.issue.Waiting() || !cycle.Started(entity.Today(c.now, c.decision.Workspace.Timezone)) {
		return
	}

	planned.scope = append(planned.scope, entity.CycleScopeChange{
		CycleID:        cycle.ID,
		IssueID:        planned.issue.ID,
		Change:         kind,
		ActorAccountID: c.decision.Actor.AccountID,
		ChangedAt:      c.now,
	})
}

func cycleName(number int) string {
	if number == 0 {
		return ""
	}

	return "Cycle " + strconv.Itoa(number)
}

func (c *chunk) record(planned *plan, entry entity.Activity) {
	entry.WorkspaceID = c.action.WorkspaceID
	entry.Subject = entity.IssueSubject(planned.issue.ID)
	entry.Actor = c.decision.ActivityActor()
	entry.Version = planned.version + 1
	entry.BulkActionID = c.action.ID

	planned.entries = append(planned.entries, entry)
}

func (s *operationsService) write(
	ctx context.Context,
	held *chunk,
	plans []plan,
) (map[uuid.UUID]bool, error) {
	written := make(map[uuid.UUID]bool, len(plans))

	if err := s.writeLabels(ctx, held, plans, written); err != nil {
		return nil, err
	}

	if err := s.writeStatuses(ctx, held, plans, written); err != nil {
		return nil, err
	}

	if err := s.writeEdits(ctx, held, plans, written); err != nil {
		return nil, err
	}

	var (
		entries []entity.Activity
		scope   []entity.CycleScopeChange
	)

	for _, planned := range plans {
		if !written[planned.issue.ID] {
			continue
		}

		entries = append(entries, planned.entries...)
		scope = append(scope, planned.scope...)

		s.broadcast(ctx, planned, held.decision.Actor.AccountID)
	}

	if len(entries) > 0 {
		if err := s.activity.RecordAll(ctx, entries); err != nil {
			return nil, err
		}
	}

	if len(scope) > 0 {
		if err := s.scopeChanges.RecordAll(ctx, scope); err != nil {
			return nil, err
		}
	}

	return written, nil
}

func (s *operationsService) writeLabels(
	ctx context.Context,
	held *chunk,
	plans []plan,
	written map[uuid.UUID]bool,
) error {
	var (
		versions []repository.IssueVersion
		ids      []uuid.UUID
	)

	for _, planned := range plans {
		if planned.labelled {
			versions = append(versions, repository.IssueVersion{
				IssueID: planned.issue.ID,
				Version: planned.issue.Version,
			})
			ids = append(ids, planned.issue.ID)
		}
	}

	if len(ids) == 0 {
		return nil
	}

	stamped, err := s.issues.StampLabelsAll(ctx, versions, held.now)
	if err != nil {
		return err
	}

	mark(written, stamped)

	return s.labels.Apply(ctx, held.action.WorkspaceID, held.label, stamped)
}

func (s *operationsService) writeStatuses(
	ctx context.Context,
	held *chunk,
	plans []plan,
	written map[uuid.UUID]bool,
) error {
	var updates []repository.IssueStatusUpdate

	for _, planned := range plans {
		if planned.lifecycle != nil {
			updates = append(updates, repository.IssueStatusUpdate{
				IssueVersion: repository.IssueVersion{IssueID: planned.issue.ID, Version: planned.version},
				Lifecycle:    *planned.lifecycle,
			})
		}
	}

	if len(updates) == 0 {
		return nil
	}

	changed, err := s.issues.SetStatusAll(ctx, updates, held.now)
	if err != nil {
		return err
	}

	mark(written, changed)

	return nil
}

func (s *operationsService) writeEdits(
	ctx context.Context,
	held *chunk,
	plans []plan,
	written map[uuid.UUID]bool,
) error {
	grouped := map[bool][]repository.IssueUpdate{}

	for _, planned := range plans {
		if planned.edited {
			grouped[planned.leaving] = append(grouped[planned.leaving], repository.IssueUpdate{
				IssueVersion: repository.IssueVersion{IssueID: planned.issue.ID, Version: planned.version},
				Timestamps:   planned.timestamps,
			})
		}
	}

	change := held.action.Change

	for leaving, updates := range grouped {
		changed, err := s.issues.UpdateAll(ctx, updates, repository.IssueSharedChange{
			StateID:       change.StateID,
			Priority:      change.Priority,
			Assignee:      change.AssigneeID,
			ClearAssignee: change.ClearAssignee,
			CycleID:       change.CycleID,
			ClearCycle:    leaving,
		}, held.now)
		if err != nil {
			return err
		}

		mark(written, changed)
	}

	return nil
}

func mark(written map[uuid.UUID]bool, ids []uuid.UUID) {
	for _, id := range ids {
		written[id] = true
	}
}

func (s *operationsService) broadcast(ctx context.Context, planned plan, actorID uuid.UUID) {
	kind := entity.EventIssueUpdated
	if planned.lifecycle != nil && planned.lifecycle.Status == entity.IssueStatusPendingDeletion {
		kind = entity.EventIssueDeleted
	}

	event := entity.Event{
		WorkspaceID: planned.issue.WorkspaceID,
		Kind:        kind,
		TeamID:      planned.issue.TeamID,
		SubjectID:   planned.issue.ID,
		IssueID:     planned.issue.ID,
		ActorID:     actorID,
	}

	postgres.AfterCommit(ctx, func(ctx context.Context) { s.events.Publish(ctx, event) })
}
