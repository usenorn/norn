import { listingFor, type TriageListing } from "#lib/triage/triage.js";
import { keys } from "#lib/api/keys.js";
import type { Member } from "#lib/issues/members.js";
import type { Team } from "#lib/team/teams.js";
import type { PageServerLoad } from "./$types";

export type TriagePageData = {
	listing: TriageListing;
	teams: Team[];
	members: Member[];
};

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<TriagePageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const [{ workspace }, teams] = await Promise.all([
		scope.reach(),
		scope.teams(),
	]);
	depends(keys.teams(workspace.id));

	depends(keys.triage(workspace.id));

	const [queue, members] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/triage", {
			params: { path: { workspaceId: workspace.id } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/members", {
			params: { path: { workspaceId: workspace.id } },
		}),
	]);

	return {
		listing: listingFor(queue.data, teams ?? []),
		teams: teams ?? [],
		members: members.data?.members ?? [],
	};
};
