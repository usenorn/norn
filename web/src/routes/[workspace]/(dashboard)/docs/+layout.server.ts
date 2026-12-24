import { keys } from "#lib/api/keys.js";
import { docTree, type DocTree } from "#lib/docs/docs.js";
import { listDocs } from "#lib/docs/docs.server.js";
import type { ProjectSummary } from "#lib/projects/projects.js";
import type { LayoutServerLoad } from "./$types";

export type DocsScope = { tree: DocTree; reachable: ProjectSummary[] };

export const load: LayoutServerLoad = async ({ depends, locals }): Promise<DocsScope> => {
	const { workspace } = await locals.scope.reach();

	depends(keys.docs(workspace.id));
	depends(keys.projects(workspace.id));

	const [listing, projects] = await Promise.all([
		listDocs(locals.api, workspace.id),
		locals.api.GET("/workspaces/{workspaceId}/projects", { params: { path: { workspaceId: workspace.id } } }),
	]);

	const reachable = (projects.data ?? []).filter((project) => !project.archived);

	if (!listing) return { tree: { kind: "unavailable" }, reachable };

	return { tree: docTree(listing.docs, projects.data ?? [], listing.partial), reachable };
};
