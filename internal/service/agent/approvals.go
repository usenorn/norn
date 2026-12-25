package agent

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/pkg/identity"
	"github.com/usenorn/norn/internal/service"
)

func (s *agentsService) Settings(
	ctx context.Context,
	workspaceID, teamID uuid.UUID,
) (entity.AgentSettings, error) {
	if _, err := s.scopedTeam(ctx, workspaceID, teamID, entity.ActionRead); err != nil {
		return entity.AgentSettings{}, err
	}

	return s.settings.Settings(ctx, workspaceID, teamID)
}

func (s *agentsService) Configure(
	ctx context.Context,
	input service.ConfigureAgentInput,
) (entity.AgentSettings, error) {
	if _, err := s.scopedTeam(ctx, input.WorkspaceID, input.TeamID, entity.ActionManage); err != nil {
		return entity.AgentSettings{}, err
	}

	if err := entity.NewValidationError(
		entity.ValidateAgentHold("holdComments", input.HoldComments),
		entity.ValidateAgentHold("holdStateChanges", input.HoldStateChanges),
		entity.ValidateAgentHold("holdIssueEdits", input.HoldIssueEdits),
		entity.ValidateAgentHold("holdIssueCreation", input.HoldIssueCreation),
	); err != nil {
		return entity.AgentSettings{}, err
	}

	return s.settings.Upsert(ctx, entity.AgentSettings{
		TeamID:            input.TeamID,
		WorkspaceID:       input.WorkspaceID,
		HoldComments:      input.HoldComments,
		HoldStateChanges:  input.HoldStateChanges,
		HoldIssueEdits:    input.HoldIssueEdits,
		HoldIssueCreation: input.HoldIssueCreation,
	})
}

func (s *agentsService) WorkspaceSettings(
	ctx context.Context,
	workspaceID uuid.UUID,
) (entity.WorkspaceAgentSettings, error) {
	if _, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceKnowledge,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
	}); err != nil {
		return entity.WorkspaceAgentSettings{}, err
	}

	return s.workspace.Settings(ctx, workspaceID)
}

func (s *agentsService) ConfigureWorkspace(
	ctx context.Context,
	input service.ConfigureWorkspaceAgentsInput,
) (entity.WorkspaceAgentSettings, error) {
	if _, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceWorkspace,
		Action:      entity.ActionManage,
		WorkspaceID: input.WorkspaceID,
	}); err != nil {
		return entity.WorkspaceAgentSettings{}, err
	}

	if err := entity.NewValidationError(
		entity.ValidateAgentHold("holdDocWrites", input.HoldDocWrites),
	); err != nil {
		return entity.WorkspaceAgentSettings{}, err
	}

	return s.workspace.Upsert(ctx, entity.WorkspaceAgentSettings{
		WorkspaceID:   input.WorkspaceID,
		HoldDocWrites: input.HoldDocWrites,
	})
}

func covers(scope entity.TeamScope, proposal entity.AgentProposal) bool {
	return proposal.TeamID == uuid.Nil || scope.Covers(proposal.TeamID)
}

func (s *agentsService) scopedTeam(
	ctx context.Context,
	workspaceID, teamID uuid.UUID,
	action entity.Action,
) (entity.Team, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceTeam,
		Action:      action,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Team{}, err
	}

	team, err := s.teams.GetByID(ctx, teamID)
	if err != nil {
		return entity.Team{}, err
	}

	if team.WorkspaceID != workspaceID || !decision.Scope.Covers(team.ID) {
		return entity.Team{}, entity.ErrTeamNotFound
	}

	return team, nil
}

func (s *agentsService) Waiting(
	ctx context.Context,
	workspaceID uuid.UUID,
) ([]service.WaitingProposal, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return nil, err
	}

	if decision.Role != entity.MembershipRoleAdmin {
		return nil, entity.ErrAccountForbidden
	}

	waiting, err := s.proposals.ListWaiting(ctx, workspaceID, entity.ActivityPageMaxSize)
	if err != nil {
		return nil, err
	}

	reachable := make([]entity.AgentProposal, 0, len(waiting))

	for _, proposal := range waiting {
		if !covers(decision.Scope, proposal) {
			continue
		}

		reachable = append(reachable, proposal)
	}

	return s.contexts(ctx, workspaceID, reachable), nil
}

type proposalSurroundings struct {
	teams     map[uuid.UUID]entity.Team
	docs      map[uuid.UUID]entity.Doc
	issues    map[uuid.UUID]entity.Issue
	questions map[uuid.UUID][]entity.IssueQuestion
	states    map[uuid.UUID]entity.WorkflowState
}

func (s *agentsService) contexts(
	ctx context.Context,
	workspaceID uuid.UUID,
	proposals []entity.AgentProposal,
) []service.WaitingProposal {
	around := s.surroundings(ctx, workspaceID, proposals)
	waiting := make([]service.WaitingProposal, 0, len(proposals))

	for _, proposal := range proposals {
		shown := service.WaitingProposal{
			Proposal: proposal,
			Team:     around.teams[proposal.TeamID],
			Doc:      around.docs[proposal.DocID],
		}

		if proposal.DocID != uuid.Nil && shown.Doc.ID == uuid.Nil {
			unseen(ctx, "doc", proposal, entity.ErrDocNotFound)
		}

		issue, found := around.issues[proposal.IssueID]

		switch {
		case found:
			shown.Issue = issue
			shown.Questions = entity.UnansweredQuestions(around.questions[issue.ID])

			if proposal.Change.StateID != nil {
				if state := around.states[*proposal.Change.StateID]; state.TeamID == issue.TeamID {
					shown.State = state
				}
			}
		case proposal.IssueID != uuid.Nil:
			unseen(ctx, "issue", proposal, entity.ErrIssueNotFound)
		}

		waiting = append(waiting, shown)
	}

	return waiting
}

func (s *agentsService) surroundings(
	ctx context.Context,
	workspaceID uuid.UUID,
	proposals []entity.AgentProposal,
) proposalSurroundings {
	around := proposalSurroundings{
		teams:     map[uuid.UUID]entity.Team{},
		docs:      map[uuid.UUID]entity.Doc{},
		issues:    map[uuid.UUID]entity.Issue{},
		questions: map[uuid.UUID][]entity.IssueQuestion{},
		states:    map[uuid.UUID]entity.WorkflowState{},
	}

	if teamIDs := named(proposals, func(p entity.AgentProposal) uuid.UUID { return p.TeamID }); len(teamIDs) > 0 {
		teams, err := s.teams.ListByIDs(ctx, teamIDs)
		unread(ctx, "teams", err)

		for _, team := range teams {
			around.teams[team.ID] = team
		}
	}

	if docIDs := named(proposals, func(p entity.AgentProposal) uuid.UUID { return p.DocID }); len(docIDs) > 0 {
		docs, err := s.docs.ListByIDs(ctx, workspaceID, docIDs)
		unread(ctx, "docs", err)

		for _, doc := range docs {
			around.docs[doc.ID] = doc
		}
	}

	issueIDs := named(proposals, func(p entity.AgentProposal) uuid.UUID { return p.IssueID })
	if len(issueIDs) == 0 {
		return around
	}

	issues, err := s.issues.ListByIDs(ctx, workspaceID, issueIDs)
	unread(ctx, "issues", err)

	if len(issues) == 0 {
		return around
	}

	for _, issue := range issues {
		around.issues[issue.ID] = issue
	}

	asked, err := s.questions.ListByIssues(ctx, workspaceID, issueIDs)
	unread(ctx, "questions", err)

	for _, question := range asked {
		around.questions[question.IssueID] = append(around.questions[question.IssueID], question)
	}

	teamIDs := named(proposals, func(p entity.AgentProposal) uuid.UUID {
		if p.Change.StateID == nil || *p.Change.StateID == uuid.Nil {
			return uuid.Nil
		}

		return around.issues[p.IssueID].TeamID
	})
	if len(teamIDs) == 0 {
		return around
	}

	states, err := s.states.ListByTeamIDs(ctx, teamIDs)
	unread(ctx, "states", err)

	for _, state := range states {
		around.states[state.ID] = state
	}

	return around
}

func named(proposals []entity.AgentProposal, id func(entity.AgentProposal) uuid.UUID) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(proposals))

	for _, proposal := range proposals {
		if found := id(proposal); found != uuid.Nil && !slices.Contains(ids, found) {
			ids = append(ids, found)
		}
	}

	return ids
}

func unread(ctx context.Context, what string, err error) {
	if err == nil {
		return
	}

	logging.From(ctx).WarnContext(
		ctx,
		"reading what held proposals belong to failed, so the approver sees less of it",
		"missing", what,
		"error", err.Error(),
	)
}

func unseen(ctx context.Context, what string, proposal entity.AgentProposal, err error) {
	logging.From(ctx).WarnContext(
		ctx,
		"what a held proposal belongs to cannot be read, so the approver sees less of it",
		"missing", what,
		"proposal_id", proposal.ID.String(),
		"error", err.Error(),
	)
}

func (s *agentsService) Approve(
	ctx context.Context,
	workspaceID, proposalID uuid.UUID,
	accepted []entity.ChangePart,
) (entity.AgentProposal, error) {
	decision, proposal, err := s.decidable(ctx, workspaceID, proposalID)
	if err != nil {
		return entity.AgentProposal{}, err
	}

	if proposal.Action.OnDoc() && len(accepted) > 0 {
		return entity.AgentProposal{}, entity.NewValidationError(entity.FieldError{
			Field: "accept",
			Code:  entity.ValidationCodeUnsupportedValue,
		})
	}

	agent, err := s.agents.GetByID(ctx, workspaceID, proposal.AgentID)
	if err != nil {
		return entity.AgentProposal{}, err
	}

	if agent.Disabled() {
		return entity.AgentProposal{}, entity.ErrAgentDisabled
	}

	now := time.Now().UTC()

	if err := s.proposals.Settle(
		ctx, proposal.ID, entity.AgentProposalApplied, decision.Actor.AccountID, now, "",
	); err != nil {
		return entity.AgentProposal{}, err
	}

	proposal.Change = proposal.Change.Only(accepted)

	if err := s.apply(ctx, agent, proposal, decision.Actor.AccountID); err != nil {
		if settled := s.proposals.Settle(
			ctx, proposal.ID, entity.AgentProposalFailed, decision.Actor.AccountID, now, err.Error(),
		); settled != nil && !errors.Is(settled, entity.ErrAgentProposalSettled) {
			return entity.AgentProposal{}, settled
		}

		return s.proposals.GetByID(ctx, workspaceID, proposal.ID)
	}

	s.recordDecision(ctx, workspaceID, proposal, entity.AgentProposalApplied)

	return s.proposals.GetByID(ctx, workspaceID, proposal.ID)
}

func partsTaken(accepted []entity.ChangePart) string {
	if len(accepted) == 0 {
		return "all"
	}

	named := make([]string, 0, len(accepted))
	for _, part := range accepted {
		named = append(named, string(part))
	}

	return strings.Join(named, ",")
}

func (s *agentsService) Reject(
	ctx context.Context,
	workspaceID, proposalID uuid.UUID,
) (entity.AgentProposal, error) {
	decision, proposal, err := s.decidable(ctx, workspaceID, proposalID)
	if err != nil {
		return entity.AgentProposal{}, err
	}

	if err := s.proposals.Settle(
		ctx, proposal.ID, entity.AgentProposalRejected,
		decision.Actor.AccountID, time.Now().UTC(), "",
	); err != nil {
		return entity.AgentProposal{}, err
	}

	s.recordDecision(ctx, workspaceID, proposal, entity.AgentProposalRejected)

	return s.proposals.GetByID(ctx, workspaceID, proposal.ID)
}

func (s *agentsService) recordDecision(
	ctx context.Context,
	workspaceID uuid.UUID,
	proposal entity.AgentProposal,
	outcome entity.AgentProposalStatus,
) {
	s.audit.Record(ctx, entity.AuditEntry{
		WorkspaceID:  workspaceID,
		Action:       entity.AuditAgentProposal,
		ResourceKind: string(entity.ResourceAgent),
		ResourceID:   proposal.AgentID,
		Detail: map[string]string{
			"proposal_id": proposal.ID.String(),
			"outcome":     string(outcome),
			"parts":       partsTaken(proposal.Change.Parts()),
		},
	})
}

func (s *agentsService) decidable(
	ctx context.Context,
	workspaceID, proposalID uuid.UUID,
) (entity.Decision, entity.AgentProposal, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.Decision{}, entity.AgentProposal{}, err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return entity.Decision{}, entity.AgentProposal{}, entity.ErrAPITokenMintForbidden
	}

	if decision.Role != entity.MembershipRoleAdmin {
		return entity.Decision{}, entity.AgentProposal{}, entity.ErrAccountForbidden
	}

	proposal, err := s.proposals.GetByID(ctx, workspaceID, proposalID)
	if err != nil {
		return entity.Decision{}, entity.AgentProposal{}, err
	}

	if !covers(decision.Scope, proposal) {
		return entity.Decision{}, entity.AgentProposal{}, entity.ErrAgentProposalNotFound
	}

	if proposal.Status.Settled() {
		return entity.Decision{}, entity.AgentProposal{}, entity.ErrAgentProposalSettled
	}

	return decision, proposal, nil
}

func (s *agentsService) apply(
	ctx context.Context,
	agent entity.Agent,
	proposal entity.AgentProposal,
	approver uuid.UUID,
) error {
	acting := identity.WithApproval(identity.WithActor(ctx, agent.Attribute(entity.Actor{
		Kind:           entity.ActorKindAgent,
		AccountID:      agent.AccountID,
		AgentAllowance: agent.Allowance(),
		Grants: entity.APITokenGrants{{
			WorkspaceID: proposal.WorkspaceID,
			AllTeams:    true,
		}},
		Scopes: proposal.Action.Scopes(),
	})), approver)

	switch proposal.Action {
	case entity.AgentActionComment:
		_, err := s.comments.Post(
			acting,
			proposal.WorkspaceID,
			proposal.IssueID,
			service.PostCommentInput{Body: proposal.Change.Body},
		)

		return err
	case entity.AgentActionIssueCreate:
		_, err := s.issues.Create(acting, creationFrom(proposal))

		return err
	case entity.AgentActionStateChange, entity.AgentActionIssueEdit:
		_, err := s.issues.Update(
			acting,
			proposal.WorkspaceID,
			proposal.IssueID,
			service.UpdateIssueInput{
				ExpectedVersion: proposal.Change.ExpectedVersion,
				StateID:         proposal.Change.StateID,
				Title:           proposal.Change.Title,
				Description:     proposal.Change.Description,
				Priority:        proposal.Change.Priority,
				AssigneeID:      proposal.Change.AssigneeID,
				Estimate:        proposal.Change.Estimate,
				DueOn:           proposal.Change.DueOn,
				CycleID:         proposal.Change.CycleID,
				ProjectID:       proposal.Change.ProjectID,
				Clear:           proposal.Change.Clear,
			},
		)

		return err
	case entity.AgentActionDocCreate, entity.AgentActionDocEdit:
		return s.applyDoc(acting, proposal)
	default:
		return entity.ErrAgentProposalNotFound
	}
}

func (s *agentsService) applyDoc(acting context.Context, proposal entity.AgentProposal) error {
	change := proposal.Change.Doc
	if change == nil {
		return entity.ErrAgentProposalNotFound
	}

	if proposal.Action == entity.AgentActionDocCreate {
		_, err := s.docs.Create(acting, proposal.WorkspaceID, service.CreateDocInput{
			Title:    change.Title,
			Markdown: change.Markdown,
			ParentID: change.ParentID,
			Audience: change.Audience(),
		})

		return err
	}

	_, err := s.docs.Update(acting, proposal.WorkspaceID, proposal.DocID, service.UpdateDocInput{
		ExpectedVersion: proposal.Change.ExpectedVersion,
		Title:           &change.Title,
		Markdown:        &change.Markdown,
	})

	return err
}

func creationFrom(proposal entity.AgentProposal) service.CreateIssueInput {
	change := proposal.Change

	input := service.CreateIssueInput{
		WorkspaceID: proposal.WorkspaceID,
		TeamID:      proposal.TeamID,
		LabelIDs:    change.LabelIDs,
	}

	if change.Title != nil {
		input.Title = *change.Title
	}

	if change.Description != nil {
		input.Description = *change.Description
	}

	if change.Priority != nil {
		input.Priority = *change.Priority
	}

	if change.Estimate != nil {
		input.Estimate = *change.Estimate
	}

	if change.DueOn != nil {
		input.DueOn = *change.DueOn
	}

	for target, source := range map[*uuid.UUID]*uuid.UUID{
		&input.StateID:           change.StateID,
		&input.AssigneeAccountID: change.AssigneeID,
		&input.CycleID:           change.CycleID,
		&input.ProjectID:         change.ProjectID,
		&input.ParentID:          change.ParentID,
	} {
		if source != nil {
			*target = *source
		}
	}

	return input
}
