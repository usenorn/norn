import { keys } from "#lib/api/keys.js";
import type { MemoryHistory } from "#lib/memories/memories.js";
import { readMemoryHistory, readProjects } from "#lib/memories/memories.server.js";
import type { ProjectSummary } from "#lib/projects/projects.js";
import { memoryHistoryPreviewStates } from "./preview";
import type { LayoutServerLoad } from "./$types";

type HistoryScope = { history: MemoryHistory; projects: ProjectSummary[] };

export const load: LayoutServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<HistoryScope> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));
	depends(keys.memory(params.memoryId));

	const { workspace } = await scope.reach();

	if (import.meta.env.DEV && memoryHistoryPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { history: { kind: "loading" }, projects: [] };
	}

	const [history, projects] = await Promise.all([
		readMemoryHistory(locals.api, workspace.id, params.memoryId, url.searchParams.get("cursor") ?? undefined),
		readProjects(locals.api, workspace.id),
	]);

	return { history, projects };
};
