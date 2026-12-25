import { keys } from "#lib/api/keys.js";
import { readRoadmapPreview, type RoadmapPreviewView } from "#lib/roadmap/admin.js";
import { roadmapPreviewStates } from "./preview";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({
	depends,
	locals,
	route,
	url,
	params,
}): Promise<{ view: RoadmapPreviewView }> => {
	const scope = locals.scope({ params, url });

	const { workspace } = await scope.reach();

	depends(keys.page(route.id), keys.roadmap(workspace.id));

	if (import.meta.env.DEV && roadmapPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { view: { kind: "loading" } };
	}

	const path = { workspaceId: workspace.id };

	const [preview, roadmap] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/roadmap/preview", { params: { path } }),
		locals.api.GET("/workspaces/{workspaceId}/roadmap", { params: { path } }),
	]);

	return { view: readRoadmapPreview(preview, roadmap) };
};
