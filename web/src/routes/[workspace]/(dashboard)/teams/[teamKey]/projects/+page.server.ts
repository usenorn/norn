import { error } from "@sveltejs/kit";
import type { ProjectListing } from "#lib/projects/projects.js";
import { keys } from "#lib/api/keys.js";
import { teamProjectsPreviewStates } from "./preview";
import { startProject, startProjectForm, type StartProjectForm } from "#lib/projects/start-project.server.js";
import type { Actions, PageServerLoad } from "./$types";

export type TeamProjectsData = {
	listing: ProjectListing;
	form: StartProjectForm;
	team: { id: string; name: string };
};

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<TeamProjectsData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const form = await startProjectForm();

	const [{ workspace }, teams] = await Promise.all([
		scope.reach(),
		scope.teams(),
	]);
	depends(keys.teams(workspace.id));

	depends(keys.projects(workspace.id));

	const team = (teams ?? []).find((candidate) => candidate.key === params.teamKey.toUpperCase());
	const previewing =
		import.meta.env.DEV &&
		Boolean(teamProjectsPreviewStates[url.searchParams.get("state") ?? ""]);

	if (!team) {
		if (previewing) {
			return { form, listing: { kind: "loading" }, team: { id: "", name: params.teamKey } };
		}

		error(404, "That team does not exist, or you are not on it.");
	}

	const named = { id: team.id, name: team.name };

	if (previewing) return { form, listing: { kind: "loading" }, team: named };

	const archived = url.searchParams.get("archived") === "1";

	const projects = await locals.api.GET("/workspaces/{workspaceId}/projects", {
		params: { path: { workspaceId: workspace.id }, query: { archived, teamId: team.id } },
	});

	if (projects.error || !projects.data) return { form, listing: { kind: "unavailable" }, team: named };

	if (projects.data.length === 0) return { form, listing: { kind: "no_matches" }, team: named };

	return { form, listing: { kind: "ready", projects: projects.data }, team: named };
};

export const actions: Actions = { default: (event) => startProject(event, event.params.teamKey) };
