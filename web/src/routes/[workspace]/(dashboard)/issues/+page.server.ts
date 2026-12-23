import { keys } from "#lib/api/keys.js";
import { issuesListing } from "#lib/issues/listing.server.js";
import type { IssuesListingData } from "#lib/issues/listing.js";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	url,
	cookies,
}): Promise<IssuesListingData> => {
	depends(keys.page(route.id));

	const [{ workspace, member }, teams, views, states] = await Promise.all([
		locals.scope.reach(),
		locals.scope.teams(),
		locals.scope.views(),
		locals.scope.states(),
	]);
	depends(keys.states(workspace.id));
	depends(keys.teams(workspace.id));
	depends(keys.views(workspace.id));
	const { now } = locals.scope;

	depends(keys.issues(workspace.id));

	return issuesListing({
		api: locals.api,
		workspaceId: workspace.id,
		timezone: workspace.timezone,
		now,
		memberId: member.id,
		teams: teams ?? [],
		states,
		scope: { kind: "workspace", views: views ?? [] },
		url,
		cookies,
	});
};
