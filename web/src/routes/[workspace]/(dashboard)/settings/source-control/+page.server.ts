import { fail } from "@sveltejs/kit";
import { message, setError, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import type { z } from "zod";
import { connectSourceControlSchema } from "#lib/source-control/source-control-schema.js";
import {
	appNoticeFrom,
	refusalLine,
	sourceControlFailure,
	type SourceControlConnection,
	type SourceControlOutcome,
	type SourceControlAppNotice,
	type SourceControlAppState,
	type SourceControlView,
} from "#lib/source-control/source-control.js";
import { keys } from "#lib/api/keys.js";
import type { Actions, PageServerLoad } from "./$types";

type ConnectForm = z.infer<typeof connectSourceControlSchema>;

const connectFormId = "connect-source-control";

const connectForm = () =>
	superValidate<ConnectForm, SourceControlOutcome<SourceControlConnection>>(
		zod4(connectSourceControlSchema),
		{ id: connectFormId }
	);

export type SourceControlPageData = {
	view: SourceControlView;
	application: SourceControlAppState;
	notice?: SourceControlAppNotice;
	form: Awaited<ReturnType<typeof connectForm>>;
};

function unusable(
	found: { data?: unknown[]; response: Response } | undefined
): SourceControlAppNotice | undefined {
	if (!found) return undefined;
	if (found.data) return found.data.length === 0 ? { kind: "none_installed" } : undefined;

	return { kind: found.response.status === 404 ? "expired" : "unavailable" };
}

export const load: PageServerLoad = async ({
	depends,
	route,
	url,
	locals,
	params,
}): Promise<SourceControlPageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	const handle = url.searchParams.get("installations") ?? "";

	const [listing, repositories, application, installations, form] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/source-control/connections", {
			params: { path: { workspaceId: workspace.id } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/source-control/repositories", {
			params: { path: { workspaceId: workspace.id } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/source-control/application", {
			params: { path: { workspaceId: workspace.id } },
		}),
		handle
			? locals.api.GET("/workspaces/{workspaceId}/source-control/application/installations", {
					params: { path: { workspaceId: workspace.id }, query: { handle } },
				})
			: undefined,
		connectForm(),
	]);

	const held = application.data;

	let app: SourceControlAppState = { kind: "unsupported" };

	if (held?.registered) {
		app = {
			kind: "registered",
			slug: held.slug ?? "",
			installUrl: held.installUrl ?? "",
			installed: held.installed ?? true,
			installedOn: held.installedOn ?? [],
		};
	} else if (held) {
		app = { kind: "unregistered", canRegister: held.canRegister };
	}

	if (installations?.data && installations.data.length > 0) {
		app = { kind: "choosing", handle, installations: installations.data };
	}

	const notice: SourceControlAppNotice | undefined = url.searchParams.has("registered")
		? { kind: "registered" }
		: (appNoticeFrom(url.searchParams.get("failed")) ?? unusable(installations));

	const common = { application: app, notice, form };

	if (listing.error) {
		if (listing.response.status === 403) return { view: { kind: "forbidden" }, ...common };
		if (listing.response.status === 503) {
			return { view: { kind: "sealing_unavailable" }, ...common };
		}

		return { view: { kind: "unavailable" }, ...common };
	}

	if (!listing.data || listing.data.length === 0) {
		return { view: { kind: "empty" }, ...common };
	}

	return {
		view: {
			kind: "list",
			connections: listing.data,
			repositories: repositories.data ?? [],
			repositoriesUnavailable: Boolean(repositories.error),
		},
		...common,
	};
};

export const actions: Actions = {
	connect: async ({ locals, request, params, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<ConnectForm, SourceControlOutcome<SourceControlConnection>>(
			request,
			zod4(connectSourceControlSchema),
			{ id: connectFormId }
		);
		const { token, provider, baseUrl, label } = form.data;

		form.data.token = "";

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();
		const { data, error, response } = await locals.api.POST(
			"/workspaces/{workspaceId}/source-control/connections",
			{
				params: { path: { workspaceId: workspace.id } },
				body: { provider, baseUrl: baseUrl || undefined, label: label || undefined, token },
			}
		);

		if (data) return message(form, { kind: "done", value: data });

		const line = refusalLine(error);

		switch (sourceControlFailure(error).kind) {
			case "credentials_rejected":
				return setError(form, "token", line);
			case "already_connected":
				return setError(form, "baseUrl", line);
			default:
				return message(
					form,
					{ kind: "failed", line },
					{ status: response.status >= 500 ? 500 : 400 }
				);
		}
	},
};
