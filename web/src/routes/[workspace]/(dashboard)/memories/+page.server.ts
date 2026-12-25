import { keys } from "#lib/api/keys.js";
import { memoryQueryOf, type MemoryList } from "#lib/memories/memories.js";
import { listMemories, readProjects } from "#lib/memories/memories.server.js";
import { memoriesPreviewStates } from "./preview";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ depends, route, locals, url, params }) => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	depends(keys.memories(workspace.id));
	depends(keys.projects(workspace.id));

	const query = memoryQueryOf(url.searchParams);
	const cursor = url.searchParams.get("cursor") ?? undefined;

	if (import.meta.env.DEV && memoriesPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { query, cursor, list: { kind: "loading" } as MemoryList, projects: [] };
	}

	const [list, projects] = await Promise.all([
		listMemories(locals.api, workspace.id, query, cursor),
		readProjects(locals.api, workspace.id),
	]);

	return { query, cursor, list, projects };
};
