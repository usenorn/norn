import { keys } from "#lib/api/keys.js";
import { docTree, type DocTree } from "#lib/docs/docs.js";
import { readOutline } from "#lib/docs/docs.server.js";
import type { ProjectSummary } from "#lib/projects/projects.js";
import type { LayoutServerLoad } from "./$types";

export type DocsScope = { tree: DocTree; reachable: ProjectSummary[] };

export const load: LayoutServerLoad = async ({ depends, locals, params, url }): Promise<DocsScope> => {
	const scope = locals.scope({ params, url });

	const { workspace } = await scope.reach();

	depends(keys.docs(workspace.id));
	depends(keys.projects(workspace.id));

	const [outline, projects] = await Promise.all([
		readOutline(locals.api, workspace.id),
		locals.api.GET("/workspaces/{workspaceId}/projects", { params: { path: { workspaceId: workspace.id } } }),
	]);

	const reachable = (projects.data ?? []).filter((project) => !project.archived);

	if (!outline) return { tree: { kind: "unavailable" }, reachable };

	return { tree: docTree(outline.docs, projects.data ?? [], outline.partial), reachable };
};
