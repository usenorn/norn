import { redirect, fail } from "@sveltejs/kit";
import { message, superValidate, type Infer } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import type { Client } from "openapi-fetch";
import type { paths } from "#lib/api/dashboard.gen.js";
import { keys } from "#lib/api/keys.js";
import { startImportSchema } from "#lib/imports/import-schema.js";
import {
	importFailure,
	importPath,
	runPageSize,
	type ImportsView,
	type StartImportOutcome,
} from "#lib/imports/imports.js";
import type { Actions, PageServerLoad } from "./$types";

type StartForm = Infer<typeof startImportSchema>;

const startFormId = "start-import-form";

export const load: PageServerLoad = async ({ depends, route, locals, params, url }) => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();
	const view = await readImports(locals.api, workspace.id);
	const form = await superValidate<StartForm, StartImportOutcome>(
		{ sourceKind: view.kind === "sources" ? (view.sources[0]?.kind ?? "") : "", sourceLabel: "" },
		zod4(startImportSchema),
		{ id: startFormId, errors: false }
	);

	return { view, form };
};

async function readImports(api: Client<paths>, workspaceId: string): Promise<ImportsView> {
	const path = { workspaceId };
	const [sources, runs] = await Promise.all([
		api.GET("/workspaces/{workspaceId}/imports/sources", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/imports", {
			params: { path, query: { limit: runPageSize } },
		}),
	]);

	if (sources.response.status === 403) return { kind: "forbidden" };
	if (!sources.data) return { kind: "unavailable" };

	return {
		kind: "sources",
		sources: sources.data,
		runs: runs.data?.runs ?? null,
		nextCursor: runs.data?.nextCursor,
	};
}

export const actions: Actions = {
	start: async ({ locals, request, params, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<StartForm, StartImportOutcome>(
			request,
			zod4(startImportSchema),
			{ id: startFormId }
		);

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();
		const { data, error, response } = await locals.api.POST("/workspaces/{workspaceId}/imports", {
			params: { path: { workspaceId: workspace.id } },
			body: {
				sourceKind: form.data.sourceKind,
				sourceLabel: form.data.sourceLabel || undefined,
			},
		});

		if (data) redirect(303, importPath(workspace.slug, data.id));

		return message(
			form,
			{ kind: "failed", failure: error ? importFailure(error) : { kind: "unavailable" } },
			{ status: response.status >= 500 ? 500 : 400 }
		);
	},
};
