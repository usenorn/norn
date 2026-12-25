import { fail } from "@sveltejs/kit";
import { message, setError, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { replaceTokenSchema, type ReplaceTokenInput } from "#lib/source-control/source-control-schema.js";
import {
	refusalLine,
	type SourceControlConnection,
	type SourceControlDetailView,
	type SourceControlOutcome,
} from "#lib/source-control/source-control.js";
import { keys } from "#lib/api/keys.js";
import type { Actions, PageServerLoad } from "./$types";

const tokenFormId = "replace-source-control-token";

const tokenForm = () =>
	superValidate<ReplaceTokenInput, SourceControlOutcome<SourceControlConnection>>(
		zod4(replaceTokenSchema),
		{ id: tokenFormId }
	);

export type SourceControlDetailPageData = {
	view: SourceControlDetailView;
	installUrl: string;
	form: Awaited<ReturnType<typeof tokenForm>>;
};

export const load: PageServerLoad = async ({
	depends,
	route,
	params,
	locals,
	url,
}): Promise<SourceControlDetailPageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	const [connection, repositories, application, form] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/source-control/connections/{connectionId}", {
			params: { path: { workspaceId: workspace.id, connectionId: params.connectionId } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/source-control/repositories", {
			params: {
				path: { workspaceId: workspace.id },
				query: { connectionId: params.connectionId },
			},
		}),
		locals.api.GET("/workspaces/{workspaceId}/source-control/application", {
			params: { path: { workspaceId: workspace.id } },
		}),
		tokenForm(),
	]);

	const installUrl = application.data?.installUrl ?? "";

	if (connection.error) {
		if (connection.response.status === 403) return { view: { kind: "forbidden" }, installUrl, form };
		if (connection.response.status === 404) return { view: { kind: "not_found" }, installUrl, form };

		return { view: { kind: "unavailable" }, installUrl, form };
	}

	if (!connection.data) return { view: { kind: "not_found" }, installUrl, form };

	return {
		view: {
			kind: "detail",
			connection: connection.data,
			repositories: repositories.data ?? [],
			repositoriesUnavailable: Boolean(repositories.error),
		},
		installUrl,
		form,
	};
};

export const actions: Actions = {
	replaceToken: async ({ locals, params, request, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<ReplaceTokenInput, SourceControlOutcome<SourceControlConnection>>(
			request,
			zod4(replaceTokenSchema),
			{ id: tokenFormId }
		);
		const { token } = form.data;

		form.data.token = "";

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();
		const { data, error } = await locals.api.PUT(
			"/workspaces/{workspaceId}/source-control/connections/{connectionId}/token",
			{
				params: { path: { workspaceId: workspace.id, connectionId: params.connectionId } },
				body: { token },
			}
		);

		if (data) return message(form, { kind: "done", value: data });

		return setError(form, "token", refusalLine(error));
	},
};
