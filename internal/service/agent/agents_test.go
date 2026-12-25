package agent_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/entity"
	accountrepo "github.com/usenorn/norn/internal/repository/account"
	activityrepo "github.com/usenorn/norn/internal/repository/activity"
	agentrepo "github.com/usenorn/norn/internal/repository/agent"
	agentproposalrepo "github.com/usenorn/norn/internal/repository/agentproposal"
	agentsettingrepo "github.com/usenorn/norn/internal/repository/agentsetting"
	apitokenrepo "github.com/usenorn/norn/internal/repository/apitoken"
	questionrepo "github.com/usenorn/norn/internal/repository/issuequestion"
	membershiprepo "github.com/usenorn/norn/internal/repository/membership"
	projectrepo "github.com/usenorn/norn/internal/repository/project"
	runnerrepo "github.com/usenorn/norn/internal/repository/runner"
	teamrepo "github.com/usenorn/norn/internal/repository/team"
	transactorrepo "github.com/usenorn/norn/internal/repository/transactor"
	workflowstaterepo "github.com/usenorn/norn/internal/repository/workflowstate"
	workspaceagentsettingrepo "github.com/usenorn/norn/internal/repository/workspaceagentsetting"
	"github.com/usenorn/norn/internal/service"
	agentsvc "github.com/usenorn/norn/internal/service/agent"
	auditsvc "github.com/usenorn/norn/internal/service/audit"
	authorizersvc "github.com/usenorn/norn/internal/service/authorizer"
	docsvc "github.com/usenorn/norn/internal/service/doc"
	issuesvc "github.com/usenorn/norn/internal/service/issue"
)

type harness struct {
	teams          *teamrepo.MockTeam
	states         *workflowstaterepo.MockWorkflowState
	agents         *agentrepo.MockAgent
	runners        *runnerrepo.MockRunner
	accounts       *accountrepo.MockAccount
	members        *membershiprepo.MockMembership
	projects       *projectrepo.MockProject
	projectMembers *projectrepo.MockProjectMember
	tokens         *apitokenrepo.MockAPIToken
	proposals      *agentproposalrepo.MockAgentProposal
	questions      *questionrepo.MockIssueQuestion
	issues         *issuesvc.MockIssues
	docs           *docsvc.MockDocs
	workspace      *workspaceagentsettingrepo.MockWorkspaceAgentSetting
	authorizer     *authorizersvc.MockAuthorizer
	service        service.Agents
	recorded       []entity.AuditEntry
	reach          *entity.TeamScope

	workspaceID uuid.UUID
	adminID     uuid.UUID
}

func newHarness(t *testing.T, role entity.MembershipRole) *harness {
	t.Helper()

	ctrl := gomock.NewController(t)

	h := &harness{
		teams:          teamrepo.NewMockTeam(ctrl),
		states:         workflowstaterepo.NewMockWorkflowState(ctrl),
		agents:         agentrepo.NewMockAgent(ctrl),
		runners:        runnerrepo.NewMockRunner(ctrl),
		accounts:       accountrepo.NewMockAccount(ctrl),
		members:        membershiprepo.NewMockMembership(ctrl),
		projects:       projectrepo.NewMockProject(ctrl),
		projectMembers: projectrepo.NewMockProjectMember(ctrl),
		tokens:         apitokenrepo.NewMockAPIToken(ctrl),
		proposals:      agentproposalrepo.NewMockAgentProposal(ctrl),
		questions:      questionrepo.NewMockIssueQuestion(ctrl),
		issues:         issuesvc.NewMockIssues(ctrl),
		docs:           docsvc.NewMockDocs(ctrl),
		workspace:      workspaceagentsettingrepo.NewMockWorkspaceAgentSetting(ctrl),
		authorizer:     authorizersvc.NewMockAuthorizer(ctrl),
		workspaceID:    uuid.New(),
		adminID:        uuid.New(),
	}

	transactor := transactorrepo.NewMockTransactor(ctrl)
	transactor.EXPECT().
		WithTx(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).
		AnyTimes()

	h.authorizer.EXPECT().
		Decide(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, request entity.AccessRequest) (entity.Decision, error) {
			scope := entity.TeamScope{WorkspaceID: request.WorkspaceID, AllTeams: true}
			if h.reach != nil {
				scope = *h.reach
			}

			return entity.Decision{
				Actor: entity.Actor{Kind: entity.ActorKindUser, AccountID: h.adminID},
				Role:  role,
				Scope: scope,
			}, nil
		}).
		AnyTimes()

	audit := auditsvc.NewMockAudit(ctrl)
	audit.EXPECT().
		Record(gomock.Any(), gomock.Any()).
		Do(func(_ context.Context, entry entity.AuditEntry) {
			h.recorded = append(h.recorded, entry)
		}).
		AnyTimes()

	h.service = agentsvc.New(
		h.agents,
		h.runners,
		agentsettingrepo.NewMockAgentSetting(ctrl),
		h.workspace,
		h.proposals,
		h.accounts,
		h.members,
		h.projects,
		h.projectMembers,
		h.tokens,
		h.teams,
		activityrepo.NewMockActivity(ctrl),
		h.states,
		h.issues,
		(service.IssueComments)(nil),
		h.docs,
		h.questions,
		h.authorizer,
		transactor,
		audit,
	)

	return h
}

func readScopes() entity.APIScopeSet {
	return entity.APIScopeSet{entity.NewAPIScope(entity.ResourceIssue, entity.ActionRead)}
}

func adminOnlyScopes() entity.APIScopeSet {
	return entity.APIScopeSet{entity.NewAPIScope(entity.ResourceLabel, entity.ActionManage)}
}

func expectActivePerson(h *harness, accountID uuid.UUID) {
	h.accounts.EXPECT().
		GetByID(gomock.Any(), accountID).
		Return(entity.Account{
			ID:     accountID,
			Kind:   entity.AccountKindPerson,
			Status: entity.AccountStatusActive,
		}, nil)
}

func expectActiveOwner(h *harness, accountID uuid.UUID) {
	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, accountID).
		Return(entity.Membership{Role: entity.MembershipRoleMember}, nil)
	expectActivePerson(h, accountID)
}

func TestRegisteringAnAgentCreatesANonHumanAccountThatCannotSignIn(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	var created entity.Account
	var createdAgent entity.Agent

	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, h.adminID).
		Return(entity.Membership{Role: entity.MembershipRoleAdmin}, nil)
	expectActivePerson(h, h.adminID)

	h.accounts.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, account entity.Account) (entity.Account, error) {
			account.ID = uuid.New()
			created = account

			return account, nil
		})

	h.members.EXPECT().Create(gomock.Any(), gomock.Any()).Return(entity.Membership{}, nil)
	h.agents.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, agent entity.Agent) (entity.Agent, error) {
			agent.ID = uuid.New()
			createdAgent = agent

			return agent, nil
		})
	h.tokens.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, token entity.APIToken) (entity.APIToken, error) {
			return token, nil
		})

	registered, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Scopes:      readScopes(),
		AllTeams:    true,
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	if created.Kind != entity.AccountKindAgent {
		t.Fatalf("account kind = %q, want agent", created.Kind)
	}

	if created.PasswordHash != "" {
		t.Fatal("an agent was given a password, so it could sign in as a person")
	}

	if !strings.HasPrefix(registered.Value, entity.APITokenPrefix) {
		t.Error("the agent was not handed a usable credential")
	}

	if createdAgent.Icon != entity.AgentIconBot {
		t.Fatalf("default icon = %q, want bot", createdAgent.Icon)
	}

	if createdAgent.OwnerAccountID != h.adminID {
		t.Fatalf("owner account = %s, want current account %s", createdAgent.OwnerAccountID, h.adminID)
	}
}

func TestAnAgentIsRegisteredAsAViewerBecauseItsMembershipConfersNothing(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, h.adminID).
		Return(entity.Membership{Role: entity.MembershipRoleAdmin}, nil)
	expectActivePerson(h, h.adminID)

	var membership entity.Membership

	h.accounts.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, account entity.Account) (entity.Account, error) {
			account.ID = uuid.New()

			return account, nil
		})
	h.members.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, created entity.Membership) (entity.Membership, error) {
			membership = created

			return created, nil
		})
	h.agents.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, agent entity.Agent) (entity.Agent, error) {
			return agent, nil
		})
	h.tokens.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, token entity.APIToken) (entity.APIToken, error) {
			return token, nil
		})

	if _, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Scopes:      readScopes(),
		AllTeams:    true,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if membership.Role != entity.MembershipRoleViewer {
		t.Fatalf(
			"the agent was registered as %q. Its membership exists so it can be assigned and "+
				"mentioned; every permission it has comes from its owner, so the row must confer "+
				"the least the column allows.",
			membership.Role,
		)
	}
}

func TestAnAgentCannotBeGivenMoreThanItsCurrentOwnerHas(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, h.adminID).
		Return(entity.Membership{Role: entity.MembershipRoleMember}, nil)
	expectActivePerson(h, h.adminID)

	_, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Scopes:      adminOnlyScopes(),
		AllTeams:    true,
	})

	if !errors.Is(err, entity.ErrAPITokenScopeExceeds) {
		t.Fatalf(
			"Register error = %v, want ErrAPITokenScopeExceeds. An agent must not receive more "+
				"than the current person can do.",
			err,
		)
	}
}

func TestRegisteringAnAgentValidatesItsIconAndActionLimitBeforeWriting(t *testing.T) {
	limit := entity.AgentActionLimitMax + 1
	h := newHarness(t, entity.MembershipRoleAdmin)

	_, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Icon:        "wand",
		Scopes:      readScopes(),
		AllTeams:    true,
		ActionLimit: &limit,
	})

	var validation entity.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("Register error = %v, want ValidationError", err)
	}

	if len(validation.Fields) != 2 {
		t.Fatalf("validation fields = %+v, want icon and actionLimit", validation.Fields)
	}
}

func TestAnAgentOwnerMustBeAnActivePerson(t *testing.T) {
	now := time.Now().UTC()

	for _, test := range []struct {
		name       string
		membership entity.Membership
		account    *entity.Account
	}{
		{
			name:       "deactivated membership",
			membership: entity.Membership{Role: entity.MembershipRoleMember, DeactivatedAt: &now},
		},
		{
			name:       "agent account",
			membership: entity.Membership{Role: entity.MembershipRoleMember},
			account: &entity.Account{
				Kind:   entity.AccountKindAgent,
				Status: entity.AccountStatusActive,
			},
		},
		{
			name:       "integration account",
			membership: entity.Membership{Role: entity.MembershipRoleMember},
			account: &entity.Account{
				Kind:   entity.AccountKindIntegration,
				Status: entity.AccountStatusActive,
			},
		},
		{
			name:       "deactivated person",
			membership: entity.Membership{Role: entity.MembershipRoleMember},
			account: &entity.Account{
				Kind:   entity.AccountKindPerson,
				Status: entity.AccountStatusDeactivated,
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, entity.MembershipRoleAdmin)
			ownerID := h.adminID

			h.members.EXPECT().
				Get(gomock.Any(), h.workspaceID, ownerID).
				Return(test.membership, nil)

			if test.account != nil {
				test.account.ID = ownerID
				h.accounts.EXPECT().GetByID(gomock.Any(), ownerID).Return(*test.account, nil)
			}

			_, err := h.service.Register(context.Background(), service.RegisterAgentInput{
				WorkspaceID: h.workspaceID,
				Name:        "triage-bot",
				Scopes:      readScopes(),
				AllTeams:    true,
			})

			if !errors.Is(err, entity.ErrAgentOwnerInvalid) {
				t.Fatalf("Register error = %v, want ErrAgentOwnerInvalid", err)
			}
		})
	}
}

func TestDisablingAnAgentAlsoKillsItsCredentials(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	agentID, agentAccount := uuid.New(), uuid.New()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{ID: agentID, AccountID: agentAccount, Status: entity.AgentStatusActive}, nil)

	h.agents.EXPECT().Disable(gomock.Any(), h.workspaceID, agentID, gomock.Any()).Return(nil)
	h.members.EXPECT().
		SetDeactivated(gomock.Any(), h.workspaceID, agentAccount, gomock.Any()).
		Return(entity.Membership{}, nil)

	var revoked uuid.UUID

	h.tokens.EXPECT().
		RevokeAllByAccount(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, accountID uuid.UUID, _ any) error {
			revoked = accountID

			return nil
		})

	if err := h.service.Disable(context.Background(), h.workspaceID, agentID); err != nil {
		t.Fatalf("Disable: %v", err)
	}

	if revoked != agentAccount {
		t.Fatal(
			"disabling an agent left its tokens live. The status check refuses it on the next " +
				"request, but a credential that still authenticates is one bug away from working.",
		)
	}
}

func TestDisablingAnAgentTakesItsWorkspaceMembershipOutOfUse(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	agentID, agentAccount := uuid.New(), uuid.New()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{ID: agentID, AccountID: agentAccount, Status: entity.AgentStatusActive}, nil)

	h.agents.EXPECT().Disable(gomock.Any(), h.workspaceID, agentID, gomock.Any()).Return(nil)
	h.tokens.EXPECT().
		RevokeAllByAccount(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil)

	var deactivated *time.Time

	h.members.EXPECT().
		SetDeactivated(gomock.Any(), h.workspaceID, agentAccount, gomock.Any()).
		DoAndReturn(func(_ context.Context, _, _ uuid.UUID, at *time.Time) (entity.Membership, error) {
			deactivated = at

			return entity.Membership{DeactivatedAt: at}, nil
		})

	if err := h.service.Disable(context.Background(), h.workspaceID, agentID); err != nil {
		t.Fatalf("Disable: %v", err)
	}

	if deactivated == nil {
		t.Fatal(
			"disabling an agent left its membership active. Every surface that offers agents " +
				"reads the membership, so a disabled one stays selectable.",
		)
	}
}

func TestEnablingAnAgentRestoresItsMembershipAndPreviousAuthority(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	agentID, accountID, ownerID, teamID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	disabledAt := time.Now().UTC()
	agent := entity.Agent{
		ID:             agentID,
		WorkspaceID:    h.workspaceID,
		AccountID:      accountID,
		OwnerAccountID: ownerID,
		Name:           "opsy",
		Status:         entity.AgentStatusDisabled,
		DisabledAt:     &disabledAt,
	}
	scopes := entity.APIScopeSet{entity.NewAPIScope(entity.ResourceIssue, entity.ActionManage)}
	grants := entity.APITokenGrants{{WorkspaceID: h.workspaceID, TeamIDs: []uuid.UUID{teamID}}}

	h.agents.EXPECT().GetByID(gomock.Any(), h.workspaceID, agentID).Return(agent, nil)
	expectActiveOwner(h, ownerID)
	h.tokens.EXPECT().
		GetLatestByOwner(gomock.Any(), accountID).
		Return(entity.APIToken{AccountID: accountID, Scopes: scopes, Grants: grants}, nil)
	h.agents.EXPECT().Enable(gomock.Any(), h.workspaceID, agentID).Return(nil)
	h.tokens.EXPECT().RevokeAllByAccount(gomock.Any(), accountID, gomock.Any()).Return(nil)

	membershipRestored := false
	h.members.EXPECT().
		SetDeactivated(gomock.Any(), h.workspaceID, accountID, nil).
		DoAndReturn(func(_ context.Context, _, _ uuid.UUID, at *time.Time) (entity.Membership, error) {
			membershipRestored = at == nil

			return entity.Membership{}, nil
		})

	var minted entity.APIToken
	h.tokens.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, token entity.APIToken) (entity.APIToken, error) {
			minted = token

			return token, nil
		})

	enabled, err := h.service.Enable(context.Background(), h.workspaceID, agentID)
	if err != nil {
		t.Fatalf("Enable: %v", err)
	}

	if enabled.Agent.Status != entity.AgentStatusActive || enabled.Agent.DisabledAt != nil {
		t.Fatalf("enabled agent = %+v, want active without disabledAt", enabled.Agent)
	}

	if !membershipRestored {
		t.Fatal("enabling an agent kept its membership deactivated")
	}

	if !strings.HasPrefix(enabled.Value, entity.APITokenPrefix) {
		t.Fatal("enabling an agent returned no fresh credential")
	}

	if len(minted.Scopes) != 1 || len(minted.Grants) != 1 ||
		len(minted.Grants[0].TeamIDs) != 1 || minted.Grants[0].TeamIDs[0] != teamID {
		t.Fatalf("minted authority = scopes %v grants %+v, want the previous authority", minted.Scopes, minted.Grants)
	}
}

func TestAnActiveAgentCannotBeEnabledAgain(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)
	agentID := uuid.New()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{ID: agentID, Status: entity.AgentStatusActive}, nil)

	_, err := h.service.Enable(context.Background(), h.workspaceID, agentID)
	if !errors.Is(err, entity.ErrAgentActive) {
		t.Fatalf("Enable error = %v, want ErrAgentActive", err)
	}
}

func TestEnablingAnAgentWithoutRestorableAuthorityIsRefused(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)
	agentID, accountID, ownerID := uuid.New(), uuid.New(), uuid.New()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{
			ID:             agentID,
			AccountID:      accountID,
			OwnerAccountID: ownerID,
			Status:         entity.AgentStatusDisabled,
		}, nil)
	expectActiveOwner(h, ownerID)
	h.tokens.EXPECT().
		GetLatestByOwner(gomock.Any(), accountID).
		Return(entity.APIToken{}, entity.ErrAPITokenNotFound)

	_, err := h.service.Enable(context.Background(), h.workspaceID, agentID)
	if !errors.Is(err, entity.ErrAgentAuthorityMissing) {
		t.Fatalf("Enable error = %v, want ErrAgentAuthorityMissing", err)
	}
}

func TestConcurrentAgentEnableReturnsTheTypedActiveConflict(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)
	agentID, accountID, ownerID := uuid.New(), uuid.New(), uuid.New()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{
			ID:             agentID,
			WorkspaceID:    h.workspaceID,
			AccountID:      accountID,
			OwnerAccountID: ownerID,
			Status:         entity.AgentStatusDisabled,
		}, nil)
	expectActiveOwner(h, ownerID)
	h.tokens.EXPECT().
		GetLatestByOwner(gomock.Any(), accountID).
		Return(entity.APIToken{
			Scopes: readScopes(),
			Grants: entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}},
		}, nil)
	h.agents.EXPECT().Enable(gomock.Any(), h.workspaceID, agentID).Return(entity.ErrAgentActive)

	_, err := h.service.Enable(context.Background(), h.workspaceID, agentID)
	if !errors.Is(err, entity.ErrAgentActive) {
		t.Fatalf("Enable error = %v, want ErrAgentActive", err)
	}
}

func TestAnAgentWithAnInvalidOwnerCannotBeReEnabled(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)
	agentID, accountID, ownerID := uuid.New(), uuid.New(), uuid.New()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{
			ID:             agentID,
			AccountID:      accountID,
			OwnerAccountID: ownerID,
			Status:         entity.AgentStatusDisabled,
		}, nil)
	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, ownerID).
		Return(entity.Membership{}, entity.ErrMembershipNotFound)

	_, err := h.service.Enable(context.Background(), h.workspaceID, agentID)
	if !errors.Is(err, entity.ErrAgentOwnerInvalid) {
		t.Fatalf("Enable error = %v, want ErrAgentOwnerInvalid", err)
	}
}

func TestAnApprovedProposalCannotBeApprovedTwice(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	proposalID := uuid.New()

	h.proposals.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, proposalID).
		Return(entity.AgentProposal{
			ID:          proposalID,
			WorkspaceID: h.workspaceID,
			Status:      entity.AgentProposalApplied,
		}, nil)

	_, err := h.service.Approve(context.Background(), h.workspaceID, proposalID, nil)

	if !errors.Is(err, entity.ErrAgentProposalSettled) {
		t.Fatalf(
			"Approve error = %v, want ErrAgentProposalSettled. Approving twice would apply the "+
				"agent's change twice.",
			err,
		)
	}
}

func TestATokenMayNotRegisterOrApproveOnAnAgentsBehalf(t *testing.T) {
	ctrl := gomock.NewController(t)

	authorizer := authorizersvc.NewMockAuthorizer(ctrl)
	authorizer.EXPECT().
		Decide(gomock.Any(), gomock.Any()).
		Return(entity.Decision{
			Actor: entity.Actor{Kind: entity.ActorKindToken, AccountID: uuid.New()},
			Role:  entity.MembershipRoleAdmin,
		}, nil).
		AnyTimes()

	svc := agentsvc.New(
		agentrepo.NewMockAgent(ctrl),
		runnerrepo.NewMockRunner(ctrl),
		agentsettingrepo.NewMockAgentSetting(ctrl),
		workspaceagentsettingrepo.NewMockWorkspaceAgentSetting(ctrl),
		agentproposalrepo.NewMockAgentProposal(ctrl),
		accountrepo.NewMockAccount(ctrl),
		membershiprepo.NewMockMembership(ctrl),
		projectrepo.NewMockProject(ctrl),
		projectrepo.NewMockProjectMember(ctrl),
		apitokenrepo.NewMockAPIToken(ctrl),
		teamrepo.NewMockTeam(ctrl),
		activityrepo.NewMockActivity(ctrl),
		workflowstaterepo.NewMockWorkflowState(ctrl),
		(service.Issues)(nil),
		(service.IssueComments)(nil),
		docsvc.NewMockDocs(ctrl),
		questionrepo.NewMockIssueQuestion(ctrl),
		authorizer,
		transactorrepo.NewMockTransactor(ctrl),
		silentAudit(ctrl),
	)

	if _, err := svc.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: uuid.New(),
		Name:        "triage-bot",
		Scopes:      readScopes(),
		AllTeams:    true,
	}); !errors.Is(err, entity.ErrAPITokenMintForbidden) {
		t.Fatalf("Register error = %v, want ErrAPITokenMintForbidden", err)
	}
}

func TestRotatingACredentialRevokesTheOldOneAndKeepsWhatTheAgentMayDo(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	agentID, accountID := uuid.New(), uuid.New()

	scopes := entity.APIScopeSet{
		entity.NewAPIScope(entity.ResourceIssue, entity.ActionManage),
	}
	grants := entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}}

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{
			ID:          agentID,
			WorkspaceID: h.workspaceID,
			AccountID:   accountID,
			Name:        "opsy",
			Status:      entity.AgentStatusActive,
		}, nil)

	h.tokens.EXPECT().
		ListByOwner(gomock.Any(), accountID).
		Return([]entity.APIToken{{AccountID: accountID, Scopes: scopes, Grants: grants}}, nil)

	revoked := false

	h.tokens.EXPECT().
		RevokeAllByAccount(gomock.Any(), accountID, gomock.Any()).
		DoAndReturn(func(context.Context, uuid.UUID, time.Time) error {
			revoked = true

			return nil
		})

	var minted entity.APIToken

	h.tokens.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, token entity.APIToken) (entity.APIToken, error) {
			if !revoked {
				t.Error("a new credential was minted before the old one was revoked")
			}

			minted = token
			token.ID = uuid.New()

			return token, nil
		})

	rotated, err := h.service.Rotate(context.Background(), h.workspaceID, agentID)
	if err != nil {
		t.Fatalf("Rotate: %v", err)
	}

	if rotated.Value == "" {
		t.Fatal("rotation returned no credential, so there is nothing to give anybody")
	}

	if !revoked {
		t.Fatal(
			"the old credential was never revoked, so a leaked one keeps working after somebody " +
				"rotated precisely to stop it",
		)
	}

	if len(minted.Scopes) != len(scopes) {
		t.Fatalf(
			"the new credential carries %d scopes, want %d; rotating must not quietly change "+
				"what the agent may do",
			len(minted.Scopes), len(scopes),
		)
	}

	if len(minted.Grants) != 1 || !minted.Grants[0].AllTeams {
		t.Fatalf("the new credential lost the teams the old one reached: %+v", minted.Grants)
	}
}

func TestADisabledAgentCannotBeHandedAFreshCredential(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	agentID := uuid.New()
	disabledAt := time.Now().UTC()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{
			ID:          agentID,
			WorkspaceID: h.workspaceID,
			AccountID:   uuid.New(),
			Status:      entity.AgentStatusDisabled,
			DisabledAt:  &disabledAt,
		}, nil)

	if _, err := h.service.Rotate(context.Background(), h.workspaceID, agentID); !errors.Is(
		err, entity.ErrAgentDisabled,
	) {
		t.Fatalf(
			"Rotate = %v, want the disabled agent refused; rotating one back to life would undo "+
				"a revocation somebody made deliberately",
			err,
		)
	}
}

func TestAMemberRegistersAnAgentThatActsForItself(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	var registered entity.Agent

	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, h.adminID).
		Return(entity.Membership{Role: entity.MembershipRoleMember}, nil)
	expectActivePerson(h, h.adminID)

	h.accounts.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, account entity.Account) (entity.Account, error) {
			account.ID = uuid.New()

			return account, nil
		})

	h.members.EXPECT().Create(gomock.Any(), gomock.Any()).Return(entity.Membership{}, nil)
	h.agents.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, agent entity.Agent) (entity.Agent, error) {
			agent.ID = uuid.New()
			registered = agent

			return agent, nil
		})
	h.tokens.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, token entity.APIToken) (entity.APIToken, error) {
			return token, nil
		})

	if _, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Scopes:      readScopes(),
		AllTeams:    true,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if registered.OwnerAccountID != h.adminID {
		t.Fatal(
			"a member registered an agent and it was recorded against somebody else. An agent " +
				"carries its owner's authority, so the owner is the whole bound.",
		)
	}
}

func TestAMemberIsShownOnlyTheAgentsItActsFor(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	mine := entity.Agent{
		ID:             uuid.New(),
		WorkspaceID:    h.workspaceID,
		AccountID:      uuid.New(),
		OwnerAccountID: h.adminID,
		Name:           "mine",
	}
	theirs := entity.Agent{ID: uuid.New(), OwnerAccountID: uuid.New(), Name: "theirs"}

	h.agents.EXPECT().
		ListByWorkspaceID(gomock.Any(), h.workspaceID).
		Return([]entity.Agent{mine, theirs}, nil)

	h.accounts.EXPECT().
		ListByIDs(gomock.Any(), []uuid.UUID{h.adminID}).
		Return([]entity.Account{{ID: h.adminID, DisplayName: "Rae"}}, nil)
	revokedAt := time.Now().UTC()
	h.tokens.EXPECT().
		ListLatestByOwners(gomock.Any(), []uuid.UUID{mine.AccountID}).
		Return([]entity.APIToken{{
			AccountID: mine.AccountID,
			Scopes:    readScopes(),
			Grants:    entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}},
			RevokedAt: &revokedAt,
		}}, nil)

	listed, err := h.service.List(context.Background(), h.workspaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(listed) != 1 || listed[0].Agent.ID != mine.ID {
		t.Fatalf(
			"a member was shown %d agents, want only the one it acts for. The list names the "+
				"owner of every agent, so somebody else's is somebody else's business.",
			len(listed),
		)
	}

	if !listed[0].Authority.AllTeams || len(listed[0].Authority.Scopes) != 1 {
		t.Fatalf("agent authority = %+v, want the latest credential's workspace authority", listed[0].Authority)
	}
}

func TestAnAgentSomebodyElseActsForIsNotThereToDisable(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	agentID := uuid.New()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{ID: agentID, OwnerAccountID: uuid.New()}, nil)

	if err := h.service.Disable(
		context.Background(), h.workspaceID, agentID,
	); !errors.Is(err, entity.ErrAgentNotFound) {
		t.Fatalf(
			"a member disabling an agent it does not act for: err = %v, want not found. "+
				"Refusing it any other way would confirm the agent exists.",
			err,
		)
	}
}

func TestAnAgentSomebodyElseActsForKeepsItsCredential(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	agentID := uuid.New()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{ID: agentID, OwnerAccountID: uuid.New()}, nil)

	if _, err := h.service.Rotate(
		context.Background(), h.workspaceID, agentID,
	); !errors.Is(err, entity.ErrAgentNotFound) {
		t.Fatalf(
			"a member rotated the credential of an agent it does not act for: err = %v, want "+
				"not found",
			err,
		)
	}
}

func TestAMemberDoesNotRatifyWhatATeamHeld(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	if _, err := h.service.Waiting(
		context.Background(), h.workspaceID,
	); !errors.Is(err, entity.ErrAccountForbidden) {
		t.Fatalf("a member reading the approval queue: err = %v, want forbidden", err)
	}

	if _, err := h.service.Approve(
		context.Background(), h.workspaceID, uuid.New(), nil,
	); !errors.Is(err, entity.ErrAccountForbidden) {
		t.Fatalf(
			"a member approved a held write: err = %v, want forbidden. A team holds an agent's "+
				"writes so that somebody who runs the workspace agrees to them, and letting a "+
				"member registering agents also ratify them would answer the hold with itself.",
			err,
		)
	}
}

func TestTheScopesOfferedAreTheOnesRegistrationWouldAccept(t *testing.T) {
	adminOnly := adminOnlyScopes()

	for _, test := range []struct {
		role    entity.MembershipRole
		offered bool
	}{
		{role: entity.MembershipRoleAdmin, offered: true},
		{role: entity.MembershipRoleMember, offered: false},
		{role: entity.MembershipRoleViewer, offered: false},
	} {
		t.Run(string(test.role), func(t *testing.T) {
			h := newHarness(t, test.role)

			h.members.EXPECT().
				Get(gomock.Any(), h.workspaceID, h.adminID).
				Return(entity.Membership{Role: test.role}, nil)
			expectActivePerson(h, h.adminID)

			scopes, err := h.service.GrantableScopes(context.Background(), h.workspaceID)
			if err != nil {
				t.Fatalf("GrantableScopes error = %v, want nil", err)
			}

			if got := adminOnly.SubsetOf(scopes); got != test.offered {
				t.Fatalf(
					"%s offered %v = %t, want %t. The register form must not put on offer what "+
						"registration itself refuses.",
					test.role,
					adminOnly,
					got,
					test.offered,
				)
			}
		})
	}
}

func TestAViewerIsOfferedNothingItCouldNotAlreadyDo(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleViewer)

	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, h.adminID).
		Return(entity.Membership{Role: entity.MembershipRoleViewer}, nil)
	expectActivePerson(h, h.adminID)

	scopes, err := h.service.GrantableScopes(context.Background(), h.workspaceID)
	if err != nil {
		t.Fatalf("GrantableScopes error = %v, want nil", err)
	}

	if len(scopes) == 0 {
		t.Fatal("a viewer was offered nothing at all, so the register form would be empty")
	}

	for _, scope := range scopes {
		switch scope.Action() {
		case entity.ActionRead:
		case entity.ActionManage:
			switch scope.Resource() {
			case entity.ResourceSavedView, entity.ResourceComment, entity.ResourceNotification, entity.ResourceKnowledge:
			default:
				t.Errorf("a viewer was offered %s, which it cannot do itself", scope)
			}
		default:
			t.Errorf("a viewer was offered %s, which it cannot do itself", scope)
		}
	}
}

func TestAnAgentsOwnCredentialCannotAskWhatItMayGrant(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	ctrl := gomock.NewController(t)
	authorizer := authorizersvc.NewMockAuthorizer(ctrl)
	authorizer.EXPECT().
		Decide(gomock.Any(), gomock.Any()).
		Return(entity.Decision{
			Actor: entity.Actor{Kind: entity.ActorKindToken, AccountID: h.adminID},
			Role:  entity.MembershipRoleAdmin,
		}, nil)

	h.authorizer = authorizer

	_, err := agentsvc.New(
		h.agents,
		h.runners,
		agentsettingrepo.NewMockAgentSetting(ctrl),
		workspaceagentsettingrepo.NewMockWorkspaceAgentSetting(ctrl),
		h.proposals,
		h.accounts,
		h.members,
		h.projects,
		h.projectMembers,
		h.tokens,
		teamrepo.NewMockTeam(ctrl),
		activityrepo.NewMockActivity(ctrl),
		workflowstaterepo.NewMockWorkflowState(ctrl),
		h.issues,
		(service.IssueComments)(nil),
		docsvc.NewMockDocs(ctrl),
		h.questions,
		authorizer,
		transactorrepo.NewMockTransactor(ctrl),
		silentAudit(ctrl),
	).GrantableScopes(context.Background(), h.workspaceID)

	if !errors.Is(err, entity.ErrAPITokenMintForbidden) {
		t.Fatalf("GrantableScopes error = %v, want ErrAPITokenMintForbidden", err)
	}
}

func TestAnAgentCannotBeMintedWithTeamManagementByAnyone(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, h.adminID).
		Return(entity.Membership{Role: entity.MembershipRoleAdmin}, nil)
	expectActivePerson(h, h.adminID)

	_, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Scopes: entity.APIScopeSet{
			entity.NewAPIScope(entity.ResourceTeam, entity.ActionRead),
			entity.NewAPIScope(entity.ResourceTeam, entity.ActionManage),
		},
		AllTeams: true,
	})

	if !errors.Is(err, entity.ErrAPITokenScopeExceeds) {
		t.Fatalf(
			"Register error = %v, want ErrAPITokenScopeExceeds. An admin may create teams, but "+
				"an agent is never lent that, so an admin cannot hand it over either.",
			err,
		)
	}
}

func TestTheScopesOfferedForAnAgentLeaveOutTeamManagement(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, h.adminID).
		Return(entity.Membership{Role: entity.MembershipRoleAdmin}, nil)
	expectActivePerson(h, h.adminID)

	offered, err := h.service.GrantableScopes(context.Background(), h.workspaceID)
	if err != nil {
		t.Fatalf("GrantableScopes: %v", err)
	}

	if offered.Permits(entity.ResourceTeam, entity.ActionManage) {
		t.Fatal(
			"the register form is offered team management. What it offers is what norn_whoami " +
				"will report, and no tool stands behind it.",
		)
	}

	if !offered.Permits(entity.ResourceTeam, entity.ActionRead) {
		t.Fatal("the register form is not offered team reading, which an agent needs to file an issue")
	}
}

func TestEnablingAnAgentDoesNotCarryTeamManagementForward(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	agentID, accountID, ownerID := uuid.New(), uuid.New(), uuid.New()
	disabledAt := time.Now().UTC()

	h.agents.EXPECT().GetByID(gomock.Any(), h.workspaceID, agentID).Return(entity.Agent{
		ID:             agentID,
		WorkspaceID:    h.workspaceID,
		AccountID:      accountID,
		OwnerAccountID: ownerID,
		Name:           "opsy",
		Status:         entity.AgentStatusDisabled,
		DisabledAt:     &disabledAt,
	}, nil)
	expectActiveOwner(h, ownerID)
	h.tokens.EXPECT().
		GetLatestByOwner(gomock.Any(), accountID).
		Return(entity.APIToken{
			AccountID: accountID,
			Scopes: entity.APIScopeSet{
				entity.NewAPIScope(entity.ResourceIssue, entity.ActionManage),
				entity.NewAPIScope(entity.ResourceTeam, entity.ActionManage),
			},
			Grants: entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}},
		}, nil)
	h.agents.EXPECT().Enable(gomock.Any(), h.workspaceID, agentID).Return(nil)
	h.tokens.EXPECT().RevokeAllByAccount(gomock.Any(), accountID, gomock.Any()).Return(nil)
	h.members.EXPECT().
		SetDeactivated(gomock.Any(), h.workspaceID, accountID, nil).
		Return(entity.Membership{}, nil)

	var minted entity.APIToken
	h.tokens.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, token entity.APIToken) (entity.APIToken, error) {
			minted = token

			return token, nil
		})

	if _, err := h.service.Enable(context.Background(), h.workspaceID, agentID); err != nil {
		t.Fatalf("Enable: %v", err)
	}

	if minted.Scopes.Permits(entity.ResourceTeam, entity.ActionManage) {
		t.Fatalf(
			"re-enabling an agent minted %v. The old credential is where a withheld scope comes "+
				"back from, so the ceiling has to hold on the way out as well.",
			minted.Scopes,
		)
	}

	if !minted.Scopes.Permits(entity.ResourceIssue, entity.ActionManage) {
		t.Fatalf("re-enabling an agent minted %v, losing authority it should have kept", minted.Scopes)
	}
}

func TestRotatingAnAgentWhoseOnlyAuthorityIsWithheldRefusesRatherThanMintingNothing(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	agentID, accountID, ownerID := uuid.New(), uuid.New(), uuid.New()

	h.agents.EXPECT().GetByID(gomock.Any(), h.workspaceID, agentID).Return(entity.Agent{
		ID:             agentID,
		WorkspaceID:    h.workspaceID,
		AccountID:      accountID,
		OwnerAccountID: ownerID,
		Name:           "opsy",
		Status:         entity.AgentStatusActive,
	}, nil)
	h.tokens.EXPECT().
		ListByOwner(gomock.Any(), accountID).
		Return([]entity.APIToken{{
			AccountID: accountID,
			Scopes:    entity.APIScopeSet{entity.NewAPIScope(entity.ResourceTeam, entity.ActionManage)},
			Grants:    entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}},
		}}, nil)

	_, err := h.service.Rotate(context.Background(), h.workspaceID, agentID)

	if !errors.Is(err, entity.ErrAgentAuthorityMissing) {
		t.Fatalf(
			"Rotate error = %v, want ErrAgentAuthorityMissing. A token has to carry at least one "+
				"scope, so an agent left with none must be told, not handed a credential the "+
				"store will reject.",
			err,
		)
	}
}

func expectRegistrationWrites(h *harness) {
	h.accounts.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, account entity.Account) (entity.Account, error) {
			account.ID = uuid.New()

			return account, nil
		})
	h.members.EXPECT().Create(gomock.Any(), gomock.Any()).Return(entity.Membership{}, nil)
	h.tokens.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, token entity.APIToken) (entity.APIToken, error) {
			return token, nil
		})
}

func TestOnlyAnAdministratorMayOpenAnAgentToTheWholeWorkspace(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	expectActiveOwner(h, h.adminID)

	_, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Scopes:      readScopes(),
		AllTeams:    true,
		Scope:       entity.AgentScopeWorkspace,
	})

	if !errors.Is(err, entity.ErrAgentScopeForbidden) {
		t.Fatalf("a member opening an agent to the workspace returned %v, want %v",
			err, entity.ErrAgentScopeForbidden)
	}
}

func TestAProjectScopeNeedsTheRegistrarOnThatProject(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)
	project := uuid.New()

	expectActiveOwner(h, h.adminID)
	h.projects.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, project).
		Return(entity.Project{ID: project}, nil)
	h.projectMembers.EXPECT().
		Get(gomock.Any(), project, h.adminID).
		Return(entity.ProjectMembership{}, entity.ErrProjectMembershipNotFound)

	_, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Scopes:      readScopes(),
		AllTeams:    true,
		Scope:       entity.AgentScopeProject,
		ProjectID:   &project,
	})

	if !errors.Is(err, entity.ErrAgentScopeForbidden) {
		t.Fatalf("registering a project agent from outside the project returned %v, want %v",
			err, entity.ErrAgentScopeForbidden)
	}
}

func TestAProjectScopedAgentIsStoredWithItsProject(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)
	project := uuid.New()

	var created entity.Agent

	expectActiveOwner(h, h.adminID)
	h.projects.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, project).
		Return(entity.Project{ID: project}, nil)
	h.projectMembers.EXPECT().
		Get(gomock.Any(), project, h.adminID).
		Return(entity.ProjectMembership{ProjectID: project, AccountID: h.adminID}, nil)
	expectRegistrationWrites(h)

	h.agents.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, agent entity.Agent) (entity.Agent, error) {
			agent.ID = uuid.New()
			created = agent

			return agent, nil
		})

	if _, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Scopes:      readScopes(),
		AllTeams:    true,
		Scope:       entity.AgentScopeProject,
		ProjectID:   &project,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if created.Scope != entity.AgentScopeProject {
		t.Fatalf("stored scope = %q, want project", created.Scope)
	}

	if created.ProjectID == nil || *created.ProjectID != project {
		t.Fatalf("stored project = %v, want %s", created.ProjectID, project)
	}
}

func TestAnAgentRegisteredWithoutAScopeStaysWithItsOwner(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	var created entity.Agent

	expectActiveOwner(h, h.adminID)
	expectRegistrationWrites(h)

	h.agents.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, agent entity.Agent) (entity.Agent, error) {
			agent.ID = uuid.New()
			created = agent

			return agent, nil
		})

	if _, err := h.service.Register(context.Background(), service.RegisterAgentInput{
		WorkspaceID: h.workspaceID,
		Name:        "triage-bot",
		Scopes:      readScopes(),
		AllTeams:    true,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if created.Scope != entity.AgentScopeMember {
		t.Fatalf("stored scope = %q, want member", created.Scope)
	}
}

func TestOnlyTheOwnerOrAnAdministratorMayChangeAnAgentsScope(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, gomock.Any()).
		Return(entity.Agent{OwnerAccountID: uuid.New()}, nil)

	_, err := h.service.Rescope(context.Background(), service.RescopeAgentInput{
		WorkspaceID: h.workspaceID,
		AgentID:     uuid.New(),
		Scope:       entity.AgentScopeMember,
	})

	if !errors.Is(err, entity.ErrAgentNotFound) {
		t.Fatalf("rescoping somebody else's agent returned %v, want %v", err, entity.ErrAgentNotFound)
	}
}

func TestChangingAScopeIsWrittenAndRecorded(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)
	agentID := uuid.New()

	agent := entity.Agent{
		ID:             agentID,
		WorkspaceID:    h.workspaceID,
		AccountID:      uuid.New(),
		OwnerAccountID: h.adminID,
		Name:           "triage-bot",
		Status:         entity.AgentStatusActive,
	}

	h.agents.EXPECT().GetByID(gomock.Any(), h.workspaceID, agentID).Return(agent, nil)
	h.agents.EXPECT().
		SetScope(gomock.Any(), h.workspaceID, agentID, entity.AgentScopeWorkspace, nil).
		DoAndReturn(func(
			_ context.Context,
			_, _ uuid.UUID,
			scope entity.AgentScope,
			_ *uuid.UUID,
		) (entity.Agent, error) {
			saved := agent
			saved.Scope = scope

			return saved, nil
		})

	expectActivePerson(h, h.adminID)
	h.tokens.EXPECT().
		GetLatestByOwner(gomock.Any(), agent.AccountID).
		Return(entity.APIToken{
			Scopes: readScopes(),
			Grants: entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}},
		}, nil)

	owned, err := h.service.Rescope(context.Background(), service.RescopeAgentInput{
		WorkspaceID: h.workspaceID,
		AgentID:     agentID,
		Scope:       entity.AgentScopeWorkspace,
	})
	if err != nil {
		t.Fatalf("Rescope: %v", err)
	}

	if owned.Agent.Scope != entity.AgentScopeWorkspace {
		t.Fatalf("scope = %q, want workspace", owned.Agent.Scope)
	}

	if len(h.recorded) != 1 || h.recorded[0].Action != entity.AuditAgentRescoped {
		t.Fatalf("audit = %v, want one agent.scope_changed entry", h.recorded)
	}
}

func TestOnlyTheOwnerOrAnAdministratorMayMoveAnAgentToNorn(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, gomock.Any()).
		Return(entity.Agent{OwnerAccountID: uuid.New()}, nil)

	_, err := h.service.SetExecution(context.Background(), service.SetAgentExecutionInput{
		WorkspaceID: h.workspaceID,
		AgentID:     uuid.New(),
		Execution:   entity.AgentExecutionHosted,
	})

	if !errors.Is(err, entity.ErrAgentNotFound) {
		t.Fatalf("moving somebody else's agent returned %v, want %v", err, entity.ErrAgentNotFound)
	}
}

func TestAnExecutionNobodyOffersIsRefusedBeforeTheAgentIsRead(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	_, err := h.service.SetExecution(context.Background(), service.SetAgentExecutionInput{
		WorkspaceID: h.workspaceID,
		AgentID:     uuid.New(),
		Execution:   "cloud",
	})

	var validation entity.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("an unknown execution returned %v, want a validation error", err)
	}
}

func TestMovingAnAgentToNornIsWrittenAndRecordedOnce(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)
	agentID := uuid.New()

	agent := entity.Agent{
		ID:             agentID,
		WorkspaceID:    h.workspaceID,
		AccountID:      uuid.New(),
		OwnerAccountID: h.adminID,
		Name:           "helper",
		Status:         entity.AgentStatusActive,
	}
	hosted := agent
	hosted.Execution = entity.AgentExecutionHosted

	gomock.InOrder(
		h.agents.EXPECT().GetByID(gomock.Any(), h.workspaceID, agentID).Return(agent, nil),
		h.agents.EXPECT().
			SetExecution(gomock.Any(), h.workspaceID, agentID, entity.AgentExecutionHosted).
			Return(hosted, nil),
		h.agents.EXPECT().GetByID(gomock.Any(), h.workspaceID, agentID).Return(hosted, nil),
	)

	expectActivePerson(h, h.adminID)
	expectActivePerson(h, h.adminID)
	h.tokens.EXPECT().
		GetLatestByOwner(gomock.Any(), agent.AccountID).
		Return(entity.APIToken{
			Scopes: readScopes(),
			Grants: entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}},
		}, nil).
		Times(2)

	for range 2 {
		owned, err := h.service.SetExecution(context.Background(), service.SetAgentExecutionInput{
			WorkspaceID: h.workspaceID,
			AgentID:     agentID,
			Execution:   entity.AgentExecutionHosted,
		})
		if err != nil {
			t.Fatalf("SetExecution: %v", err)
		}

		if !owned.Agent.Hosted() {
			t.Fatalf("execution = %q, want hosted", owned.Agent.Execution)
		}
	}

	if len(h.recorded) != 1 || h.recorded[0].Action != entity.AuditAgentExecution {
		t.Fatalf("audit = %v, want one agent.execution_changed entry for one actual change", h.recorded)
	}
}

func TestTheDelegatableListingReadsEachAgentsScope(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	project := uuid.New()
	issueID := uuid.New()

	mine := entity.Agent{ID: uuid.New(), Name: "mine", OwnerAccountID: h.adminID}
	theirs := entity.Agent{ID: uuid.New(), Name: "theirs", OwnerAccountID: uuid.New()}
	open := entity.Agent{
		ID:             uuid.New(),
		Name:           "open",
		OwnerAccountID: uuid.New(),
		Scope:          entity.AgentScopeWorkspace,
	}
	scoped := entity.Agent{
		ID:             uuid.New(),
		Name:           "scoped",
		OwnerAccountID: uuid.New(),
		Scope:          entity.AgentScopeProject,
		ProjectID:      &project,
	}
	retired := entity.Agent{
		ID:             uuid.New(),
		Name:           "retired",
		OwnerAccountID: h.adminID,
		Status:         entity.AgentStatusDisabled,
	}
	hosted := entity.Agent{
		ID:             uuid.New(),
		Name:           "hosted",
		OwnerAccountID: h.adminID,
		Execution:      entity.AgentExecutionHosted,
	}

	h.issues.EXPECT().
		Get(gomock.Any(), h.workspaceID, issueID).
		Return(entity.Issue{ID: issueID, ProjectID: project}, nil)
	h.agents.EXPECT().
		ListByWorkspaceID(gomock.Any(), h.workspaceID).
		Return([]entity.Agent{mine, theirs, open, scoped, retired, hosted}, nil)
	h.projectMembers.EXPECT().
		ListByAccountID(gomock.Any(), h.workspaceID, h.adminID).
		Return([]entity.ProjectMembership{{ProjectID: project, AccountID: h.adminID}}, nil)

	agents, err := h.service.Delegatable(context.Background(), h.workspaceID, issueID)
	if err != nil {
		t.Fatalf("Delegatable: %v", err)
	}

	names := make([]string, 0, len(agents))
	for _, agent := range agents {
		names = append(names, agent.Name)
	}

	want := []string{"mine", "open", "scoped"}

	if !reflect.DeepEqual(names, want) {
		t.Fatalf("delegatable agents = %v, want %v", names, want)
	}
}

func TestAWorkspaceScopeDoesNotLetAStrangerDisableAnAgent(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)
	agentID := uuid.New()

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, agentID).
		Return(entity.Agent{
			ID:             agentID,
			OwnerAccountID: uuid.New(),
			Scope:          entity.AgentScopeWorkspace,
		}, nil).
		AnyTimes()

	if err := h.service.Disable(context.Background(), h.workspaceID, agentID); !errors.Is(err, entity.ErrAgentNotFound) {
		t.Fatalf("disabling a workspace agent somebody else owns returned %v, want %v",
			err, entity.ErrAgentNotFound)
	}

	if _, err := h.service.Rotate(context.Background(), h.workspaceID, agentID); !errors.Is(err, entity.ErrAgentNotFound) {
		t.Fatalf("rotating a workspace agent somebody else owns returned %v, want %v",
			err, entity.ErrAgentNotFound)
	}

	if _, err := h.service.Get(context.Background(), h.workspaceID, agentID); !errors.Is(err, entity.ErrAgentNotFound) {
		t.Fatalf("reading a workspace agent somebody else owns returned %v, want %v",
			err, entity.ErrAgentNotFound)
	}
}

func TestAScopeWithdrawnFromTheCatalogGrantsNothingButKeepsTheAgentListed(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	agent := entity.Agent{
		ID:             uuid.New(),
		WorkspaceID:    h.workspaceID,
		AccountID:      uuid.New(),
		OwnerAccountID: h.adminID,
		Name:           "from-before-checks-went",
	}

	h.agents.EXPECT().ListByWorkspaceID(gomock.Any(), h.workspaceID).Return([]entity.Agent{agent}, nil)
	h.accounts.EXPECT().ListByIDs(gomock.Any(), []uuid.UUID{h.adminID}).Return([]entity.Account{{ID: h.adminID}}, nil)
	h.tokens.EXPECT().
		ListLatestByOwners(gomock.Any(), []uuid.UUID{agent.AccountID}).
		Return([]entity.APIToken{{
			AccountID: agent.AccountID,
			Scopes:    entity.APIScopeSet{"check:manage", "check:read", "issue:read"},
			Grants:    entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}},
		}}, nil)

	listed, err := h.service.List(context.Background(), h.workspaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(listed) != 1 || !reflect.DeepEqual(listed[0].Authority.Scopes, readScopes()) {
		t.Fatalf("listed = %+v, want the agent with only the scopes the catalog still offers", listed)
	}
}

func TestAnAgentWithoutAuthorityIsListedMarkedRatherThanHidingTheRoster(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	broken := entity.Agent{ID: uuid.New(), WorkspaceID: h.workspaceID, AccountID: uuid.New(), OwnerAccountID: h.adminID}
	healthy := entity.Agent{ID: uuid.New(), WorkspaceID: h.workspaceID, AccountID: uuid.New(), OwnerAccountID: h.adminID}

	h.agents.EXPECT().ListByWorkspaceID(gomock.Any(), h.workspaceID).Return([]entity.Agent{broken, healthy}, nil)
	h.accounts.EXPECT().ListByIDs(gomock.Any(), []uuid.UUID{h.adminID}).Return([]entity.Account{{ID: h.adminID}}, nil)
	h.tokens.EXPECT().
		ListLatestByOwners(gomock.Any(), []uuid.UUID{broken.AccountID, healthy.AccountID}).
		Return([]entity.APIToken{{
			AccountID: healthy.AccountID,
			Scopes:    readScopes(),
			Grants:    entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}},
		}}, nil)

	listed, err := h.service.List(context.Background(), h.workspaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(listed) != 2 {
		t.Fatalf("listed %d agents, want both", len(listed))
	}

	if !listed[0].AuthorityMissing || len(listed[0].Authority.Scopes) != 0 {
		t.Errorf("broken agent = %+v, want it marked without authority", listed[0])
	}

	if listed[1].AuthorityMissing || len(listed[1].Authority.Scopes) != 1 {
		t.Errorf("healthy agent = %+v, want its authority", listed[1])
	}
}

func TestOpeningAnAgentWithoutAuthorityStillSaysSo(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)
	agent := entity.Agent{ID: uuid.New(), WorkspaceID: h.workspaceID, AccountID: uuid.New(), OwnerAccountID: h.adminID}

	h.agents.EXPECT().GetByID(gomock.Any(), h.workspaceID, agent.ID).Return(agent, nil)
	h.accounts.EXPECT().GetByID(gomock.Any(), h.adminID).Return(entity.Account{ID: h.adminID}, nil)
	h.tokens.EXPECT().GetLatestByOwner(gomock.Any(), agent.AccountID).Return(entity.APIToken{}, entity.ErrAPITokenNotFound)

	if _, err := h.service.Get(context.Background(), h.workspaceID, agent.ID); !errors.Is(err, entity.ErrAgentAuthorityMissing) {
		t.Fatalf("Get error = %v, want ErrAgentAuthorityMissing", err)
	}
}

func expectGrantor(h *harness, role entity.MembershipRole) {
	h.members.EXPECT().
		Get(gomock.Any(), h.workspaceID, h.adminID).
		Return(entity.Membership{Role: role}, nil)
	h.accounts.EXPECT().
		GetByID(gomock.Any(), h.adminID).
		Return(entity.Account{
			ID:     h.adminID,
			Kind:   entity.AccountKindPerson,
			Status: entity.AccountStatusActive,
		}, nil)
}

func ownAgent(h *harness) entity.Agent {
	agent := entity.Agent{
		ID:             uuid.New(),
		WorkspaceID:    h.workspaceID,
		AccountID:      uuid.New(),
		OwnerAccountID: h.adminID,
		Name:           "triage-bot",
		Status:         entity.AgentStatusActive,
	}

	h.agents.EXPECT().GetByID(gomock.Any(), h.workspaceID, agent.ID).Return(agent, nil)

	return agent
}

func TestAnOwnerChangesWhatTheirAgentMayDoWithoutANewCredential(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)
	agent := ownAgent(h)
	teamID := uuid.New()
	tokenID := uuid.New()

	widened := entity.APIScopeSet{
		entity.NewAPIScope(entity.ResourceIssue, entity.ActionRead),
		entity.NewAPIScope(entity.ResourceIssue, entity.ActionManage),
	}

	expectGrantor(h, entity.MembershipRoleMember)
	h.tokens.EXPECT().
		GetLatestByOwner(gomock.Any(), agent.AccountID).
		Return(entity.APIToken{
			ID:     tokenID,
			Scopes: readScopes(),
			Grants: entity.APITokenGrants{{WorkspaceID: h.workspaceID, AllTeams: true}},
		}, nil)

	var rewritten entity.APITokenGrant
	var rewrittenScopes entity.APIScopeSet

	h.tokens.EXPECT().
		SetAuthority(gomock.Any(), tokenID, gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ uuid.UUID, scopes entity.APIScopeSet, grant entity.APITokenGrant) error {
			rewrittenScopes, rewritten = scopes, grant

			return nil
		})

	var runners entity.RequestedAuthority

	h.runners.EXPECT().
		SetAuthorityByAgent(gomock.Any(), agent.ID, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ uuid.UUID, authority entity.RequestedAuthority) error {
			runners = authority

			return nil
		})

	expectActivePerson(h, h.adminID)
	h.tokens.EXPECT().
		GetLatestByOwner(gomock.Any(), agent.AccountID).
		Return(entity.APIToken{
			ID:     tokenID,
			Scopes: widened,
			Grants: entity.APITokenGrants{{WorkspaceID: h.workspaceID, TeamIDs: []uuid.UUID{teamID}}},
		}, nil)

	owned, err := h.service.Reauthorize(context.Background(), service.ReauthorizeAgentInput{
		WorkspaceID: h.workspaceID,
		AgentID:     agent.ID,
		Scopes:      widened,
		TeamIDs:     []uuid.UUID{teamID},
	})
	if err != nil {
		t.Fatalf("Reauthorize: %v", err)
	}

	if !reflect.DeepEqual(rewrittenScopes, widened.Normalized()) {
		t.Fatalf("credential scopes = %v, want %v", rewrittenScopes, widened.Normalized())
	}

	if rewritten.WorkspaceID != h.workspaceID || rewritten.AllTeams ||
		!reflect.DeepEqual(rewritten.TeamIDs, []uuid.UUID{teamID}) {
		t.Fatalf("credential reach = %+v, want only team %s in this workspace", rewritten, teamID)
	}

	if !reflect.DeepEqual(runners.Scopes, rewrittenScopes) || runners.AllTeams ||
		!reflect.DeepEqual(runners.TeamIDs, []uuid.UUID{teamID}) {
		t.Fatalf("enrolled runners kept %+v, want the credential's new authority", runners)
	}

	if owned.Authority.AllTeams || len(owned.Authority.Scopes) != len(widened) {
		t.Fatalf("returned authority = %+v, want the saved one", owned.Authority)
	}

	if len(h.recorded) != 1 || h.recorded[0].Action != entity.AuditAgentReauthorized {
		t.Fatalf("audit = %v, want one agent.authority_changed entry", h.recorded)
	}

	if added := h.recorded[0].Detail["scopes_added"]; added != "issue:manage" {
		t.Fatalf("recorded scopes_added = %q, want issue:manage", added)
	}

	if removed := h.recorded[0].Detail["scopes_removed"]; removed != "" {
		t.Fatalf("recorded scopes_removed = %q, want none", removed)
	}
}

func TestAnAgentCannotBeGivenMoreThanThePersonEditingItHolds(t *testing.T) {
	for name, scopes := range map[string]entity.APIScopeSet{
		"an administrator's permission": adminOnlyScopes(),
		"team management":               {entity.NewAPIScope(entity.ResourceTeam, entity.ActionManage)},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, entity.MembershipRoleMember)
			agent := ownAgent(h)

			expectGrantor(h, entity.MembershipRoleMember)

			_, err := h.service.Reauthorize(context.Background(), service.ReauthorizeAgentInput{
				WorkspaceID: h.workspaceID,
				AgentID:     agent.ID,
				Scopes:      scopes,
				AllTeams:    true,
			})

			if !errors.Is(err, entity.ErrAPITokenScopeExceeds) {
				t.Fatalf("Reauthorize returned %v, want %v", err, entity.ErrAPITokenScopeExceeds)
			}
		})
	}
}

func TestAnAgentCannotReachATeamThePersonEditingItCannot(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)
	agent := ownAgent(h)
	h.reach = &entity.TeamScope{WorkspaceID: h.workspaceID, TeamIDs: []uuid.UUID{uuid.New()}}

	expectGrantor(h, entity.MembershipRoleMember)

	_, err := h.service.Reauthorize(context.Background(), service.ReauthorizeAgentInput{
		WorkspaceID: h.workspaceID,
		AgentID:     agent.ID,
		Scopes:      readScopes(),
		TeamIDs:     []uuid.UUID{uuid.New()},
	})

	if !errors.Is(err, entity.ErrAPITokenGrantInvalid) {
		t.Fatalf("Reauthorize returned %v, want %v", err, entity.ErrAPITokenGrantInvalid)
	}
}

func TestOnlyTheOwnerOrAnAdministratorMayChangeWhatAnAgentMayDo(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleMember)

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, gomock.Any()).
		Return(entity.Agent{OwnerAccountID: uuid.New()}, nil)

	_, err := h.service.Reauthorize(context.Background(), service.ReauthorizeAgentInput{
		WorkspaceID: h.workspaceID,
		AgentID:     uuid.New(),
		Scopes:      readScopes(),
		AllTeams:    true,
	})

	if !errors.Is(err, entity.ErrAgentNotFound) {
		t.Fatalf("Reauthorize of somebody else's agent returned %v, want %v", err, entity.ErrAgentNotFound)
	}
}

func TestADisabledAgentKeepsTheAuthorityItWasDisabledWith(t *testing.T) {
	h := newHarness(t, entity.MembershipRoleAdmin)

	h.agents.EXPECT().
		GetByID(gomock.Any(), h.workspaceID, gomock.Any()).
		Return(entity.Agent{OwnerAccountID: h.adminID, Status: entity.AgentStatusDisabled}, nil)

	_, err := h.service.Reauthorize(context.Background(), service.ReauthorizeAgentInput{
		WorkspaceID: h.workspaceID,
		AgentID:     uuid.New(),
		Scopes:      readScopes(),
		AllTeams:    true,
	})

	if !errors.Is(err, entity.ErrAgentDisabled) {
		t.Fatalf("Reauthorize of a disabled agent returned %v, want %v", err, entity.ErrAgentDisabled)
	}
}
