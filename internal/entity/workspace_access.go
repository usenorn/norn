package entity

type WorkspaceAccess struct {
	Workspace   Workspace
	Member      bool
	Role        MembershipRole
	Deactivated bool
	Enforcement AuthEnforcement
}
