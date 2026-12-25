import type { ProposalQueue } from "#lib/agents/agents.js";
import { keys } from "#lib/api/keys.js";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<{ queue: ProposalQueue }> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	const { data, error } = await locals.api.GET("/workspaces/{workspaceId}/agent-proposals", {
		params: { path: { workspaceId: workspace.id } },
	});

	if (error) {
		return { queue: { kind: error.status === 403 ? "forbidden" : "unavailable" } };
	}

	if (!data || data.length === 0) return { queue: { kind: "empty" } };

	return { queue: { kind: "ready", proposals: data } };
};
