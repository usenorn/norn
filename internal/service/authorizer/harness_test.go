package authorizer

import (
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/entity"
	accountrepo "github.com/usenorn/norn/internal/repository/account"
	teamrepo "github.com/usenorn/norn/internal/repository/team"
	workspacerepo "github.com/usenorn/norn/internal/repository/workspace"
)

func newDecider(
	t *testing.T,
	enforcer policyEnforcer,
	role entity.MembershipRole,
	enforcement entity.AuthEnforcement,
) *casbinAuthorizer {
	t.Helper()

	authorizer, workspaces := decider(t, enforcer)

	workspaces.EXPECT().
		GetAccess(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ any, workspaceID, _ uuid.UUID) (entity.WorkspaceAccess, error) {
			access := memberAccess(workspaceID, role)
			access.Enforcement = enforcement

			return access, nil
		}).
		AnyTimes()

	return authorizer
}

func newDeciderAnsweredWith(
	t *testing.T,
	enforcer policyEnforcer,
	access entity.WorkspaceAccess,
	err error,
) *casbinAuthorizer {
	t.Helper()

	authorizer, workspaces := decider(t, enforcer)

	workspaces.EXPECT().
		GetAccess(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(access, err).
		AnyTimes()

	return authorizer
}

func memberAccess(workspaceID uuid.UUID, role entity.MembershipRole) entity.WorkspaceAccess {
	return entity.WorkspaceAccess{
		Workspace:   entity.Workspace{ID: workspaceID, Status: entity.WorkspaceStatusActive},
		Member:      true,
		Role:        role,
		Enforcement: entity.AuthEnforcementAny,
	}
}

func decider(
	t *testing.T,
	enforcer policyEnforcer,
) (*casbinAuthorizer, *workspacerepo.MockWorkspace) {
	t.Helper()

	ctrl := gomock.NewController(t)

	workspaces := workspacerepo.NewMockWorkspace(ctrl)
	teams := teamrepo.NewMockTeam(ctrl)
	accounts := accountrepo.NewMockAccount(ctrl)

	teams.EXPECT().
		ListVisibleTo(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, nil).
		AnyTimes()

	accounts.EXPECT().
		GetByID(gomock.Any(), gomock.Any()).
		Return(entity.Account{}, entity.ErrAccountNotFound).
		AnyTimes()

	return &casbinAuthorizer{
		enforcer:   enforcer,
		workspaces: workspaces,
		teams:      teams,
		accounts:   accounts,
		audit:      silentAudit(ctrl),
	}, workspaces
}
