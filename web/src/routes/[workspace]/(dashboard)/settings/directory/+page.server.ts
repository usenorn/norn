import type { DirectoryView } from "#lib/directory/directory.js";
import { keys } from "#lib/api/keys.js";
import type { PageServerLoad } from "./$types";

export type DirectoryPageData = {
	view: DirectoryView;
};

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<DirectoryPageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	const path = { workspaceId: workspace.id };
	const [availability, settings, runs] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/directory/availability", { params: { path } }),
		locals.api.GET("/workspaces/{workspaceId}/directory", { params: { path } }),
		locals.api.GET("/workspaces/{workspaceId}/directory/runs", {
			params: { path, query: { limit: 25 } },
		}),
	]);

	if (availability.error) {
		return { view: { kind: availability.response.status === 403 ? "forbidden" : "unavailable" } };
	}

	if (!availability.data?.available) return { view: { kind: "unlicensed" } };

	if (settings.error) {
		return { view: { kind: settings.response.status === 403 ? "forbidden" : "unavailable" } };
	}

	if (!settings.data?.connected || !settings.data.connection) {
		return { view: { kind: "disconnected" } };
	}

	return {
		view: {
			kind: "connected",
			connection: settings.data.connection,
			scimBaseUrl: settings.data.scimBaseUrl,
			runs: runs.data?.runs ?? null,
		},
	};
};
