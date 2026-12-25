import { keys } from "#lib/api/keys.js";
import { readMemoryRevision } from "#lib/memories/memories.server.js";
import { memoryHistoryPreviewStates } from "./preview";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ depends, locals, params, parent, url }) => {
	const scope = locals.scope({ params, url });

	depends(keys.memory(params.memoryId));

	const { workspace } = await scope.reach();

	if (import.meta.env.DEV && memoryHistoryPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { chosen: undefined };
	}

	const revisionId = url.searchParams.get("revision") ?? (await newest(parent));

	if (!revisionId) return { chosen: undefined };

	return {
		chosen: await readMemoryRevision(
			locals.api,
			{ workspaceId: workspace.id, memoryId: params.memoryId },
			revisionId
		),
	};
};

async function newest(parent: Parameters<PageServerLoad>[0]["parent"]): Promise<string | undefined> {
	const { history } = await parent();

	return history.kind === "ready" ? history.revisions[0]?.id : undefined;
}
