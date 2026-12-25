import { keys } from "#lib/api/keys.js";
import { taskListing } from "#lib/tasks/listing.server.js";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ depends, route, url, cookies, locals, params }) => {
	const scope = locals.scope({ params, url });

	const { workspace, member } = await scope.reach();
	const { now } = scope;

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
