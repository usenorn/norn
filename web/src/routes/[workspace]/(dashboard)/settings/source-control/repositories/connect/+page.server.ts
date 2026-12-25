import { fail, redirect } from "@sveltejs/kit";
import { message, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";

import { keys } from "#lib/api/keys.js";
import { inParallel } from "#lib/api/in-parallel.js";
import { connectRepositoriesFormId, connectRepositoriesSchema, type ConnectRepositoriesInput } from "#lib/source-control/source-control-schema.js";
import {
	refusalLine,
	sourceControlPath,
	type ConnectRepositoriesOutcome,
	type RefusedRepository,
	type RepositoryOffer,
	type SourceControlConnection,
} from "#lib/source-control/source-control.js";
import type { Actions, PageServerLoad } from "./$types";

const connectingAtOnce = 5;

export type ConnectRepositoriesView =
	| { kind: "no_connection" }
	| {
			kind: "choose";
			connections: SourceControlConnection[];
			chosenId: string;
			connected: { connectionId: string; fullName: string }[];
			offer?: RepositoryOffer;
	  }
	| { kind: "forbidden" }
	| { kind: "unavailable" };

export type ConnectRepositoriesPageData = {
	view: ConnectRepositoriesView;
	teams: { id: string; key: string; name: string }[];
};

export const load: PageServerLoad = async ({ depends, route, url, locals, params }) => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	depends(keys.sourceControlConnect(workspace.id));

	const [listing, repositories, teams] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/source-control/connections", {
			params: { path: { workspaceId: workspace.id } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/source-control/repositories", {
			params: { path: { workspaceId: workspace.id } },
		}),
		scope.teams(),
	]);

	const reachable = (teams ?? []).map((team) => ({
		id: team.id,
		key: team.key,
		name: team.name,
	}));

	if (listing.error) {
		const kind = listing.response.status === 403 ? "forbidden" : "unavailable";

		return { view: { kind } as ConnectRepositoriesView, teams: reachable };
	}

	const connections = listing.data ?? [];

	if (connections.length === 0) {
		return { view: { kind: "no_connection" } as ConnectRepositoriesView, teams: reachable };
	}

	const wanted = url.searchParams.get("connection");
	const chosen = connections.find((one) => one.id === wanted) ?? connections[0];

	return {
		view: {
			kind: "choose",
			connections,
			chosenId: chosen.id,
			connected: (repositories.data ?? []).map(({ connectionId, fullName }) => ({
				connectionId,
				fullName,
			})),
		} as ConnectRepositoriesView,
		teams: reachable,
	};
};

export const actions: Actions = {
	default: async ({ request, locals, params, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<ConnectRepositoriesInput, ConnectRepositoriesOutcome>(
			request,
			zod4(connectRepositoriesSchema),
			{ id: connectRepositoriesFormId }
		);

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();
		const { connectionId, fullNames, mirrorLabel, teamId, pathPrefix } = form.data;

		const connect = async (fullName: string): Promise<RefusedRepository | null> => {
			const { data: added, error } = await locals.api.POST(
				"/workspaces/{workspaceId}/source-control/repositories",
				{
					params: { path: { workspaceId: workspace.id } },
					body: { connectionId, fullName, mirrorLabel: mirrorLabel || undefined },
				}
			);

			if (!added) return { fullName, line: refusalLine(error), connected: false };
			if (!teamId) return null;

			const { error: unrouted } = await locals.api.POST(
				"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}/routes",
				{
					params: { path: { workspaceId: workspace.id, repositoryId: added.repository.id } },
					body: { teamId, pathPrefix: pathPrefix || "" },
				}
			);

			return unrouted ? { fullName, line: refusalLine(unrouted), connected: true } : null;
		};

		const answers = await inParallel(fullNames, connectingAtOnce, connect);
		const refused = answers.filter((answer) => answer !== null);

		if (refused.length > 0) {
			form.data.fullNames = refused.filter((one) => !one.connected).map((one) => one.fullName);

			return message(
				form,
				{ kind: "partial", connected: fullNames.length - form.data.fullNames.length, refused },
				{ status: 400 }
			);
		}

		redirect(303, sourceControlPath(params.workspace));
	},
};
