import { redirect } from "@sveltejs/kit";
import { teamProjectsPath, type ProjectListing } from "#lib/projects/projects.js";
import { keys } from "#lib/api/keys.js";
import { projectsPreviewStates } from "./preview";
import { startProject, startProjectForm, type StartProjectForm } from "#lib/projects/start-project.server.js";
import type { Actions, PageServerLoad } from "./$types";

export type ProjectsData = { listing: ProjectListing; form: StartProjectForm };

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<ProjectsData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const form = await startProjectForm();

	const [{ workspace }, teams] = await Promise.all([
		scope.reach(),
		scope.teams(),
	]);
	depends(keys.teams(workspace.id));

	depends(keys.projects(workspace.id));

	const asked = url.searchParams.get("teamId");

	if (asked) {
		const team = (teams ?? []).find((candidate) => candidate.id === asked);
		const kept = new URLSearchParams(url.searchParams);

		kept.delete("teamId");

		const query = kept.toString();
		const landing = team
			? teamProjectsPath(params.workspace, team.key)
			: `/${params.workspace}/projects`;

		redirect(308, query ? `${landing}?${query}` : landing);
	}

	if (import.meta.env.DEV && projectsPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { form, listing: { kind: "loading" } };
	}

	const archived = url.searchParams.get("archived") === "1";

	const projects = await locals.api.GET("/workspaces/{workspaceId}/projects", {
		params: { path: { workspaceId: workspace.id }, query: { archived } },
	});

	if (projects.error || !projects.data) return { form, listing: { kind: "unavailable" } };

	if (projects.data.length === 0) return { form, listing: { kind: archived ? "no_matches" : "empty" } };

	return { form, listing: { kind: "ready", projects: projects.data } };
};

export const actions: Actions = { default: (event) => startProject(event) };
