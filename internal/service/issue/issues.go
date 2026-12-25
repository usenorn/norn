package issue

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/repository"
	"github.com/usenorn/norn/internal/service"
	"github.com/usenorn/norn/internal/service/agenthold"
)

type issuesService struct {
	issues       repository.Issue
	revisions    repository.IssueRevision
	templates    repository.IssueTemplate
	requests     repository.RequestKey
	states       repository.WorkflowState
	activity     repository.Activity
	labels       repository.Label
	accounts     repository.Account
	memberships  repository.Membership
	cycles       repository.Cycle
	scopeChanges repository.CycleScopeChange
	projects     repository.Project
	teams        repository.Team
	triage       repository.Triage
	notify       service.NotificationEmitter
	events       service.Events
	emitter      service.WebhookEmitter
	evidence     service.MemoryEvidenceChecks
	relations    service.IssueRelations
	followers    repository.IssueFollower
	jobs         repository.JobProducer
	gate         *agenthold.Gate
	authorizer   service.Authorizer
	transactor   repository.Transactor
}

func New(
	issues repository.Issue,
	revisions repository.IssueRevision,
	templates repository.IssueTemplate,
	requests repository.RequestKey,
	states repository.WorkflowState,
	activity repository.Activity,
	labels repository.Label,
	accounts repository.Account,
	memberships repository.Membership,
	cycles repository.Cycle,
	scopeChanges repository.CycleScopeChange,
	projects repository.Project,
	teams repository.Team,
	triage repository.Triage,
	notify service.NotificationEmitter,
	events service.Events,
	emitter service.WebhookEmitter,
	evidence service.MemoryEvidenceChecks,
	relations service.IssueRelations,
	followers repository.IssueFollower,
	jobs repository.JobProducer,
	gate *agenthold.Gate,
	authorizer service.Authorizer,
	transactor repository.Transactor,
) service.Issues {
	return &issuesService{
		issues:       issues,
		revisions:    revisions,
		templates:    templates,
		requests:     requests,
		states:       states,
		activity:     activity,
		labels:       labels,
		accounts:     accounts,
		memberships:  memberships,
		cycles:       cycles,
		scopeChanges: scopeChanges,
		projects:     projects,
		teams:        teams,
		triage:       triage,
		notify:       notify,
		events:       events,
		emitter:      emitter,
		evidence:     evidence,
		relations:    relations,
		followers:    followers,
		jobs:         jobs,
		gate:         gate,
		authorizer:   authorizer,
		transactor:   transactor,
	}
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func (s *issuesService) Create(ctx context.Context, input service.CreateIssueInput) (entity.Issue, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionManage,
		WorkspaceID: input.WorkspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Issue{}, err
	}

	if err := entity.NewValidationError(
		entity.ValidateIssueTitle("title", input.Title),
		entity.ValidateRequestKey("idempotencyKey", input.RequestKey),
	); err != nil {
		return entity.Issue{}, err
	}

	if !decision.Scope.Covers(input.TeamID) {
		return entity.Issue{}, entity.ErrTeamNotFound
	}

	state, err := s.opening(ctx, input)
	if err != nil {
		return entity.Issue{}, err
	}

	var labels []entity.Label

	if len(input.LabelIDs) > 0 {
		labels, err = s.resolveLabels(ctx, input.WorkspaceID, input.TeamID, input.LabelIDs, decision)
		if err != nil {
			return entity.Issue{}, err
		}
	}

	var joining entity.Cycle

	if input.CycleID != uuid.Nil {
		joining, err = s.cycleAccepts(ctx, input, decision)
		if err != nil {
			return entity.Issue{}, err
		}
	}

	if input.ProjectID != uuid.Nil {
		project, err := s.projects.GetByID(ctx, input.WorkspaceID, input.ProjectID)
		if err != nil {
			return entity.Issue{}, err
		}

		if project.Archived() {
			return entity.Issue{}, entity.ErrProjectArchived
		}
	}

	if input.AssigneeAccountID != uuid.Nil {
		if err := s.assignable(ctx, input.WorkspaceID, input.TeamID, input.AssigneeAccountID, decision); err != nil {
			return entity.Issue{}, err
		}
	}

	if err := s.heldCreation(ctx, decision, input); err != nil {
		return entity.Issue{}, err
	}

	if input.TemplateID != uuid.Nil {
		if err := s.shapedBy(ctx, &input); err != nil {
			return entity.Issue{}, err
		}
	}

	markdown, document, err := entity.Described(input.Description, input.DescriptionDoc)
	if err != nil {
		return entity.Issue{}, err
	}

	if err := entity.NewValidationError(
		entity.ValidateIssueDescription("description", markdown),
	); err != nil {
		return entity.Issue{}, err
	}

	arriving := entity.Issue{
		WorkspaceID:        input.WorkspaceID,
		TeamID:             input.TeamID,
		Title:              input.Title,
		Description:        markdown,
		DescriptionDoc:     document,
		Priority:           input.Priority,
		AssigneeAccountID:  input.AssigneeAccountID,
		Estimate:           input.Estimate,
		DueOn:              input.DueOn,
		CycleID:            input.CycleID,
		ProjectID:          input.ProjectID,
		State:              entity.IssueState{ID: state.ID},
		CreatedByAccountID: entity.IssueAuthor(input.Source, input.Origin, decision.Actor.AccountID),
		Origin:             input.Origin,
	}

	if arriving.Priority == "" {
		arriving.Priority = entity.IssuePriorityNone
	}

	arriving.Rank, err = s.openingRank(ctx, input.WorkspaceID)
	if err != nil {
		return entity.Issue{}, err
	}

	if err := s.route(ctx, &arriving, decision, input.Source); err != nil {
		return entity.Issue{}, err
	}

	var created entity.Issue

	claim := entity.RequestKey{
		ID:          uuid.New(),
		WorkspaceID: input.WorkspaceID,
		AccountID:   decision.Actor.AccountID,
		Scope:       entity.RequestScopeIssue,
		Key:         input.RequestKey,
		CreatedAt:   time.Now().UTC(),
	}

	err = s.transactor.WithTx(ctx, func(ctx context.Context) error {
		if claim.Key != "" {
			if err := s.requests.Claim(ctx, claim); err != nil {
				return err
			}
		}

		if _, err := s.states.ShareByIDs(ctx, []uuid.UUID{arriving.State.ID}); err != nil {
			return err
		}

		if joining.ID != uuid.Nil {
			gate, err := s.cycles.LockByID(ctx, joining.ID)
			if err != nil {
				return err
			}

			if gate.Closed() && !entity.OriginAttributed(input.Origin) {
				return entity.ErrCycleClosed
			}
		}

		created, err = s.issues.Create(ctx, arriving)
		if err != nil {
			return err
		}

		if input.ParentID != uuid.Nil {
			created, err = s.raiseUnder(ctx, created, input.ParentID, decision)
			if err != nil {
				return err
			}
		}

		if claim.Key != "" {
			if err := s.requests.Settle(ctx, input.WorkspaceID, claim.ID, created.ID); err != nil {
				return err
			}
		}

		if markdown != "" {
			if err := s.remember(ctx, created, decision, entity.RevisionSourceOf(decision.Actor.Kind, input.Source, input.Origin)); err != nil {
				return err
			}
		}

		if len(labels) > 0 {
			if err := s.labels.SetForIssue(ctx, created, labels); err != nil {
				return err
			}

			created.Labels = labels
		}

		if err := s.activity.Record(ctx, entity.Activity{
			WorkspaceID: created.WorkspaceID,
			Subject:     entity.IssueSubject(created.ID),
			Actor:       decision.ActivityActor(),
			Kind:        entity.ActivityKindCreated,
			ToState:     created.State.Name,
		}); err != nil {
			return err
		}

		if !input.Imported {
			if err := s.relations.RelateMentioned(ctx, created, markdown); err != nil {
				return err
			}
		}

		if joining.ID != uuid.Nil {
			observed := time.Now().UTC()
			today := entity.Today(observed, decision.Workspace.Timezone)

			if err := s.markScope(
				ctx, joining, created, decision, entity.CycleScopeChangeAdded, today, observed,
			); err != nil {
				return err
			}
		}

		if err := s.follow(ctx, created, decision.Actor.AccountID); err != nil {
			return err
		}

		if err := s.notifyAssigned(ctx, created, decision, created.AssigneeAccountID, uuid.Nil); err != nil {
			return err
		}

		if err := s.emit(ctx, entity.WebhookIssueCreated, created, decision); err != nil {
			return err
		}

		s.broadcast(ctx, entity.EventIssueCreated, created, decision.Actor.AccountID)

		return nil
	})
	if err != nil {
		if errors.Is(err, entity.ErrRequestKeyTaken) {
			return s.raisedBefore(ctx, claim, decision)
		}

		return entity.Issue{}, err
	}

	return created, nil
}

func (s *issuesService) opening(
	ctx context.Context,
	input service.CreateIssueInput,
) (entity.WorkflowState, error) {
	if input.StateID == uuid.Nil {
		return s.states.DefaultForTeam(ctx, input.TeamID)
	}

	states, err := s.states.ListByTeamID(ctx, input.TeamID)
	if err != nil {
		return entity.WorkflowState{}, err
	}

	for _, state := range states {
		if state.ID == input.StateID {
			return state, nil
		}
	}

	return entity.WorkflowState{}, entity.NewValidationError(entity.FieldError{
		Field: "stateId",
		Code:  entity.ValidationCodeUnsupportedValue,
	})
}

func (s *issuesService) resolveLabels(
	ctx context.Context,
	workspaceID, teamID uuid.UUID,
	ids []uuid.UUID,
	decision entity.Decision,
) ([]entity.Label, error) {
	labels, err := s.labels.ListByIDs(ctx, workspaceID, ids)
	if err != nil {
		return nil, err
	}

	if len(labels) != len(unique(ids)) {
		return nil, entity.ErrLabelNotFound
	}

	for _, label := range labels {
		if !label.AppliesTo(teamID) {
			return nil, entity.ErrLabelOutOfScope
		}

		if label.TeamID != uuid.Nil && !decision.Scope.Covers(label.TeamID) {
			return nil, entity.ErrLabelNotFound
		}
	}

	if entity.GroupedLabelConflict(labels) {
		return nil, entity.NewValidationError(entity.FieldError{
			Field: "labelIds",
			Code:  entity.ValidationCodeUnsupportedValue,
		})
	}

	return labels, nil
}

func (s *issuesService) Get(ctx context.Context, workspaceID, issueID uuid.UUID) (entity.Issue, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Issue{}, err
	}

	return s.issues.GetVisible(ctx, workspaceID, issueID, decision.Scope)
}

func (s *issuesService) GetByReference(
	ctx context.Context,
	workspaceID uuid.UUID,
	reference string,
) (entity.Issue, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Issue{}, err
	}

	parsed, err := entity.ParseIssueReference(reference)
	if err != nil {
		return entity.Issue{}, entity.NewValidationError(entity.FieldError{
			Field: "reference",
			Code:  entity.ValidationCodeMalformed,
		})
	}

	return s.issues.GetVisibleByReference(ctx, workspaceID, parsed, decision.Scope)
}

func (s *issuesService) ListByIDs(
	ctx context.Context,
	workspaceID uuid.UUID,
	issueIDs []uuid.UUID,
) ([]entity.Issue, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return nil, err
	}

	return s.issues.ListDescribedByIDs(ctx, decision.Scope, issueIDs)
}

func (s *issuesService) List(
	ctx context.Context,
	workspaceID uuid.UUID,
	input service.ListIssuesInput,
) (service.IssuePage, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return service.IssuePage{}, err
	}

	page := entity.IssuePage{
		Limit:     input.Limit,
		Statuses:  entity.RequestedIssueStatuses(input.Statuses),
		CycleID:   input.CycleID,
		ProjectID: input.ProjectID,
		Sort:      entity.DefaultIssueSort(),
		Brief:     input.Brief,
	}.Normalized()

	if input.Cursor != "" {
		cursor, err := entity.DecodeIssueQueryCursor(input.Cursor)
		if err != nil {
			return service.IssuePage{}, entity.NewValidationError(entity.FieldError{
				Field: "cursor",
				Code:  entity.ValidationCodeUnsupportedValue,
			})
		}

		page.QueryCursor = &cursor
	}

	issues, err := s.issues.ListVisible(ctx, narrowed(decision.Scope, input.TeamID), page.Lookahead())
	if err != nil {
		return service.IssuePage{}, err
	}

	if len(issues) <= page.Limit {
		return service.IssuePage{Issues: issues}, nil
	}

	issues = issues[:page.Limit]
	last := issues[len(issues)-1]

	return service.IssuePage{
		Issues: issues,
		NextCursor: entity.IssueQueryCursor{
			Keys:    entity.IssueSortKeys(last, page.Sort),
			IssueID: last.ID,
		}.Encode(),
	}, nil
}

func (s *issuesService) Update(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	input service.UpdateIssueInput,
) (entity.Issue, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Issue{}, err
	}

	if err := validateUpdate(input); err != nil {
		return entity.Issue{}, err
	}

	if err := entity.NewValidationError(
		entity.ValidateAgentReasoning("reasoning", input.Reasoning),
	); err != nil {
		return entity.Issue{}, err
	}

	written := input.Description
	documented := input.DescriptionDoc

	if written != nil || documented != nil {
		markdown, document, err := entity.Described(text(written), documented)
		if err != nil {
			return entity.Issue{}, err
		}

		written = &markdown
		documented = &document
	}

	change := entity.IssueChange{
		Title:          input.Title,
		StateID:        input.StateID,
		Description:    written,
		DescriptionDoc: documented,
		Priority:       input.Priority,
		Assignee:       input.AssigneeID,
		Estimate:       input.Estimate,
		DueOn:          input.DueOn,
		CycleID:        input.CycleID,
		ProjectID:      input.ProjectID,
		ClearAssignee:  slices.Contains(input.Clear, entity.IssueFieldAssignee),
		ClearEstimate:  slices.Contains(input.Clear, entity.IssueFieldEstimate),
		ClearDueOn:     slices.Contains(input.Clear, entity.IssueFieldDueOn),
		ClearCycle:     slices.Contains(input.Clear, entity.IssueFieldCycle),
		ClearProject:   slices.Contains(input.Clear, entity.IssueFieldProject),
	}

	change.Rank, err = s.rankBetween(ctx, workspaceID, decision, input)
	if err != nil {
		return entity.Issue{}, err
	}

	touched := change.Touched()
	if len(touched) == 0 {
		return s.Get(ctx, workspaceID, issueID)
	}

	if held, err := s.held(ctx, decision, workspaceID, issueID, input, change); err != nil || held {
		return entity.Issue{}, err
	}

	var (
		updated   entity.Issue
		completed entity.WorkflowState
	)

	err = s.transactor.WithTx(ctx, func(ctx context.Context) error {
		var chosen []entity.WorkflowState

		if change.StateID != nil {
			shared, err := s.states.ShareByIDs(ctx, []uuid.UUID{*change.StateID})
			if err != nil {
				return err
			}

			chosen = shared
		}

		gate, gated, err := s.gateCycles(ctx, workspaceID, issueID, input, decision)
		if err != nil {
			return err
		}

		issue, err := s.issues.LockByID(ctx, workspaceID, issueID, decision.Scope)
		if err != nil {
			return err
		}

		if gated && issue.CycleID != gate.from {
			return entity.ErrIssueStale
		}

		conflicts := entity.IssueConflicts(issue.FieldVersions, issue.Version, input.ExpectedVersion, touched)
		if len(conflicts) > 0 {
			return entity.IssueStaleError{Version: issue.Version, Conflicts: conflicts}
		}

		var target entity.WorkflowState

		if change.StateID != nil {
			if len(chosen) == 0 || chosen[0].TeamID != issue.TeamID {
				return entity.NewValidationError(entity.FieldError{
					Field: "stateId",
					Code:  entity.ValidationCodeUnsupportedValue,
				})
			}

			target = chosen[0]
		}

		assignee, err := s.reassigning(ctx, issue, change, decision)
		if err != nil {
			return err
		}

		var joining entity.Cycle

		if change.CycleID != nil {
			joining, err = joinable(issue, gate.held[*change.CycleID], decision)
			if err != nil {
				return err
			}
		}

		project := namePair{from: issue.ProjectName}

		if change.ProjectID != nil {
			opened, err := s.projectOpen(ctx, issue, *change.ProjectID)
			if err != nil {
				return err
			}

			if !change.ClearProject {
				project.to = opened.Name
			}
		}

		if target.Category == entity.StateCategoryComplete &&
			issue.State.Category != entity.StateCategoryComplete {
			if !input.AcknowledgeOpenChildren {
				children, err := s.issues.ListChildren(ctx, workspaceID, issueID, decision.Scope)
				if err != nil {
					return err
				}

				if open := entity.OpenIssues(children); len(open) > 0 {
					return entity.IssueChildrenOpenError{Children: open}
				}
			}
		}

		now := time.Now().UTC()

		var timestamps *entity.StateTimestamps

		if target.ID != uuid.Nil {
			applied := entity.ApplyStateTransition(
				issue.State.Category, target.Category, issue.StateEnteredAt, now,
			)
			timestamps = &applied
		}

		written, err := s.issues.Update(ctx, issueID, issue.Version, change, timestamps, now)
		if err != nil {
			return err
		}

		if change.DescriptionDoc != nil && *change.Description != issue.Description {
			if err := s.remember(ctx, written, decision, restoring(decision, input)); err != nil {
				return err
			}
		}

		if err := s.recordChanges(ctx, issue, decision, change, joining, assignee, project); err != nil {
			return err
		}

		if err := s.recordScope(ctx, issue, decision, gate.held[issue.CycleID], joining, change, now); err != nil {
			return err
		}

		if target.ID != uuid.Nil && target.ID != issue.State.ID {
			if err := s.activity.Record(ctx, entity.Activity{
				WorkspaceID:  workspaceID,
				Subject:      entity.IssueSubject(issueID),
				Actor:        decision.ActivityActor(),
				Kind:         entity.ActivityKindStateChanged,
				FromState:    issue.State.Name,
				ToState:      target.Name,
				FromCategory: issue.State.Category,
				ToCategory:   target.Category,
				Version:      issue.Version + 1,
			}); err != nil {
				return err
			}

			if err := s.notifyStateChanged(ctx, issue, decision, uuid.Nil); err != nil {
				return err
			}

			completed = target
		}

		if change.Assignee != nil && *change.Assignee != issue.AssigneeAccountID {
			if err := s.notifyAssigned(ctx, issue, decision, *change.Assignee, uuid.Nil); err != nil {
				return err
			}
		}

		refreshed, err := s.issues.WithSurroundings(ctx, written, decision.Scope)
		if err != nil {
			return err
		}

		updated = refreshed

		if !input.Imported && change.Description != nil && *change.Description != issue.Description {
			if err := s.relations.RelateMentioned(ctx, refreshed, *change.Description); err != nil {
				return err
			}
		}

		if err := s.emit(ctx, entity.WebhookIssueUpdated, refreshed, decision); err != nil {
			return err
		}

		s.broadcast(ctx, entity.EventIssueUpdated, refreshed, decision.Actor.AccountID)

		return nil
	})
	if err != nil {
		return entity.Issue{}, err
	}

	s.resumeParent(ctx, updated, completed)

	return updated, nil
}

func (s *issuesService) recordProperty(
	ctx context.Context,
	issue entity.Issue,
	decision entity.Decision,
	field, from, to string,
) error {
	return s.activity.Record(ctx, entity.Activity{
		WorkspaceID: issue.WorkspaceID,
		Subject:     entity.IssueSubject(issue.ID),
		Actor:       decision.ActivityActor(),
		Kind:        entity.ActivityKindPropertyChanged,
		Field:       field,
		FromValue:   from,
		ToValue:     to,
		Version:     issue.Version + 1,
	})
}

func (s *issuesService) SetLabels(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	input service.SetIssueLabelsInput,
) (entity.Issue, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Issue{}, err
	}

	var answered entity.Issue

	err = s.transactor.WithTx(ctx, func(ctx context.Context) error {
		locked, err := s.issues.LockByID(ctx, workspaceID, issueID, decision.Scope)
		if err != nil {
			return err
		}

		conflicts := entity.IssueConflicts(
			locked.FieldVersions, locked.Version, input.ExpectedVersion, []string{entity.IssueFieldLabels},
		)
		if len(conflicts) > 0 {
			return entity.IssueStaleError{Version: locked.Version, Conflicts: conflicts}
		}

		issue, err := s.issues.WithSurroundings(ctx, locked, decision.Scope)
		if err != nil {
			return err
		}

		labels, err := s.resolveLabels(ctx, workspaceID, issue.TeamID, input.LabelIDs, decision)
		if err != nil {
			return err
		}

		before := labelNames(issue.Labels)
		after := labelNames(labels)

		if before == after {
			answered = issue

			return nil
		}

		if err := s.labels.SetForIssue(ctx, issue, labels); err != nil {
			return err
		}

		now := time.Now().UTC()

		stamped, err := s.issues.StampLabels(ctx, issueID, locked.Version, now)
		if err != nil {
			return err
		}

		if err := s.recordProperty(
			ctx, locked, decision, entity.IssueFieldLabels, before, after,
		); err != nil {
			return err
		}

		changed, err := s.issues.WithSurroundings(ctx, stamped, decision.Scope)
		if err != nil {
			return err
		}

		answered = changed

		s.broadcast(ctx, entity.EventIssueUpdated, changed, decision.Actor.AccountID)

		return s.emit(ctx, entity.WebhookIssueUpdated, changed, decision)
	})
	if err != nil {
		return entity.Issue{}, err
	}

	return answered, nil
}

func unique(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	distinct := make([]uuid.UUID, 0, len(ids))

	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}

		seen[id] = struct{}{}
		distinct = append(distinct, id)
	}

	return distinct
}

func (s *issuesService) Progress(
	ctx context.Context,
	workspaceID uuid.UUID,
	input service.ProgressInput,
) (entity.IssueProgress, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.IssueProgress{}, err
	}

	if input.CycleID != nil {
		return s.issues.ProgressByCycle(ctx, decision.Scope, *input.CycleID)
	}

	return s.issues.ProgressByCategory(ctx, decision.Scope, input.TeamID)
}

func (s *issuesService) ProjectProgress(
	ctx context.Context,
	workspaceID, projectID uuid.UUID,
) (entity.ProjectIssueProgress, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.ProjectIssueProgress{}, err
	}

	return s.issues.ProgressByProject(ctx, decision.Scope, projectID)
}

func (s *issuesService) Activity(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	input service.ListActivityInput,
) (service.ActivityPage, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return service.ActivityPage{}, err
	}

	if err := s.issues.VisibleExists(ctx, workspaceID, issueID, decision.Scope); err != nil {
		return service.ActivityPage{}, err
	}

	page := entity.ActivityPage{Limit: input.Limit, Order: input.Order}.Normalized()

	if input.Cursor != "" {
		cursor, err := entity.DecodeActivityCursor(input.Cursor)
		if err != nil {
			return service.ActivityPage{}, entity.NewValidationError(entity.FieldError{
				Field: "cursor",
				Code:  entity.ValidationCodeUnsupportedValue,
			})
		}

		page.Cursor = &cursor
	}

	events, err := s.activity.ListBySubject(ctx, entity.IssueSubject(issueID), page.Lookahead())
	if err != nil {
		return service.ActivityPage{}, err
	}

	if len(events) <= page.Limit {
		return service.ActivityPage{Events: events}, nil
	}

	events = events[:page.Limit]

	return service.ActivityPage{
		Events:     events,
		NextCursor: events[len(events)-1].Cursor().Encode(),
	}, nil
}

func narrowed(scope entity.TeamScope, teamID *uuid.UUID) entity.TeamScope {
	if teamID == nil {
		return scope
	}

	if !scope.Covers(*teamID) {
		return entity.TeamScope{WorkspaceID: scope.WorkspaceID, TeamIDs: []uuid.UUID{}}
	}

	return entity.TeamScope{WorkspaceID: scope.WorkspaceID, TeamIDs: []uuid.UUID{*teamID}}
}

func (s *issuesService) openingRank(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	lowest, err := s.issues.LowestRank(ctx, workspaceID)
	if err != nil {
		return "", err
	}

	return entity.RankBetween("", lowest)
}

func (s *issuesService) rankBetween(
	ctx context.Context,
	workspaceID uuid.UUID,
	decision entity.Decision,
	input service.UpdateIssueInput,
) (*string, error) {
	if input.AfterIssueID == nil && input.BeforeIssueID == nil {
		return nil, nil
	}

	neighbours := make([]uuid.UUID, 0, 2)

	for _, neighbour := range []*uuid.UUID{input.AfterIssueID, input.BeforeIssueID} {
		if neighbour != nil {
			neighbours = append(neighbours, *neighbour)
		}
	}

	ranks, err := s.issues.RanksOf(ctx, workspaceID, neighbours, decision.Scope)
	if err != nil {
		return nil, err
	}

	after, err := neighbourRank(ranks, input.AfterIssueID)
	if err != nil {
		return nil, err
	}

	before, err := neighbourRank(ranks, input.BeforeIssueID)
	if err != nil {
		return nil, err
	}

	rank, err := entity.RankBetween(after, before)
	if err != nil {
		return nil, entity.NewValidationError(entity.FieldError{
			Field: "afterIssueId",
			Code:  entity.ValidationCodeUnsupportedValue,
		})
	}

	return &rank, nil
}

func neighbourRank(ranks map[uuid.UUID]string, neighbour *uuid.UUID) (string, error) {
	if neighbour == nil {
		return "", nil
	}

	rank, found := ranks[*neighbour]
	if !found {
		return "", entity.ErrIssueNotFound
	}

	return rank, nil
}

func validateUpdate(input service.UpdateIssueInput) error {
	fields := make([]entity.FieldError, 0, 5)

	if input.Title != nil {
		fields = append(fields, entity.ValidateIssueTitle("title", *input.Title))
	}

	if input.Description != nil {
		fields = append(fields, entity.ValidateIssueDescription("description", *input.Description))
	}

	if input.Priority != nil {
		fields = append(fields, entity.ValidateIssuePriority("priority", *input.Priority))
	}

	if input.Estimate != nil {
		fields = append(fields, entity.ValidateIssueEstimate("estimate", *input.Estimate))
	}

	if input.DueOn != nil {
		if _, err := time.Parse(time.DateOnly, *input.DueOn); err != nil {
			fields = append(fields, entity.FieldError{
				Field: "dueOn",
				Code:  entity.ValidationCodeMalformed,
			})
		}
	}

	for _, field := range input.Clear {
		if !slices.Contains(clearable, field) {
			fields = append(fields, entity.FieldError{
				Field: "clear",
				Code:  entity.ValidationCodeUnsupportedValue,
			})
		}
	}

	return entity.NewValidationError(fields...)
}

var clearable = []string{
	entity.IssueFieldAssignee,
	entity.IssueFieldEstimate,
	entity.IssueFieldDueOn,
	entity.IssueFieldCycle,
	entity.IssueFieldProject,
}

func (s *issuesService) assignable(
	ctx context.Context,
	workspaceID, teamID, accountID uuid.UUID,
	decision entity.Decision,
) error {
	if err := s.belongs(ctx, workspaceID, accountID); err != nil {
		return err
	}

	account, err := s.accounts.GetByID(ctx, accountID)
	if err != nil {
		return err
	}

	return takesWork(account, teamID, decision)
}

func (s *issuesService) belongs(ctx context.Context, workspaceID, accountID uuid.UUID) error {
	_, err := s.memberships.Get(ctx, workspaceID, accountID)
	if errors.Is(err, entity.ErrMembershipNotFound) {
		return unassignable()
	}

	return err
}

func takesWork(account entity.Account, teamID uuid.UUID, decision entity.Decision) error {
	if account.Kind.Machine() {
		return unassignable()
	}

	if !decision.Scope.Covers(teamID) {
		return entity.ErrIssueNotFound
	}

	return nil
}

func unassignable() error {
	return entity.NewValidationError(entity.FieldError{
		Field: "assigneeId",
		Code:  entity.ValidationCodeUnsupportedValue,
	})
}

func joinable(issue entity.Issue, cycle entity.Cycle, decision entity.Decision) (entity.Cycle, error) {
	if cycle.WorkspaceID != issue.WorkspaceID || !decision.Scope.Covers(cycle.TeamID) {
		return entity.Cycle{}, entity.ErrCycleNotFound
	}

	if cycle.TeamID != issue.TeamID {
		return entity.Cycle{}, entity.ErrCycleTeamMismatch
	}

	if cycle.Closed() {
		return entity.Cycle{}, entity.ErrCycleClosed
	}

	return cycle, nil
}

func (s *issuesService) cycleAccepts(
	ctx context.Context,
	input service.CreateIssueInput,
	decision entity.Decision,
) (entity.Cycle, error) {
	cycle, err := s.cycles.GetVisible(ctx, input.WorkspaceID, input.CycleID, decision.Scope)
	if err != nil {
		return entity.Cycle{}, err
	}

	if cycle.TeamID != input.TeamID {
		return entity.Cycle{}, entity.ErrCycleTeamMismatch
	}

	// An import carries a team's finished cycles, and finished is exactly the state a historical
	// cycle must be in, so refusing a closed one here would mean importing cycles with nothing in
	// them. The test is attribution rather than presence: an origin decoded from a request body
	// is non-nil and inert, so a nil check would hand this concession to any caller.
	if cycle.Closed() && !entity.OriginAttributed(input.Origin) {
		return entity.Cycle{}, entity.ErrCycleClosed
	}

	return cycle, nil
}

func (s *issuesService) projectOpen(
	ctx context.Context,
	issue entity.Issue,
	projectID uuid.UUID,
) (entity.Project, error) {
	project, err := s.projects.GetByID(ctx, issue.WorkspaceID, projectID)
	if err != nil {
		return entity.Project{}, err
	}

	if project.Archived() {
		return entity.Project{}, entity.ErrProjectArchived
	}

	return project, nil
}

type cycleGate struct {
	from uuid.UUID
	held map[uuid.UUID]entity.Cycle
}

func (s *issuesService) gateCycles(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	input service.UpdateIssueInput,
	decision entity.Decision,
) (cycleGate, bool, error) {
	if input.CycleID == nil && !slices.Contains(input.Clear, entity.IssueFieldCycle) {
		return cycleGate{}, false, nil
	}

	from, err := s.issues.CycleOf(ctx, workspaceID, issueID, decision.Scope)
	if err != nil {
		return cycleGate{}, false, err
	}

	wanted := []uuid.UUID{from}

	if input.CycleID != nil {
		wanted = append(wanted, *input.CycleID)
	}

	held, err := s.lockCycles(ctx, wanted)
	if err != nil {
		return cycleGate{}, false, err
	}

	return cycleGate{from: from, held: held}, true, nil
}

func (s *issuesService) shareStates(
	ctx context.Context,
	teamIDs ...uuid.UUID,
) (map[uuid.UUID][]entity.WorkflowState, error) {
	shared := map[uuid.UUID][]entity.WorkflowState{}

	for _, teamID := range entity.LockOrder(teamIDs) {
		states, err := s.states.ShareByTeamID(ctx, teamID)
		if err != nil {
			return nil, err
		}

		shared[teamID] = states
	}

	return shared, nil
}

func (s *issuesService) lockCycles(
	ctx context.Context,
	cycleIDs []uuid.UUID,
) (map[uuid.UUID]entity.Cycle, error) {
	ordered := entity.LockOrder(cycleIDs)
	if len(ordered) == 0 {
		return nil, nil
	}

	return s.cycles.LockByIDs(ctx, ordered)
}

func (s *issuesService) recordScope(
	ctx context.Context,
	issue entity.Issue,
	decision entity.Decision,
	leaving, joining entity.Cycle,
	change entity.IssueChange,
	now time.Time,
) error {
	if change.CycleID == nil && !change.ClearCycle {
		return nil
	}

	today := entity.Today(now, decision.Workspace.Timezone)

	if issue.CycleID != uuid.Nil && issue.CycleID != joining.ID {
		if err := s.markScope(ctx, leaving, issue, decision, entity.CycleScopeChangeRemoved, today, now); err != nil {
			return err
		}
	}

	if joining.ID == uuid.Nil || joining.ID == issue.CycleID {
		return nil
	}

	if joining.Closed() {
		return entity.ErrCycleClosed
	}

	return s.markScope(ctx, joining, issue, decision, entity.CycleScopeChangeAdded, today, now)
}

func (s *issuesService) markScope(
	ctx context.Context,
	cycle entity.Cycle,
	issue entity.Issue,
	decision entity.Decision,
	kind entity.CycleScopeChangeKind,
	today string,
	now time.Time,
) error {
	if issue.Waiting() || !cycle.Started(today) {
		return nil
	}

	return s.scopeChanges.Record(ctx, entity.CycleScopeChange{
		CycleID:        cycle.ID,
		IssueID:        issue.ID,
		Change:         kind,
		ActorAccountID: decision.Actor.AccountID,
		ChangedAt:      now,
	})
}

func (s *issuesService) SetParent(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	input service.SetIssueParentInput,
) (entity.Issue, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Issue{}, err
	}

	if input.ParentID != nil && *input.ParentID == issueID {
		return entity.Issue{}, entity.ErrIssueParentCycle
	}

	var reparented entity.Issue

	err = s.transactor.WithTx(ctx, func(ctx context.Context) error {
		issue, err := s.issues.LockByID(ctx, workspaceID, issueID, decision.Scope)
		if err != nil {
			return err
		}

		conflicts := entity.IssueConflicts(
			issue.FieldVersions, issue.Version, input.ExpectedVersion, []string{entity.IssueFieldParent},
		)
		if len(conflicts) > 0 {
			return entity.IssueStaleError{Version: issue.Version, Conflicts: conflicts}
		}

		depth := entity.IssueRootDepth

		var parent entity.Issue

		if input.ParentID != nil {
			parent, err = s.parentTaking(ctx, workspaceID, *input.ParentID, decision)
			if err != nil {
				return err
			}

			ancestors, err := s.issues.Ancestors(ctx, parent.ID)
			if err != nil {
				return err
			}

			if slices.Contains(ancestors, issueID) {
				return entity.ErrIssueParentCycle
			}

			height, err := s.issues.SubtreeHeight(ctx, issueID)
			if err != nil {
				return err
			}

			if !entity.FitsWithinDepth(parent.Depth, height) {
				return entity.IssueTooDeepError{
					Depth: parent.Depth + 1 + height,
					Max:   entity.IssueMaxDepth,
				}
			}

			depth = parent.Depth + 1
		}

		if issue.ParentIssueID == uuid.Nil && input.ParentID == nil {
			reparented = issue

			return nil
		}

		if input.ParentID != nil && issue.ParentIssueID == *input.ParentID {
			reparented = issue

			return nil
		}

		now := time.Now().UTC()

		filed, err := s.issues.SetParent(ctx, issueID, issue.Version, input.ParentID, depth, now)
		if err != nil {
			return err
		}

		if err := s.recordProperty(
			ctx, issue, decision, entity.IssueFieldParent, issue.ParentReference, parent.Reference(),
		); err != nil {
			return err
		}

		if err := s.recordHierarchy(
			ctx, workspaceID, issue, decision, entity.ActivityKindChildRemoved, issue.ParentIssueID,
		); err != nil {
			return err
		}

		if err := s.recordHierarchy(
			ctx, workspaceID, issue, decision, entity.ActivityKindChildAdded, parent.ID,
		); err != nil {
			return err
		}

		refreshed, err := s.issues.WithSurroundings(ctx, filed, decision.Scope)
		if err != nil {
			return err
		}

		reparented = refreshed

		s.broadcast(ctx, entity.EventIssueUpdated, refreshed, decision.Actor.AccountID)

		return s.emit(ctx, entity.WebhookIssueUpdated, refreshed, decision)
	})
	if err != nil {
		return entity.Issue{}, err
	}

	return reparented, nil
}

func (s *issuesService) parentTaking(
	ctx context.Context,
	workspaceID, parentID uuid.UUID,
	decision entity.Decision,
) (entity.Issue, error) {
	parent, err := s.issues.GetVisibleBrief(ctx, workspaceID, parentID, decision.Scope)
	if err != nil {
		return entity.Issue{}, err
	}

	if parent.Status != entity.IssueStatusActive {
		return entity.Issue{}, entity.ErrIssueParentNotActive
	}

	return parent, nil
}

func (s *issuesService) raiseUnder(
	ctx context.Context,
	child entity.Issue,
	parentID uuid.UUID,
	decision entity.Decision,
) (entity.Issue, error) {
	parent, err := s.parentTaking(ctx, child.WorkspaceID, parentID, decision)
	if err != nil {
		return entity.Issue{}, err
	}

	if !entity.FitsWithinDepth(parent.Depth, entity.IssueLeafHeight) {
		return entity.Issue{}, entity.IssueTooDeepError{Depth: parent.Depth + 1, Max: entity.IssueMaxDepth}
	}

	filed, err := s.issues.SetParent(
		ctx, child.ID, child.Version, &parentID, parent.Depth+1, time.Now().UTC(),
	)
	if err != nil {
		return entity.Issue{}, err
	}

	if err := s.recordHierarchy(
		ctx, child.WorkspaceID, child, decision, entity.ActivityKindChildAdded, parentID,
	); err != nil {
		return entity.Issue{}, err
	}

	return s.issues.WithSurroundings(ctx, filed, decision.Scope)
}

func (s *issuesService) recordHierarchy(
	ctx context.Context,
	workspaceID uuid.UUID,
	child entity.Issue,
	decision entity.Decision,
	kind entity.ActivityKind,
	onIssueID uuid.UUID,
) error {
	if onIssueID == uuid.Nil {
		return nil
	}

	entry := entity.Activity{
		WorkspaceID: workspaceID,
		Subject:     entity.IssueSubject(onIssueID),
		Actor:       decision.ActivityActor(),
		Kind:        kind,
		Field:       entity.IssueFieldChildren,
	}

	if kind == entity.ActivityKindChildAdded {
		entry.ToValue = child.Reference()
	} else {
		entry.FromValue = child.Reference()
	}

	return s.activity.Record(ctx, entry)
}

func (s *issuesService) Children(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
) ([]entity.Issue, entity.IssueProgress, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return nil, entity.IssueProgress{}, err
	}

	found, err := s.issues.GetVisibleBrief(ctx, workspaceID, issueID, decision.Scope)
	if err != nil {
		return nil, entity.IssueProgress{}, err
	}

	parent, err := s.issues.WithSurroundings(ctx, found, decision.Scope)
	if err != nil {
		return nil, entity.IssueProgress{}, err
	}

	children, err := s.issues.ListChildren(ctx, workspaceID, issueID, decision.Scope)
	if err != nil {
		return nil, entity.IssueProgress{}, err
	}

	return children, parent.Children, nil
}

func (s *issuesService) SetStatus(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	input service.SetIssueStatusInput,
) (entity.Issue, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Issue{}, err
	}

	if !input.Status.Valid() {
		return entity.Issue{}, entity.NewValidationError(entity.FieldError{
			Field: "status",
			Code:  entity.ValidationCodeUnsupportedValue,
		})
	}

	var updated entity.Issue

	err = s.transactor.WithTx(ctx, func(ctx context.Context) error {
		issue, err := s.issues.LockByID(ctx, workspaceID, issueID, decision.Scope)
		if err != nil {
			return err
		}

		target := input.Status
		if target == entity.IssueStatusActive && issue.Status == entity.IssueStatusPendingDeletion {
			target = entity.RestoredIssueStatus(issue.ArchivedAt)
		}

		if !issue.Status.CanTransitionTo(target) {
			return entity.ErrIssueStatusTransition
		}

		conflicts := entity.IssueConflicts(
			issue.FieldVersions, issue.Version, input.ExpectedVersion, []string{entity.IssueFieldStatus},
		)
		if len(conflicts) > 0 {
			return entity.IssueStaleError{Version: issue.Version, Conflicts: conflicts}
		}

		now := time.Now().UTC()
		lifecycle := entity.ApplyIssueStatus(target, issue.ArchivedAt, now)

		restated, err := s.issues.SetStatus(ctx, issueID, issue.Version, lifecycle, now)
		if err != nil {
			return err
		}

		if err := s.activity.Record(ctx, entity.Activity{
			WorkspaceID: workspaceID,
			Subject:     entity.IssueSubject(issueID),
			Actor:       decision.ActivityActor(),
			Kind:        statusActivityKind(issue.Status, lifecycle.Status),
			Field:       entity.IssueFieldStatus,
			FromValue:   string(issue.Status),
			ToValue:     string(lifecycle.Status),
			Version:     issue.Version + 1,
		}); err != nil {
			return err
		}

		if lifecycle.Status == entity.IssueStatusPendingDeletion {
			if err := s.jobs.EnqueueIssuePurge(
				ctx,
				entity.IssuePurgePayload{IssueID: issueID, WorkspaceID: workspaceID},
				*lifecycle.PurgeAfter,
			); err != nil {
				return err
			}
		}

		refreshed, err := s.issues.WithSurroundings(ctx, restated, decision.Scope)
		if err != nil {
			return err
		}

		updated = refreshed

		s.broadcast(ctx, statusEventKind(issue.Status, refreshed.Status), refreshed, decision.Actor.AccountID)

		return s.emit(ctx, entity.WebhookIssueStatusChanged, refreshed, decision)
	})
	if err != nil {
		return entity.Issue{}, err
	}

	return updated, nil
}

func (s *issuesService) Purge(ctx context.Context, workspaceID, issueID uuid.UUID) error {
	return s.transactor.WithTx(ctx, func(ctx context.Context) error {
		purged, err := s.issues.GetVisible(ctx, workspaceID, issueID, entity.TeamScope{
			WorkspaceID:    workspaceID,
			AllTeams:       true,
			IncludePrivate: true,
		})
		if err != nil {
			if errors.Is(err, entity.ErrIssueNotFound) {
				return nil
			}

			return err
		}

		if err := s.issues.Purge(ctx, issueID, time.Now().UTC()); err != nil {
			return err
		}

		return s.emit(ctx, entity.WebhookIssueDeleted, purged, entity.Decision{})
	})
}

func statusEventKind(from, to entity.IssueStatus) entity.EventKind {
	switch {
	case to == entity.IssueStatusPendingDeletion:
		return entity.EventIssueDeleted
	case from == entity.IssueStatusPendingDeletion:
		return entity.EventIssueCreated
	default:
		return entity.EventIssueUpdated
	}
}

func statusActivityKind(from, to entity.IssueStatus) entity.ActivityKind {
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

func (s *issuesService) MoveToTeam(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	input service.MoveIssueInput,
) (entity.Issue, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Issue{}, err
	}

	if input.TeamID == uuid.Nil {
		return entity.Issue{}, entity.NewValidationError(entity.FieldError{
			Field: "teamId",
			Code:  entity.ValidationCodeRequired,
		})
	}

	if !decision.Scope.Covers(input.TeamID) {
		return entity.Issue{}, entity.ErrTeamNotFound
	}

	var moved entity.Issue

	err = s.transactor.WithTx(ctx, func(ctx context.Context) error {
		observed, err := s.issues.GetVisibleBrief(ctx, workspaceID, issueID, decision.Scope)
		if err != nil {
			return err
		}

		shared, err := s.shareStates(ctx, observed.TeamID, input.TeamID)
		if err != nil {
			return err
		}

		held, err := s.lockCycles(ctx, []uuid.UUID{observed.CycleID})
		if err != nil {
			return err
		}

		issue, err := s.issues.LockByID(ctx, workspaceID, issueID, decision.Scope)
		if err != nil {
			return err
		}

		if issue.TeamID != observed.TeamID || issue.CycleID != observed.CycleID {
			return entity.ErrIssueStale
		}

		if issue.TeamID == input.TeamID {
			return entity.ErrIssueAlreadyOnTeam
		}

		conflicts := entity.IssueConflicts(
			issue.FieldVersions, issue.Version, input.ExpectedVersion, []string{entity.IssueFieldTeam},
		)
		if len(conflicts) > 0 {
			return entity.IssueStaleError{Version: issue.Version, Conflicts: conflicts}
		}

		labelled, err := s.issues.WithSurroundings(ctx, issue, decision.Scope)
		if err != nil {
			return err
		}

		stranded := entity.LabelsOutOfScope(labelled.Labels, input.TeamID)
		if len(stranded) > 0 && !input.AcknowledgeLabelLoss {
			return entity.IssueLabelsOutOfScopeError{Labels: stranded}
		}

		target, found := entity.CounterpartState(shared[input.TeamID], issue.State.Category)
		if !found {
			return entity.ErrIssueDestinationIncapable
		}

		now := time.Now().UTC()
		timestamps := entity.ApplyStateTransition(
			issue.State.Category, target.Category, issue.StateEnteredAt, now,
		)

		relocated, err := s.issues.MoveToTeam(
			ctx, issueID, issue.Version, input.TeamID, target.ID, timestamps, now,
		)
		if err != nil {
			return err
		}

		if err := s.recordScope(
			ctx, issue, decision, held[issue.CycleID], entity.Cycle{}, entity.IssueChange{ClearCycle: true}, now,
		); err != nil {
			return err
		}

		refreshed, err := s.issues.WithSurroundings(ctx, relocated, decision.Scope)
		if err != nil {
			return err
		}

		if err := s.activity.Record(ctx, entity.Activity{
			WorkspaceID: workspaceID,
			Subject:     entity.IssueSubject(issueID),
			Actor:       decision.ActivityActor(),
			Kind:        entity.ActivityKindTeamMoved,
			Field:       entity.IssueFieldTeam,
			FromValue:   issue.TeamKey,
			ToValue:     refreshed.TeamKey,
			Version:     issue.Version + 1,
		}); err != nil {
			return err
		}

		if err := s.notifyStateChanged(ctx, issue, decision, uuid.Nil); err != nil {
			return err
		}

		if err := s.activity.Record(ctx, entity.Activity{
			WorkspaceID:  workspaceID,
			Subject:      entity.IssueSubject(issueID),
			Actor:        decision.ActivityActor(),
			Kind:         entity.ActivityKindStateChanged,
			FromState:    issue.State.Name,
			ToState:      target.Name,
			FromCategory: issue.State.Category,
			ToCategory:   target.Category,
			Version:      issue.Version + 1,
		}); err != nil {
			return err
		}

		moved = refreshed

		s.broadcast(ctx, entity.EventIssueUpdated, refreshed, decision.Actor.AccountID)
		s.departed(ctx, issue, decision.Actor.AccountID)

		return s.emit(ctx, entity.WebhookIssueUpdated, refreshed, decision)
	})
	if err != nil {
		return entity.Issue{}, err
	}

	return moved, nil
}

func (s *issuesService) recordChanges(
	ctx context.Context,
	issue entity.Issue,
	decision entity.Decision,
	change entity.IssueChange,
	joining entity.Cycle,
	assignee, project namePair,
) error {
	changes := []struct {
		field string
		from  string
		to    string
		when  bool
	}{
		{entity.IssueFieldTitle, issue.Title, deref(change.Title), change.Title != nil && *change.Title != issue.Title},
		{entity.IssueFieldDescription, "", "", change.Description != nil && *change.Description != issue.Description},
		{entity.IssueFieldPriority, string(issue.Priority), priorityOf(change.Priority), change.Priority != nil && *change.Priority != issue.Priority},
		{entity.IssueFieldEstimate, estimateOf(issue.Estimate), estimateChange(change), change.Estimate != nil || change.ClearEstimate},
		{entity.IssueFieldDueOn, issue.DueOn, dueChange(change), change.DueOn != nil || change.ClearDueOn},
		{entity.IssueFieldAssignee, assignee.from, assignee.to, change.Assignee != nil || change.ClearAssignee},
		{entity.IssueFieldCycle, cycleName(issue.CycleNumber), cycleChange(change, joining), change.CycleID != nil || change.ClearCycle},
		{entity.IssueFieldProject, project.from, project.to, change.ProjectID != nil || change.ClearProject},
	}

	for _, entry := range changes {
		if !entry.when {
			continue
		}

		if err := s.recordProperty(ctx, issue, decision, entry.field, entry.from, entry.to); err != nil {
			return err
		}
	}

	return nil
}

type namePair struct {
	from string
	to   string
}

func (s *issuesService) reassigning(
	ctx context.Context,
	issue entity.Issue,
	change entity.IssueChange,
	decision entity.Decision,
) (namePair, error) {
	if change.Assignee == nil && !change.ClearAssignee {
		return namePair{}, nil
	}

	wanted := make([]uuid.UUID, 0, 2)

	if issue.AssigneeAccountID != uuid.Nil {
		wanted = append(wanted, issue.AssigneeAccountID)
	}

	if change.Assignee != nil {
		if err := s.belongs(ctx, issue.WorkspaceID, *change.Assignee); err != nil {
			return namePair{}, err
		}

		wanted = append(wanted, *change.Assignee)
	}

	if len(wanted) == 0 {
		return namePair{}, nil
	}

	accounts, err := s.accounts.ListByIDs(ctx, wanted)
	if err != nil {
		return namePair{}, err
	}

	named := make(map[uuid.UUID]entity.Account, len(accounts))
	for _, account := range accounts {
		named[account.ID] = account
	}

	pair := namePair{from: named[issue.AssigneeAccountID].DisplayName}

	if change.Assignee == nil {
		return pair, nil
	}

	assignee, found := named[*change.Assignee]
	if !found {
		return namePair{}, entity.ErrAccountNotFound
	}

	if err := takesWork(assignee, issue.TeamID, decision); err != nil {
		return namePair{}, err
	}

	if !change.ClearAssignee {
		pair.to = assignee.DisplayName
	}

	return pair, nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func priorityOf(value *entity.IssuePriority) string {
	if value == nil {
		return ""
	}

	return string(*value)
}

func estimateOf(estimate int) string {
	if estimate == 0 {
		return ""
	}

	return strconv.Itoa(estimate)
}

func estimateChange(change entity.IssueChange) string {
	if change.Estimate == nil {
		return ""
	}

	return strconv.Itoa(*change.Estimate)
}

func dueChange(change entity.IssueChange) string {
	if change.DueOn == nil {
		return ""
	}

	return *change.DueOn
}

func cycleName(number int) string {
	if number == 0 {
		return ""
	}

	return "Cycle " + strconv.Itoa(number)
}

func cycleChange(change entity.IssueChange, joining entity.Cycle) string {
	if change.CycleID == nil {
		return ""
	}

	return cycleName(joining.Number)
}

func labelNames(labels []entity.Label) string {
	names := make([]string, 0, len(labels))

	for _, label := range labels {
		names = append(names, label.Name)
	}

	slices.Sort(names)

	return strings.Join(names, ", ")
}

func restoring(decision entity.Decision, input service.UpdateIssueInput) entity.RevisionSource {
	if input.Restoring {
		return entity.RevisionSourceRestore
	}

	return entity.RevisionSourceOf(decision.Actor.Kind, "", nil)
}

func (s *issuesService) raisedBefore(
	ctx context.Context,
	claim entity.RequestKey,
	decision entity.Decision,
) (entity.Issue, error) {
	held, err := s.requests.Find(ctx, claim)
	if err != nil {
		return entity.Issue{}, err
	}

	if held.IssueID == uuid.Nil {
		return entity.Issue{}, entity.ErrRequestKeyTaken
	}

	return s.issues.GetVisible(ctx, claim.WorkspaceID, held.IssueID, decision.Scope)
}
