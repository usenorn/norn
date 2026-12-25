import { keys } from "#lib/api/keys.js";
import { boardFor, usageFor } from "#lib/labels/labels.js";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ depends, route, locals, params, url }) => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const [{ workspace }, teams] = await Promise.all([
		scope.reach(),
		scope.teams(),
	]);
	depends(keys.teams(workspace.id));
	depends(keys.labels(workspace.id));
	const path = { workspaceId: workspace.id };

	const [labels, groups, tallies] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/labels", { params: { path } }),
		locals.api.GET("/workspaces/{workspaceId}/label-groups", { params: { path } }),
		locals.api.POST("/workspaces/{workspaceId}/issues/query", {
			params: { path },
			body: { groupBy: "label", limit: 1 },
		}),
	]);

	return {
		board: boardFor(labels.data, groups.data),
		usage: usageFor(tallies),
		teams: teams ?? [],
	};
};
