import { keys } from "#lib/api/keys.js";
import { readRoadmapPreviewEntry, type RoadmapPreviewEntryView } from "#lib/roadmap/admin.js";
import { roadmapPreviewEntryStates } from "./preview";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({
	depends,
	locals,
	params,
	route,
	url,
}): Promise<{ view: RoadmapPreviewEntryView }> => {
	const scope = locals.scope({ params, url });

	const { workspace } = await scope.reach();

	depends(keys.page(route.id), keys.roadmap(workspace.id));

	if (import.meta.env.DEV && roadmapPreviewEntryStates[url.searchParams.get("state") ?? ""]) {
		return { view: { kind: "loading" } };
	}

	const answer = await locals.api.GET("/workspaces/{workspaceId}/roadmap/preview/entries/{entryId}", {
		params: { path: { workspaceId: workspace.id, entryId: params.entryId } },
	});

	return { view: readRoadmapPreviewEntry(answer) };
};
