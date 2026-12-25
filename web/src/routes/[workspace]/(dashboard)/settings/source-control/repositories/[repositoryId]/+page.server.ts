import { fail } from "@sveltejs/kit";
import { message, setError, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { addRouteSchema, type AddRouteInput } from "#lib/source-control/source-control-schema.js";
import {
	refusalLine,
	sourceControlFailure,
	type SourceControlOutcome,
	type SourceControlRepositoryView,
	type SourceControlRoute,
} from "#lib/source-control/source-control.js";
import { keys } from "#lib/api/keys.js";
import type { Actions, PageServerLoad } from "./$types";

const routeFormId = "add-source-control-route";

const routeForm = () =>
	superValidate<AddRouteInput, SourceControlOutcome<SourceControlRoute>>(zod4(addRouteSchema), {
		id: routeFormId,
	});

export type SourceControlRepositoryPageData = {
	view: SourceControlRepositoryView;
	teams: { id: string; key: string; name: string }[];
	form: Awaited<ReturnType<typeof routeForm>>;
};

export const load: PageServerLoad = async ({
	depends,
	route,
	params,
	locals,
	url,
}): Promise<SourceControlRepositoryPageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();
	const path = { workspaceId: workspace.id, repositoryId: params.repositoryId };

	const [repositories, connections, routes, deliveries, teams, form] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/source-control/repositories", {
			params: { path: { workspaceId: workspace.id } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/source-control/connections", {
			params: { path: { workspaceId: workspace.id } },
		}),
		locals.api.GET(
			"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}/routes",
			{ params: { path } },
		),
		locals.api.GET(
			"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}/deliveries",
			{ params: { path } },
		),
		scope.teams(),
		routeForm(),
	]);

	const reachable = (teams ?? []).map((team) => ({
		id: team.id,
		key: team.key,
		name: team.name,
	}));

	if (repositories.error) {
		if (repositories.response.status === 403) {
			return { view: { kind: "forbidden" }, teams: reachable, form };
		}

		return { view: { kind: "unavailable" }, teams: reachable, form };
	}

	const repository = (repositories.data ?? []).find(
		(one) => one.id === params.repositoryId,
	);

	if (!repository) return { view: { kind: "not_found" }, teams: reachable, form };

	const connection = connections.data?.find((one) => one.id === repository.connectionId);

	if (!connection) return { view: { kind: "unavailable" }, teams: reachable, form };

	return {
		view: {
			kind: "detail",
			connection,
			repository,
			routes: routes.data ?? [],
			deliveries: deliveries.data ?? [],
			routesUnavailable: Boolean(routes.error),
			deliveriesUnavailable: Boolean(deliveries.error),
		},
		teams: reachable,
		form,
	};
};

export const actions: Actions = {
	addRoute: async ({ locals, params, request, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<AddRouteInput, SourceControlOutcome<SourceControlRoute>>(
			request,
			zod4(addRouteSchema),
			{ id: routeFormId }
		);

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();
		const { data, error, response } = await locals.api.POST(
			"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}/routes",
			{
				params: { path: { workspaceId: workspace.id, repositoryId: params.repositoryId } },
				body: { teamId: form.data.teamId, pathPrefix: form.data.pathPrefix || undefined },
			}
		);

		if (data) return message(form, { kind: "done", value: data });

		const line = refusalLine(error);

		if (sourceControlFailure(error).kind === "already_routed") {
			return setError(form, "pathPrefix", line);
		}

		return message(form, { kind: "failed", line }, { status: response.status >= 500 ? 500 : 400 });
	},
};
