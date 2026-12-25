import { keys } from "#lib/api/keys.js";
import { docRevisionPageSize, type DocHistory } from "#lib/docs/docs.js";
import { readAgents, readDoc } from "#lib/docs/docs.server.js";
import { docHistoryPreviewStates } from "./preview";
import type { LayoutServerLoad } from "./$types";

export const load: LayoutServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<{ history: DocHistory }> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));
	depends(keys.doc(params.docId));

	const { workspace } = await scope.reach();

	if (import.meta.env.DEV && docHistoryPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { history: { kind: "loading" } };
	}

	const cursor = url.searchParams.get("cursor") ?? undefined;

	const [read, listed] = await Promise.all([
		readDoc(locals.api, workspace.id, params.docId),
		locals.api.GET("/workspaces/{workspaceId}/docs/{docId}/revisions", {
			params: {
				path: { workspaceId: workspace.id, docId: params.docId },
				query: { limit: docRevisionPageSize, cursor },
			},
		}),
	]);

	if (read.kind !== "ready") return { history: read };
	if (listed.error || !listed.data) return { history: { kind: "unavailable" } };

	const { revisions, nextCursor } = listed.data;
	const agents = revisions.some((revision) => revision.source === "agent")
		? await readAgents(locals.api, workspace.id)
		: [];

	return { history: { kind: "ready", doc: read.doc, revisions, nextCursor, agents } };
};
