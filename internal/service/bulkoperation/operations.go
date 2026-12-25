package bulkoperation

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/identity"
	"github.com/usenorn/norn/internal/repository"
	"github.com/usenorn/norn/internal/service"
)

type operationsService struct {
	actions      repository.BulkAction
	agents       repository.Agent
	issues       repository.Issue
	states       repository.WorkflowState
	labels       repository.Label
	activity     repository.Activity
	members      repository.Membership
	accounts     repository.Account
	cycles       repository.Cycle
	scopeChanges repository.CycleScopeChange
	jobs         repository.JobProducer
	events       service.Events
	authorizer   service.Authorizer
	transactor   repository.Transactor
}

func New(
	actions repository.BulkAction,
	agents repository.Agent,
	issues repository.Issue,
	states repository.WorkflowState,
	labels repository.Label,
	activity repository.Activity,
	members repository.Membership,
	accounts repository.Account,
	cycles repository.Cycle,
	scopeChanges repository.CycleScopeChange,
	jobs repository.JobProducer,
	events service.Events,
	authorizer service.Authorizer,
	transactor repository.Transactor,
) service.BulkOperations {
	return &operationsService{
		actions:      actions,
		agents:       agents,
		issues:       issues,
		states:       states,
		labels:       labels,
		activity:     activity,
		members:      members,
		accounts:     accounts,
		cycles:       cycles,
		scopeChanges: scopeChanges,
		jobs:         jobs,
		events:       events,
		authorizer:   authorizer,
		transactor:   transactor,
	}
}

func (s *operationsService) Apply(
	ctx context.Context,
	workspaceID uuid.UUID,
	input service.ApplyBulkInput,
) (service.BulkResult, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return service.BulkResult{}, err
	}

	if err := input.Change.Validate(); err != nil {
		return service.BulkResult{}, err
	}

	if err := input.Set.Validate(); err != nil {
		return service.BulkResult{}, err
	}

	action, err := s.actions.Create(ctx, entity.BulkAction{
		WorkspaceID:         workspaceID,
		RequestedByAccount:  decision.Actor.AccountID,
		RequestedActorKind:  decision.Actor.Kind,
		RequestedAuthMethod: decision.Actor.AuthMethod,
		Authority:           entity.AuthorityOf(decision.Actor, workspaceID),
		Change:              input.Change,
		Expected:            input.Set.Expected(),
	})
	if err != nil {
		return service.BulkResult{}, err
	}

	if !input.Set.RunsInline() {
		if err := s.jobs.EnqueueBulkApply(ctx, entity.BulkApplyPayload{
			BulkActionID: action.ID,
			WorkspaceID:  workspaceID,
			IssueIDs:     input.Set.IssueIDs,
			Filter:       input.Set.Filter,
		}); err != nil {
			return service.BulkResult{}, err
		}

		return service.BulkResult{Action: &action}, nil
	}

	outcomes, err := s.process(ctx, action, decision, input.Set.IssueIDs)
	if err != nil {
		return service.BulkResult{}, err
	}

	now := time.Now().UTC()

	if err := s.actions.Claim(ctx, action.ID, now); err != nil {
		return service.BulkResult{}, err
	}

	if err := s.actions.Settle(ctx, action.ID, entity.BulkActionComplete, now); err != nil {
		return service.BulkResult{}, err
	}

	action.Status = entity.BulkActionComplete
	action.Processed = len(outcomes)

	return service.BulkResult{Action: &action, Outcomes: outcomes}, nil
}

func (s *operationsService) Run(ctx context.Context, payload entity.BulkApplyPayload) error {
	action, err := s.actions.GetByID(ctx, payload.WorkspaceID, payload.BulkActionID)
	if err != nil {
		return err
	}

	if action.Status.Settled() {
		return nil
	}

	now := time.Now().UTC()

	if err := s.actions.Claim(ctx, action.ID, now); err != nil {
		return err
	}

	ctx = identity.WithActor(ctx, action.Requester())

	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionManage,
		WorkspaceID: payload.WorkspaceID,
		Scoped:      true,
	})
	if err != nil {
		_ = s.actions.Settle(ctx, action.ID, entity.BulkActionFailed, time.Now().UTC())

		return err
	}

	run := func() error {
		if payload.Filter == nil {
			_, err := s.process(ctx, action, decision, payload.IssueIDs)

			return err
		}

		return s.walk(ctx, action, decision, *payload.Filter)
	}

	if err := run(); err != nil {
		_ = s.actions.Settle(ctx, action.ID, entity.BulkActionFailed, time.Now().UTC())

		return err
	}

	return s.actions.Settle(ctx, action.ID, entity.BulkActionComplete, time.Now().UTC())
}

func (s *operationsService) walk(
	ctx context.Context,
	action entity.BulkAction,
	decision entity.Decision,
	filter entity.BulkFilter,
) error {
	scope := decision.Scope

	if filter.TeamID != nil {
		if !scope.Covers(*filter.TeamID) {
			return entity.ErrTeamNotFound
		}

		scope = entity.TeamScope{
			WorkspaceID: scope.WorkspaceID,
			TeamIDs:     []uuid.UUID{*filter.TeamID},
		}
	}

	page := entity.IssuePage{
		Limit:    entity.BulkChunkSize,
		Statuses: filter.Statuses,
		Filter:   filter.Expression,
	}.Normalized()
	page.Limit = entity.BulkChunkSize

	for {
		issues, err := s.issues.ListVisible(ctx, scope, page)
		if err != nil {
			return err
		}

		if len(issues) == 0 {
			return nil
		}

		ids := make([]uuid.UUID, 0, len(issues))
		for _, issue := range issues {
			ids = append(ids, issue.ID)
		}

		if _, err := s.process(ctx, action, decision, ids); err != nil {
			return err
		}

		last := issues[len(issues)-1]
		page.QueryCursor = &entity.IssueQueryCursor{
			Keys:    entity.IssueSortKeys(last, entity.DefaultIssueSort()),
			IssueID: last.ID,
		}
	}
}

func (s *operationsService) Get(
	ctx context.Context,
	workspaceID, actionID uuid.UUID,
) (entity.BulkAction, []entity.BulkActionOutcome, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return entity.BulkAction{}, nil, err
	}

	action, err := s.actions.GetByID(ctx, workspaceID, actionID)
	if err != nil {
		return entity.BulkAction{}, nil, err
	}

	readable, err := s.readable(ctx, action, decision)
	if err != nil {
		return entity.BulkAction{}, nil, err
	}

	if !readable {
		return entity.BulkAction{}, nil, entity.ErrBulkActionNotFound
	}

	outcomes, err := s.actions.ListOutcomes(ctx, actionID, decision.Scope)
	if err != nil {
		return entity.BulkAction{}, nil, err
	}

	return action, outcomes, nil
}

func (s *operationsService) readable(
	ctx context.Context,
	action entity.BulkAction,
	decision entity.Decision,
) (bool, error) {
	if action.ReadableBy(decision.Actor, uuid.Nil, decision.Role) {
		return true, nil
	}

	if action.RequestedActorKind != entity.ActorKindAgent {
		return false, nil
	}

	agent, err := s.agents.GetByAccountID(ctx, action.RequestedByAccount)
	if err != nil {
		if errors.Is(err, entity.ErrAgentNotFound) {
			return false, nil
		}

		return false, err
	}

	return action.ReadableBy(decision.Actor, agent.OwnerAccountID, decision.Role), nil
}
