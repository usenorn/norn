import { fail, redirect } from "@sveltejs/kit";
import { message, setError, superValidate, type Infer } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { newDocFormId, newDocSchema } from "#lib/docs/doc-schema.js";
import { docEditPath, readDocFailure, type Doc, type DocAudience, type DocFailure } from "#lib/docs/docs.js";
import type { WorkspaceReach } from "#lib/workspace/scope.server.js";
import type { Actions, PageServerLoad } from "./$types";

type NewDocForm = Infer<typeof newDocSchema>;

export const load: PageServerLoad = async ({ locals, url, params }) => {
	const scope = locals.scope({ params, url });

	const parentId = url.searchParams.get("parent") ?? "";
	const parentDoc = parentId ? await docOf(locals.api, await scope.reach(), parentId) : undefined;

	const form = await superValidate<NewDocForm, DocFailure>(zod4(newDocSchema), { id: newDocFormId });

	if (parentDoc) {
		form.data.parentId = parentDoc.id;
		form.data.visibility = parentDoc.audience.visibility;
		form.data.projectId = parentDoc.audience.projectId ?? "";
	}

	return { form, parentDoc };
};

async function docOf(
	api: App.Locals["api"],
	{ workspace }: WorkspaceReach,
	docId: string
): Promise<Doc | undefined> {
	const { data } = await api.GET("/workspaces/{workspaceId}/docs/{docId}", {
		params: { path: { workspaceId: workspace.id, docId } },
	});

	return data;
}

export const actions: Actions = {
	default: async ({ locals, params, request }) => {
		const body = await request.formData();
		const form = await superValidate<NewDocForm, DocFailure>(body, zod4(newDocSchema), { id: newDocFormId });

		if (!form.valid) return fail(400, { form });

		const workspaceId = String(body.get("workspaceId") ?? "");

		if (!workspaceId) return message(form, { kind: "unavailable" }, { status: 400 });

		const audience: DocAudience =
			form.data.visibility === "project"
				? { visibility: "project", projectId: form.data.projectId }
				: { visibility: form.data.visibility };

		const { data, error } = await locals.api.POST("/workspaces/{workspaceId}/docs", {
			params: { path: { workspaceId } },
			body: {
				title: form.data.title,
				audience,
				...(form.data.parentId ? { parentId: form.data.parentId } : {}),
			},
		});

		if (error || !data) {
			const failure = readDocFailure(error);

			if (failure.kind === "invalid") {
				if (failure.fields.includes("title")) return setError(form, "title", "Check the title.");
				if (failure.fields.includes("projectId")) return setError(form, "projectId", "Choose a project you can reach.");
				if (failure.fields.includes("parentId")) {
					return message(form, { kind: "not_found" }, { status: 400 });
				}
			}

			return message(form, failure, { status: 400 });
		}

		redirect(303, docEditPath(params.workspace, data.id));
	},
};
