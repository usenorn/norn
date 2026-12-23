import { keys } from "#lib/api/keys.js";
import type { SignedInAccount } from "#lib/account/accounts.js";
import { lastWorkspaceCookie } from "#lib/account/last-workspace.js";
import { panelCookie, readPanel, type PanelSizes } from "#lib/layout/panels.js";
import type { WorkspaceMember, WorkspaceSummary } from "#lib/workspace/scope.server.js";
import type { TeamCycle } from "#lib/cycles/cycles.js";
import type { Label } from "#lib/labels/labels.js";
import type { Membership } from "#lib/workspace/members.js";
import type { Project } from "#lib/projects/projects.js";
import type { SavedView } from "#lib/views/views.js";
import { waitingTotal } from "#lib/triage/triage.js";
import { expansionCookie, readExpanded } from "#lib/workspace/sidebar.js";
import type { Team } from "#lib/team/teams.js";
import type { WorkflowState } from "#lib/team/states.js";
import type { LayoutServerLoad } from "./$types";

export type { WorkspaceSummary };

export type WorkspaceScope = {
	now: string;
	workspace: WorkspaceSummary;
	workspaces: WorkspaceSummary[];
	accounts: SignedInAccount[];
	member: WorkspaceMember;
	teams: Team[] | null;
	cycles: TeamCycle[];
	projects: Project[];
	views: SavedView[] | null;
	members: Membership[];
	labels: Label[];
	states: WorkflowState[];
	waiting: number;
	unread: number;
	narrowed: boolean;
	expanded: string[];
	panels: PanelSizes;
};

export const load: LayoutServerLoad = async ({ cookies, depends, locals }): Promise<WorkspaceScope> => {
	const { scope } = locals;
	const { workspace, workspaces, accounts, member } = await scope.reach();

	cookies.set(lastWorkspaceCookie(member.id), workspace.slug, {
		path: "/",
		httpOnly: true,
		sameSite: "lax",
		maxAge: 60 * 60 * 24 * 365,
	});

	depends(keys.workspaceScope(workspace.id));
	depends(keys.projects(workspace.id));
	depends(keys.cycles(workspace.id));
	depends(keys.views(workspace.id));
	depends(keys.triage(workspace.id));
	depends(keys.inbox(workspace.id));
	depends(keys.members(workspace.id));
	depends(keys.labels(workspace.id));
	depends(keys.states(workspace.id));

	const path = { workspaceId: workspace.id };

	const [teams, narrowed, cycles, projects, views, members, labels, states, triage, inbox] =
		await Promise.all([
			scope.teams(),
			scope.narrowed(),
			scope.cycles(),
			scope.projects(),
			scope.views(),
			scope.members(),
			scope.labels(),
			scope.states(),
			locals.api.GET("/workspaces/{workspaceId}/triage", { params: { path, query: { limit: 1 } } }),
			locals.api.GET("/workspaces/{workspaceId}/notifications", {
				params: { path, query: { limit: 1 } },
			}),
		]);

	return {
		narrowed,
		now: scope.now,
		workspace,
		workspaces,
		accounts,
		member,
		teams,
		cycles,
		projects,
		views,
		members,
		labels,
		states,
		waiting: waitingTotal(triage.data),
		unread: inbox.data?.unread ?? 0,
		expanded: readExpanded(
			cookies.get(expansionCookie(member.id, workspace.id)),
			(teams ?? []).filter((team) => team.status === "active").map((team) => team.key)
		),
		panels: {
			sidebar: readPanel("sidebar", cookies.get(panelCookie("sidebar"))),
			properties: readPanel("properties", cookies.get(panelCookie("properties"))),
		},
	};
};
