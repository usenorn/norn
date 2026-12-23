import { keys } from "#lib/api/keys.js";
import { taskListing } from "#lib/tasks/listing.server.js";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ depends, route, url, cookies, locals }) => {
	const { workspace, member } = await locals.scope.reach();
	const { now } = locals.scope;

	depends(keys.page(route.id));
	depends(keys.issues(workspace.id));

	return taskListing({
		api: locals.api,
		workspaceId: workspace.id,
		timezone: workspace.timezone,
		now,
		memberId: member.id,
		memberName: member.name,
		url,
		cookies,
	});
};
