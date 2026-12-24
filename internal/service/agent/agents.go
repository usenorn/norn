package agent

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
)

type agentsService struct {
	agents      repository.Agent
	runners     repository.Runner
	settings    repository.AgentSetting
	workspace   repository.WorkspaceAgentSetting
	proposals   repository.AgentProposal
	accounts    repository.Account
	memberships repository.Membership
	projects    repository.Project
	members     repository.ProjectMember
	tokens      repository.APIToken
	teams       repository.Team
	activity    repository.Activity
	states      repository.WorkflowState
	issues      service.Issues
	comments    service.IssueComments
	docs        service.Docs
	questions   repository.IssueQuestion
	authorizer  service.Authorizer
	transactor  repository.Transactor
	audit       service.Audit
}

func New(
	agents repository.Agent,
	runners repository.Runner,
	settings repository.AgentSetting,
	workspace repository.WorkspaceAgentSetting,
	proposals repository.AgentProposal,
	accounts repository.Account,
	memberships repository.Membership,
	projects repository.Project,
	members repository.ProjectMember,
	tokens repository.APIToken,
	teams repository.Team,
	activity repository.Activity,
	states repository.WorkflowState,
	issues service.Issues,
	comments service.IssueComments,
	docs service.Docs,
	questions repository.IssueQuestion,
	authorizer service.Authorizer,
	transactor repository.Transactor,
	audit service.Audit,
) service.Agents {
	return &agentsService{
		agents:      agents,
		runners:     runners,
		settings:    settings,
		workspace:   workspace,
		proposals:   proposals,
		accounts:    accounts,
		memberships: memberships,
		projects:    projects,
		members:     members,
		tokens:      tokens,
		teams:       teams,
		activity:    activity,
		states:      states,
		issues:      issues,
		comments:    comments,
		docs:        docs,
		questions:   questions,
		authorizer:  authorizer,
		transactor:  transactor,
		audit:       audit,
	}
}

func (s *agentsService) Register(
	ctx context.Context,
	input service.RegisterAgentInput,
) (service.RegisteredAgent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: input.WorkspaceID,
		Scoped:      true,
	})
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return service.RegisteredAgent{}, entity.ErrAPITokenMintForbidden
	}

	if err := entity.NewValidationError(
		entity.ValidateAgentName("name", input.Name),
		entity.ValidateAgentIcon("icon", input.Icon),
		entity.ValidateAgentActionLimit("actionLimit", input.ActionLimit),
	); err != nil {
		return service.RegisteredAgent{}, err
	}

	if err := entity.NewValidationError(
		entity.ValidateAgentScope("scope", "projectId", input.Scope, input.ProjectID)...,
	); err != nil {
		return service.RegisteredAgent{}, err
	}

	owner := decision.Actor.AccountID

	ownership, err := s.ownerMembership(ctx, input.WorkspaceID, owner)
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	scopes := input.Scopes.Normalized()

	if len(scopes) == 0 || len(scopes) != len(input.Scopes) {
		return service.RegisteredAgent{}, entity.ErrAPITokenScopeInvalid
	}

	if !scopes.SubsetOf(entity.AllowedAgentAPIScopesFor(ownership.Role)) {
		return service.RegisteredAgent{}, entity.ErrAPITokenScopeExceeds
	}

	if err := s.grantableScope(
		ctx,
		input.WorkspaceID,
		decision.Actor.Authority(),
		ownership.Role,
		input.Scope,
		input.ProjectID,
	); err != nil {
		return service.RegisteredAgent{}, err
	}

	grant, err := reach(input.WorkspaceID, input.AllTeams, input.TeamIDs, decision)
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	value, tokenHash, err := entity.NewAPIToken()
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	var registered service.RegisteredAgent

	if err := s.transactor.WithTx(ctx, func(ctx context.Context) error {
		account, err := s.accounts.Create(ctx, entity.Account{
			Status:      entity.AccountStatusActive,
			Kind:        entity.AccountKindAgent,
			DisplayName: input.Name,
			Timezone:    decision.Workspace.Timezone,
		})
		if err != nil {
			return err
		}

		if _, err := s.memberships.Create(ctx, entity.Membership{
			WorkspaceID: input.WorkspaceID,
			AccountID:   account.ID,
			Role:        entity.MembershipRoleViewer,
			Source:      entity.MembershipSourceManual,
		}); err != nil {
			return err
		}

		agent, err := s.agents.Create(ctx, entity.Agent{
			WorkspaceID:    input.WorkspaceID,
			AccountID:      account.ID,
			OwnerAccountID: owner,
			Name:           input.Name,
			Icon:           input.Icon.Normalized(),
			Scope:          input.Scope.Normalized(),
			ProjectID:      input.ProjectID,
			ActionLimit:    input.ActionLimit,
		})
		if err != nil {
			return err
		}

		expiresAt := time.Now().UTC().Add(entity.APITokenMaxTTL)

		token, err := s.tokens.Create(ctx, entity.APIToken{
			AccountID: account.ID,
			Name:      input.Name,
			TokenHash: tokenHash,
			Scopes:    scopes,
			Grants:    entity.APITokenGrants{grant},
			ExpiresAt: &expiresAt,
		})
		if err != nil {
			return err
		}

		registered = service.RegisteredAgent{Agent: agent, Token: token, Value: value}

		return nil
	}); err != nil {
		return service.RegisteredAgent{}, err
	}

	s.audit.Record(ctx, entity.AuditEntry{
		WorkspaceID:  input.WorkspaceID,
		Action:       entity.AuditAgentRegistered,
		ResourceKind: string(entity.ResourceAgent),
		ResourceID:   registered.Agent.ID,
		ResourceName: input.Name,
	})

	return registered, nil
}

func (s *agentsService) ownerMembership(
	ctx context.Context,
	workspaceID, ownerID uuid.UUID,
) (entity.Membership, error) {
	membership, err := s.memberships.Get(ctx, workspaceID, ownerID)
	if err != nil {
		if errors.Is(err, entity.ErrMembershipNotFound) {
			return entity.Membership{}, entity.ErrAgentOwnerInvalid
		}

		return entity.Membership{}, err
	}

	if membership.Deactivated() {
		return entity.Membership{}, entity.ErrAgentOwnerInvalid
	}

	owner, err := s.accounts.GetByID(ctx, ownerID)
	if err != nil {
		if errors.Is(err, entity.ErrAccountNotFound) {
			return entity.Membership{}, entity.ErrAgentOwnerInvalid
		}

		return entity.Membership{}, err
	}

	if owner.Kind != entity.AccountKindPerson || owner.Status != entity.AccountStatusActive {
		return entity.Membership{}, entity.ErrAgentOwnerInvalid
	}

	return membership, nil
}

func reach(
	workspaceID uuid.UUID,
	allTeams bool,
	teamIDs []uuid.UUID,
	decision entity.Decision,
) (entity.APITokenGrant, error) {
	if allTeams {
		return entity.APITokenGrant{WorkspaceID: workspaceID, AllTeams: true}, nil
	}

	if len(teamIDs) == 0 {
		return entity.APITokenGrant{}, entity.ErrAPITokenGrantInvalid
	}

	for _, teamID := range teamIDs {
		if !decision.Scope.Covers(teamID) {
			return entity.APITokenGrant{}, entity.ErrAPITokenGrantInvalid
		}
	}

	return entity.APITokenGrant{WorkspaceID: workspaceID, TeamIDs: teamIDs}, nil
}

func (s *agentsService) GrantableScopes(
	ctx context.Context,
	workspaceID uuid.UUID,
) (entity.APIScopeSet, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
		Scoped:      true,
	})
	if err != nil {
		return nil, err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return nil, entity.ErrAPITokenMintForbidden
	}

	ownership, err := s.ownerMembership(ctx, workspaceID, decision.Actor.AccountID)
	if err != nil {
		return nil, err
	}

	return entity.AllowedAgentAPIScopesFor(ownership.Role), nil
}

func (s *agentsService) List(ctx context.Context, workspaceID uuid.UUID) ([]service.OwnedAgent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return nil, err
	}

	agents, err := s.agents.ListByWorkspaceID(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	agents = slices.DeleteFunc(agents, func(agent entity.Agent) bool {
		return manageable(agent, decision) != nil
	})

	return s.describeAll(ctx, agents)
}

func (s *agentsService) describeAll(ctx context.Context, agents []entity.Agent) ([]service.OwnedAgent, error) {
	if len(agents) == 0 {
		return []service.OwnedAgent{}, nil
	}

	ownerIDs := make([]uuid.UUID, 0, len(agents))
	accountIDs := make([]uuid.UUID, 0, len(agents))

	for _, agent := range agents {
		accountIDs = append(accountIDs, agent.AccountID)

		if !slices.Contains(ownerIDs, agent.OwnerAccountID) {
			ownerIDs = append(ownerIDs, agent.OwnerAccountID)
		}
	}

	people, err := s.accounts.ListByIDs(ctx, ownerIDs)
	if err != nil {
		return nil, err
	}

	latest, err := s.tokens.ListLatestByOwners(ctx, accountIDs)
	if err != nil {
		return nil, err
	}

	owners := make(map[uuid.UUID]entity.Account, len(people))
	for _, person := range people {
		owners[person.ID] = person
	}

	tokens := make(map[uuid.UUID]entity.APIToken, len(latest))
	for _, token := range latest {
		tokens[token.AccountID] = token
	}

	described := make([]service.OwnedAgent, 0, len(agents))

	for _, agent := range agents {
		owner, found := owners[agent.OwnerAccountID]
		if !found {
			return nil, entity.ErrAccountNotFound
		}

		authority, err := agentAuthority(tokens[agent.AccountID], agent.WorkspaceID)

		described = append(described, service.OwnedAgent{
			Agent:            agent,
			OwnerName:        owner.DisplayName,
			OwnerEmail:       owner.Email,
			Authority:        authority,
			AuthorityMissing: err != nil,
		})
	}

	return described, nil
}

func (s *agentsService) Get(
	ctx context.Context,
	workspaceID, agentID uuid.UUID,
) (service.OwnedAgent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return service.OwnedAgent{}, err
	}

	agent, err := s.agents.GetByID(ctx, workspaceID, agentID)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if err := manageable(agent, decision); err != nil {
		return service.OwnedAgent{}, err
	}

	return s.describe(ctx, agent)
}

func (s *agentsService) SetInstructions(
	ctx context.Context,
	input service.SetAgentInstructionsInput,
) (service.OwnedAgent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: input.WorkspaceID,
	})
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return service.OwnedAgent{}, entity.ErrAPITokenMintForbidden
	}

	instructions := entity.NormaliseAgentInstructions(input.Instructions)

	if err := entity.NewValidationError(
		entity.ValidateAgentInstructions("instructions", instructions),
	); err != nil {
		return service.OwnedAgent{}, err
	}

	agent, err := s.agents.GetByID(ctx, input.WorkspaceID, input.AgentID)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if err := manageable(agent, decision); err != nil {
		return service.OwnedAgent{}, err
	}

	saved, err := s.agents.SetInstructions(ctx, input.WorkspaceID, input.AgentID, instructions)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	s.audit.Record(ctx, entity.AuditEntry{
		WorkspaceID:  input.WorkspaceID,
		Action:       entity.AuditAgentInstructions,
		ResourceKind: string(entity.ResourceAgent),
		ResourceID:   saved.ID,
		ResourceName: saved.Name,
	})

	return s.describe(ctx, saved)
}

func (s *agentsService) Rescope(
	ctx context.Context,
	input service.RescopeAgentInput,
) (service.OwnedAgent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: input.WorkspaceID,
	})
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return service.OwnedAgent{}, entity.ErrAPITokenMintForbidden
	}

	if err := entity.NewValidationError(
		entity.ValidateAgentScope("scope", "projectId", input.Scope, input.ProjectID)...,
	); err != nil {
		return service.OwnedAgent{}, err
	}

	agent, err := s.agents.GetByID(ctx, input.WorkspaceID, input.AgentID)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if err := manageable(agent, decision); err != nil {
		return service.OwnedAgent{}, err
	}

	if err := s.grantableScope(
		ctx,
		input.WorkspaceID,
		decision.Actor.Authority(),
		decision.Role,
		input.Scope,
		input.ProjectID,
	); err != nil {
		return service.OwnedAgent{}, err
	}

	saved, err := s.agents.SetScope(ctx, input.WorkspaceID, input.AgentID, input.Scope, input.ProjectID)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	s.audit.Record(ctx, entity.AuditEntry{
		WorkspaceID:  input.WorkspaceID,
		Action:       entity.AuditAgentRescoped,
		ResourceKind: string(entity.ResourceAgent),
		ResourceID:   saved.ID,
		ResourceName: saved.Name,
	})

	return s.describe(ctx, saved)
}

func (s *agentsService) Reauthorize(
	ctx context.Context,
	input service.ReauthorizeAgentInput,
) (service.OwnedAgent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: input.WorkspaceID,
		Scoped:      true,
	})
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return service.OwnedAgent{}, entity.ErrAPITokenMintForbidden
	}

	agent, err := s.agents.GetByID(ctx, input.WorkspaceID, input.AgentID)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if err := manageable(agent, decision); err != nil {
		return service.OwnedAgent{}, err
	}

	if agent.Disabled() {
		return service.OwnedAgent{}, entity.ErrAgentDisabled
	}

	granting, err := s.ownerMembership(ctx, input.WorkspaceID, decision.Actor.AccountID)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	scopes := input.Scopes.Normalized()

	if len(scopes) == 0 || len(scopes) != len(input.Scopes) {
		return service.OwnedAgent{}, entity.ErrAPITokenScopeInvalid
	}

	if !scopes.SubsetOf(entity.AllowedAgentAPIScopesFor(granting.Role)) {
		return service.OwnedAgent{}, entity.ErrAPITokenScopeExceeds
	}

	grant, err := reach(input.WorkspaceID, input.AllTeams, input.TeamIDs, decision)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	token, err := s.tokens.GetLatestByOwner(ctx, agent.AccountID)
	if err != nil {
		if errors.Is(err, entity.ErrAPITokenNotFound) {
			return service.OwnedAgent{}, entity.ErrAgentAuthorityMissing
		}

		return service.OwnedAgent{}, err
	}

	held, err := agentAuthority(token, input.WorkspaceID)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if err := s.transactor.WithTx(ctx, func(ctx context.Context) error {
		if err := s.tokens.SetAuthority(ctx, token.ID, scopes, grant); err != nil {
			if errors.Is(err, entity.ErrAPITokenNotFound) {
				return entity.ErrAgentAuthorityMissing
			}

			return err
		}

		return s.runners.SetAuthorityByAgent(ctx, agent.ID, entity.RequestedAuthority{
			AllTeams: grant.AllTeams,
			TeamIDs:  grant.TeamIDs,
			Scopes:   scopes,
		})
	}); err != nil {
		return service.OwnedAgent{}, err
	}

	s.audit.Record(ctx, entity.AuditEntry{
		WorkspaceID:  input.WorkspaceID,
		Action:       entity.AuditAgentReauthorized,
		ResourceKind: string(entity.ResourceAgent),
		ResourceID:   agent.ID,
		ResourceName: agent.Name,
		Detail: map[string]string{
			"scopes_added":   strings.Join(missingFrom(held.Scopes, scopes).Strings(), ", "),
			"scopes_removed": strings.Join(missingFrom(scopes, held.Scopes).Strings(), ", "),
			"all_teams":      strconv.FormatBool(grant.AllTeams),
			"team_ids":       strings.Join(entity.RequestedAuthority{TeamIDs: grant.TeamIDs}.TeamStrings(), ", "),
		},
	})

	return s.describe(ctx, agent)
}

func missingFrom(held, wanted entity.APIScopeSet) entity.APIScopeSet {
	missing := entity.APIScopeSet{}

	for _, scope := range wanted {
		if !slices.Contains(held, scope) {
			missing = append(missing, scope)
		}
	}

	return missing
}

func (s *agentsService) SetExecution(
	ctx context.Context,
	input service.SetAgentExecutionInput,
) (service.OwnedAgent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: input.WorkspaceID,
	})
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return service.OwnedAgent{}, entity.ErrAPITokenMintForbidden
	}

	if err := entity.NewValidationError(
		entity.ValidateAgentExecution("execution", input.Execution),
	); err != nil {
		return service.OwnedAgent{}, err
	}

	agent, err := s.agents.GetByID(ctx, input.WorkspaceID, input.AgentID)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if err := manageable(agent, decision); err != nil {
		return service.OwnedAgent{}, err
	}

	if agent.Execution.Normalized() == input.Execution {
		return s.describe(ctx, agent)
	}

	saved, err := s.agents.SetExecution(ctx, input.WorkspaceID, input.AgentID, input.Execution)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	s.audit.Record(ctx, entity.AuditEntry{
		WorkspaceID:  input.WorkspaceID,
		Action:       entity.AuditAgentExecution,
		ResourceKind: string(entity.ResourceAgent),
		ResourceID:   saved.ID,
		ResourceName: saved.Name,
	})

	return s.describe(ctx, saved)
}

func (s *agentsService) grantableScope(
	ctx context.Context,
	workspaceID, authority uuid.UUID,
	role entity.MembershipRole,
	scope entity.AgentScope,
	projectID *uuid.UUID,
) error {
	switch scope.Normalized() {
	case entity.AgentScopeWorkspace:
		if role != entity.MembershipRoleAdmin {
			return entity.ErrAgentScopeForbidden
		}

		return nil
	case entity.AgentScopeProject:
		if _, err := s.projects.GetByID(ctx, workspaceID, *projectID); err != nil {
			return err
		}

		if role == entity.MembershipRoleAdmin {
			return nil
		}

		if _, err := s.members.Get(ctx, *projectID, authority); err != nil {
			if errors.Is(err, entity.ErrProjectMembershipNotFound) {
				return entity.ErrAgentScopeForbidden
			}

			return err
		}

		return nil
	default:
		return nil
	}
}

func (s *agentsService) Delegatable(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
) ([]entity.Agent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return nil, err
	}

	issue, err := s.issues.Get(ctx, workspaceID, issueID)
	if err != nil {
		return nil, err
	}

	agents, err := s.agents.ListByWorkspaceID(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	memberships, err := s.members.ListByAccountID(ctx, workspaceID, decision.Actor.Authority())
	if err != nil {
		return nil, err
	}

	joined := make(map[uuid.UUID]struct{}, len(memberships))

	for _, membership := range memberships {
		joined[membership.ProjectID] = struct{}{}
	}

	delegatable := make([]entity.Agent, 0, len(agents))

	for _, agent := range agents {
		if agent.Disabled() || agent.Hosted() {
			continue
		}

		inProject := false

		if agent.ProjectID != nil {
			_, inProject = joined[*agent.ProjectID]
		}

		if agent.DelegatableBy(entity.AgentDelegation{
			AccountID:      decision.Actor.Authority(),
			IssueProjectID: issue.ProjectID,
			InProject:      inProject,
		}) {
			delegatable = append(delegatable, agent)
		}
	}

	return delegatable, nil
}

func manageable(agent entity.Agent, decision entity.Decision) error {
	if agent.ManageableBy(decision.Actor.Authority(), decision.Role) {
		return nil
	}

	return entity.ErrAgentNotFound
}

func (s *agentsService) describe(ctx context.Context, agent entity.Agent) (service.OwnedAgent, error) {
	described, err := s.owned(ctx, agent)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	if described.Authority, err = s.authorityOf(ctx, agent); err != nil {
		return service.OwnedAgent{}, err
	}

	return described, nil
}

func (s *agentsService) owned(ctx context.Context, agent entity.Agent) (service.OwnedAgent, error) {
	owner, err := s.accounts.GetByID(ctx, agent.OwnerAccountID)
	if err != nil {
		return service.OwnedAgent{}, err
	}

	return service.OwnedAgent{Agent: agent, OwnerName: owner.DisplayName, OwnerEmail: owner.Email}, nil
}

func (s *agentsService) authorityOf(ctx context.Context, agent entity.Agent) (service.AgentAuthority, error) {
	token, err := s.tokens.GetLatestByOwner(ctx, agent.AccountID)
	if err != nil {
		if errors.Is(err, entity.ErrAPITokenNotFound) {
			return service.AgentAuthority{}, entity.ErrAgentAuthorityMissing
		}

		return service.AgentAuthority{}, err
	}

	return agentAuthority(token, agent.WorkspaceID)
}

func agentAuthority(token entity.APIToken, workspaceID uuid.UUID) (service.AgentAuthority, error) {
	scopes := token.Scopes.Normalized()
	grant, ok := token.Grants.For(workspaceID)

	if len(scopes) == 0 || !ok || (!grant.AllTeams && len(grant.TeamIDs) == 0) {
		return service.AgentAuthority{}, entity.ErrAgentAuthorityMissing
	}

	teamIDs := make([]uuid.UUID, 0, len(grant.TeamIDs))
	teamIDs = append(teamIDs, grant.TeamIDs...)

	return service.AgentAuthority{
		Scopes:   entity.AgentAPIScopes(scopes),
		AllTeams: grant.AllTeams,
		TeamIDs:  teamIDs,
	}, nil
}

func (s *agentsService) Disable(ctx context.Context, workspaceID, agentID uuid.UUID) error {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return entity.ErrAPITokenMintForbidden
	}

	agent, err := s.agents.GetByID(ctx, workspaceID, agentID)
	if err != nil {
		return err
	}

	if err := manageable(agent, decision); err != nil {
		return err
	}

	now := time.Now().UTC()

	if err := s.transactor.WithTx(ctx, func(ctx context.Context) error {
		if err := s.agents.Disable(ctx, workspaceID, agentID, now); err != nil {
			return err
		}

		if _, err := s.memberships.SetDeactivated(ctx, workspaceID, agent.AccountID, &now); err != nil {
			return err
		}

		return s.tokens.RevokeAllByAccount(ctx, agent.AccountID, now)
	}); err != nil {
		return err
	}

	s.audit.Record(ctx, entity.AuditEntry{
		WorkspaceID:  workspaceID,
		Action:       entity.AuditAgentDisabled,
		ResourceKind: string(entity.ResourceAgent),
		ResourceID:   agentID,
		ResourceName: agent.Name,
	})

	return nil
}

func (s *agentsService) Enable(
	ctx context.Context,
	workspaceID, agentID uuid.UUID,
) (service.RegisteredAgent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return service.RegisteredAgent{}, entity.ErrAPITokenMintForbidden
	}

	agent, err := s.agents.GetByID(ctx, workspaceID, agentID)
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	if err := manageable(agent, decision); err != nil {
		return service.RegisteredAgent{}, err
	}

	if !agent.Disabled() {
		return service.RegisteredAgent{}, entity.ErrAgentActive
	}

	if _, err := s.ownerMembership(ctx, workspaceID, agent.OwnerAccountID); err != nil {
		return service.RegisteredAgent{}, err
	}

	latest, err := s.tokens.GetLatestByOwner(ctx, agent.AccountID)
	if err != nil {
		if errors.Is(err, entity.ErrAPITokenNotFound) {
			return service.RegisteredAgent{}, entity.ErrAgentAuthorityMissing
		}

		return service.RegisteredAgent{}, err
	}

	authority, err := agentAuthority(latest, workspaceID)
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	if len(authority.Scopes) == 0 {
		return service.RegisteredAgent{}, entity.ErrAgentAuthorityMissing
	}

	value, tokenHash, err := entity.NewAPIToken()
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	var enabled service.RegisteredAgent

	if err := s.transactor.WithTx(ctx, func(ctx context.Context) error {
		now := time.Now().UTC()

		if err := s.agents.Enable(ctx, workspaceID, agentID); err != nil {
			return err
		}

		if err := s.tokens.RevokeAllByAccount(ctx, agent.AccountID, now); err != nil {
			return err
		}

		if _, err := s.memberships.SetDeactivated(ctx, workspaceID, agent.AccountID, nil); err != nil {
			return err
		}

		expiresAt := now.Add(entity.APITokenMaxTTL)
		token, err := s.tokens.Create(ctx, entity.APIToken{
			AccountID: agent.AccountID,
			Name:      agent.Name,
			TokenHash: tokenHash,
			Scopes:    authority.Scopes,
			Grants: entity.APITokenGrants{{
				WorkspaceID: workspaceID,
				AllTeams:    authority.AllTeams,
				TeamIDs:     authority.TeamIDs,
			}},
			ExpiresAt: &expiresAt,
		})
		if err != nil {
			return err
		}

		agent.Status = entity.AgentStatusActive
		agent.DisabledAt = nil
		enabled = service.RegisteredAgent{Agent: agent, Token: token, Value: value}

		return nil
	}); err != nil {
		return service.RegisteredAgent{}, err
	}

	s.audit.Record(ctx, entity.AuditEntry{
		WorkspaceID:  workspaceID,
		Action:       entity.AuditAgentEnabled,
		ResourceKind: string(entity.ResourceAgent),
		ResourceID:   agentID,
		ResourceName: agent.Name,
	})

	return enabled, nil
}

func (s *agentsService) Activity(
	ctx context.Context,
	workspaceID, agentID uuid.UUID,
	page entity.ActivityPage,
) (service.ActivityPage, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionRead,
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return service.ActivityPage{}, err
	}

	agent, err := s.agents.GetByID(ctx, workspaceID, agentID)
	if err != nil {
		return service.ActivityPage{}, err
	}

	if err := manageable(agent, decision); err != nil {
		return service.ActivityPage{}, err
	}

	page = page.Normalized()

	events, err := s.activity.ListByActor(ctx, workspaceID, agent.AccountID, page.Lookahead())
	if err != nil {
		return service.ActivityPage{}, err
	}

	result := service.ActivityPage{Events: events}

	if len(events) > page.Limit {
		result.Events = events[:page.Limit]
		result.NextCursor = result.Events[len(result.Events)-1].Cursor().Encode()
	}

	return result, nil
}

func (s *agentsService) Authenticate(
	ctx context.Context,
	accountID uuid.UUID,
	actor entity.Actor,
) (entity.Actor, error) {
	agent, err := s.agents.GetByAccountID(ctx, accountID)
	if err != nil {
		return entity.Actor{}, err
	}

	if agent.Disabled() {
		return entity.Actor{}, entity.ErrAgentDisabled
	}

	actor = agent.Attribute(actor)
	actor.AgentAllowance = agent.Allowance()

	return actor, nil
}

func (s *agentsService) Rotate(
	ctx context.Context,
	workspaceID, agentID uuid.UUID,
) (service.RegisteredAgent, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceAgent,
		Action:      entity.ActionManage,
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	if decision.Actor.Kind != entity.ActorKindUser {
		return service.RegisteredAgent{}, entity.ErrAPITokenMintForbidden
	}

	agent, err := s.agents.GetByID(ctx, workspaceID, agentID)
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	if err := manageable(agent, decision); err != nil {
		return service.RegisteredAgent{}, err
	}

	if agent.Disabled() {
		return service.RegisteredAgent{}, entity.ErrAgentDisabled
	}

	held, err := s.tokens.ListByOwner(ctx, agent.AccountID)
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	scopes := carriedScopes(held)
	if len(scopes) == 0 {
		return service.RegisteredAgent{}, entity.ErrAgentAuthorityMissing
	}

	value, tokenHash, err := entity.NewAPIToken()
	if err != nil {
		return service.RegisteredAgent{}, err
	}

	var rotated service.RegisteredAgent

	if err := s.transactor.WithTx(ctx, func(ctx context.Context) error {
		now := time.Now().UTC()

		if err := s.tokens.RevokeAllByAccount(ctx, agent.AccountID, now); err != nil {
			return err
		}

		expiresAt := now.Add(entity.APITokenMaxTTL)

		token, err := s.tokens.Create(ctx, entity.APIToken{
			AccountID: agent.AccountID,
			Name:      agent.Name,
			TokenHash: tokenHash,
			Scopes:    scopes,
			Grants:    carriedGrants(held),
			ExpiresAt: &expiresAt,
		})
		if err != nil {
			return err
		}

		rotated = service.RegisteredAgent{Agent: agent, Token: token, Value: value}

		return nil
	}); err != nil {
		return service.RegisteredAgent{}, err
	}

	s.audit.Record(ctx, entity.AuditEntry{
		WorkspaceID:  workspaceID,
		Action:       entity.AuditAgentRotated,
		ResourceKind: string(entity.ResourceAgent),
		ResourceID:   agentID,
		ResourceName: agent.Name,
	})

	return rotated, nil
}

func carriedScopes(held []entity.APIToken) entity.APIScopeSet {
	for _, token := range held {
		if token.Revoked() {
			continue
		}

		return entity.AgentAPIScopes(token.Scopes)
	}

	if len(held) == 0 {
		return entity.APIScopeSet{}
	}

	return entity.AgentAPIScopes(held[0].Scopes)
}

func carriedGrants(held []entity.APIToken) entity.APITokenGrants {
	for _, token := range held {
		if token.Revoked() {
			continue
		}

		return token.Grants
	}

	if len(held) == 0 {
		return entity.APITokenGrants{}
	}

	return held[0].Grants
}
