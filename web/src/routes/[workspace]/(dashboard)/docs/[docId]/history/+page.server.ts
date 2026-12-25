import { fail, redirect } from "@sveltejs/kit";
import { message, superValidate, type Infer } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { keys } from "#lib/api/keys.js";
import { restoreDocSchema, restoreFormId } from "#lib/docs/doc-schema.js";
import { docPath, readDocFailure, type DocChosen, type DocFailure } from "#lib/docs/docs.js";
import { docHistoryPreviewStates } from "./preview";
import type { Actions, PageServerLoad } from "./$types";

type RestoreForm = Infer<typeof restoreDocSchema>;

export const load: PageServerLoad = async ({ depends, locals, params, parent, url }) => {
	const scope = locals.scope({ params, url });

	depends(keys.doc(params.docId));

	const { workspace } = await scope.reach();
	const restoreForm = await superValidate<RestoreForm, DocFailure>(zod4(restoreDocSchema), { id: restoreFormId });

	if (import.meta.env.DEV && docHistoryPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { restoreForm, chosen: undefined };
	}

	const path = { workspaceId: workspace.id, docId: params.docId };
	const wanted = url.searchParams.get("revision");
	const before = url.searchParams.get("before");

	if (wanted && before) return { restoreForm, chosen: await readChosen(locals.api, path, wanted, before) };

	const { history } = await parent();

	if (history.kind !== "ready") return { restoreForm, chosen: undefined };

	const { revisions, nextCursor } = history;
	const index = Math.max(
		0,
		revisions.findIndex((revision) => revision.id === wanted)
	);
	const summary = revisions[index];

	if (!summary) return { restoreForm, chosen: undefined };

	const previous =
		revisions[index + 1]?.id ?? (nextCursor ? await olderThan(locals.api, path, nextCursor) : undefined);

	return { restoreForm, chosen: await readChosen(locals.api, path, summary.id, previous) };
};

async function readChosen(
	api: App.Locals["api"],
	path: { workspaceId: string; docId: string },
	revisionId: string,
	beforeId?: string
): Promise<DocChosen> {
	const [revision, prior] = await Promise.all([
		api.GET("/workspaces/{workspaceId}/docs/{docId}/revisions/{revisionId}", {
			params: { path: { ...path, revisionId } },
		}),
		beforeId
			? api.GET("/workspaces/{workspaceId}/docs/{docId}/revisions/{revisionId}", {
					params: { path: { ...path, revisionId: beforeId } },
				})
			: undefined,
	]);

	if (!revision.data || (prior && !prior.data)) return { kind: "unavailable" };

	return { revision: revision.data, before: prior?.data };
}

async function olderThan(
	api: App.Locals["api"],
	path: { workspaceId: string; docId: string },
	cursor: string
): Promise<string | undefined> {
	const { data } = await api.GET("/workspaces/{workspaceId}/docs/{docId}/revisions", {
		params: { path, query: { limit: 1, cursor } },
	});

	return data?.revisions[0]?.id;
}

export const actions: Actions = {
	default: async ({ locals, params, request }) => {
		const body = await request.formData();
		const form = await superValidate<RestoreForm, DocFailure>(body, zod4(restoreDocSchema), {
			id: restoreFormId,
		});

		if (!form.valid) return fail(400, { restoreForm: form });

		const workspaceId = String(body.get("workspaceId") ?? "");

		if (!workspaceId) return message(form, { kind: "unavailable" }, { status: 400 });

		const { data, error } = await locals.api.POST(
			"/workspaces/{workspaceId}/docs/{docId}/revisions/{revisionId}/restore",
			{
				params: { path: { workspaceId, docId: params.docId, revisionId: form.data.revisionId } },
				body: { expectedVersion: form.data.expectedVersion },
			}
		);

		if (error || !data) return message(form, readDocFailure(error), { status: 400 });

		redirect(303, docPath(params.workspace, data.id));
	},
};
