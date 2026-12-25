import { fail, redirect, type RequestEvent } from "@sveltejs/kit";
import { message, setError, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { attempt, unknownLine } from "#lib/api/attempt.js";
import { slugFromName } from "#lib/workspace/create-workspace-schema.js";
import { projectFailureMessage, projectPath, readProjectFailure } from "./projects.js";
import { startProjectSchema } from "./start-project-schema.js";

export type StartProjectForm = Awaited<ReturnType<typeof startProjectForm>>;

export function startProjectForm() {
	return superValidate<{ name: string; slug: string }, string>(zod4(startProjectSchema));
}

export async function startProject(
	{ locals, params, request, url }: Pick<RequestEvent, "locals" | "params" | "request" | "url">,
	teamKey?: string
) {
	const form = await superValidate<{ name: string; slug: string }, string>(
		request,
		zod4(startProjectSchema)
	);

	if (!form.valid) return fail(400, { form });

	const slug = form.data.slug || slugFromName(form.data.name);

	if (slug === "") return setError(form, "slug", "Give the project an address.");

	const scope = locals.scope({ params, url });

	const [{ workspace }, teams] = await Promise.all([
		scope.reach(),
		teamKey ? scope.teams() : null,
	]);
	const team = teams?.find((candidate) => candidate.key === teamKey?.toUpperCase());

	if (teamKey && !team) {
		return message(form, "That team does not exist, or you are not on it.", { status: 404 });
	}

	const outcome = await attempt({
		run: () =>
			locals.api.POST("/workspaces/{workspaceId}/projects", {
				params: { path: { workspaceId: workspace.id } },
				body: { name: form.data.name, slug, ...(team ? { teamIds: [team.id] } : {}) },
			}),
	});

	if (outcome.kind === "done") redirect(303, projectPath(workspace.slug, outcome.value));
	if (outcome.kind === "unknown") return message(form, unknownLine, { status: 500 });

	const failure = readProjectFailure(outcome.problem);

	if (failure.kind === "slug_taken") return setError(form, "slug", projectFailureMessage(failure));

	if (failure.kind === "invalid") {
		if (failure.fields.includes("name")) setError(form, "name", "Choose a different name.");
		if (failure.fields.includes("slug")) {
			setError(form, "slug", "Use at least two lower-case letters or numbers.");
		}

		return fail(400, { form });
	}

	return message(form, projectFailureMessage(failure), {
		status: failure.kind === "forbidden" ? 403 : 500,
	});
}
