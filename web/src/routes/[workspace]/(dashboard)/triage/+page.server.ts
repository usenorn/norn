import { listingFor, type TriageListing } from "#lib/triage/triage.js";
import { keys } from "#lib/api/keys.js";
import { candidateOf, type IssueCandidate } from "#lib/issues/issues.js";
import type { Member } from "#lib/issues/members.js";
import type { Team } from "#lib/team/teams.js";
import type { PageServerLoad } from "./$types";

const candidateLimit = 200;

export type TriagePageData = {
	listing: TriageListing;
	teams: Team[];
	members: Member[];
	candidates: IssueCandidate[];
};

export const load: PageServerLoad = async ({ depends, route, locals }): Promise<TriagePageData> => {
	depends(keys.page(route.id));

	const [{ workspace }, teams] = await Promise.all([
		locals.scope.reach(),
		locals.scope.teams(),
	]);
	depends(keys.teams(workspace.id));

	depends(keys.triage(workspace.id));

	const [queue, members, candidates] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/triage", {
			params: { path: { workspaceId: workspace.id } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/members", {
			params: { path: { workspaceId: workspace.id } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/issues", {
			params: { path: { workspaceId: workspace.id }, query: { limit: candidateLimit } },
		}),
	]);

	return {
		listing: listingFor(queue.data, teams ?? []),
		teams: teams ?? [],
		members: members.data?.members ?? [],
		candidates: (candidates.data?.issues ?? []).map(candidateOf),
	};
};
