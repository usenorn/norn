import { keys } from "#lib/api/keys.js";
import type { ReviewQueue } from "#lib/executions/reviews.js";
import { reviewPreviewStates } from "./preview";
import type { PageServerLoad } from "./$types";

export type ReviewsPageData = { queue: ReviewQueue };

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	url,
	params,
}): Promise<ReviewsPageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	if (import.meta.env.DEV && reviewPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { queue: { kind: "loading" } };
	}

	depends(keys.reviews(workspace.id));

	const waiting = await locals.api.GET("/workspaces/{workspaceId}/reviews", {
		params: { path: { workspaceId: workspace.id } },
	});

	if (!waiting.data) return { queue: { kind: "unavailable" } };

	return { queue: { kind: "ready", waiting: waiting.data } };
};
