import { keys } from "#lib/api/keys.js";
import {
	configured,
	type ImportRun,
	type ImportRunView,
	type ImportTargets,
} from "#lib/imports/imports.js";
import { memberName } from "#lib/workspace/members.js";
import type { WorkspaceScopeReader } from "#lib/workspace/scope.server.js";
import type { PageServerLoad } from "./$types";

export type ImportRunPageData = {
	view: ImportRunView;
};

type Api = App.Locals["api"];

async function targetsFor(
	api: Api,
	scope: WorkspaceScopeReader,
	workspaceId: string
): Promise<ImportTargets> {
	const params = { path: { workspaceId } };
	const [teams, members, labels, states, projects] = await Promise.all([
		scope.teams(),
		scope.members(),
		api.GET("/workspaces/{workspaceId}/labels", { params }),
		api.GET("/workspaces/{workspaceId}/states", { params }),
		api.GET("/workspaces/{workspaceId}/projects", { params }),
	]);
	const active = teams?.filter((team) => team.status === "active") ?? null;
	const keyOf = new Map(active?.map((team) => [team.id, team.key]));

	return {
		members: (members ?? [])
			.filter((member) => !member.deactivatedAt)
			.map((member) => ({
				id: member.accountId,
				name: memberName(member),
				detail: member.email,
			})),
		teams: active?.map((team) => ({ id: team.id, name: team.name, detail: team.key })) ?? null,
		projects: projects.data?.map((project) => ({ id: project.id, name: project.name })) ?? null,
		labels:
			labels.data?.map((label) => ({ id: label.id, name: label.name, color: label.color })) ?? null,
		states:
			(active &&
				states.data
					?.filter((state) => keyOf.has(state.teamId))
					.map((state) => ({ id: state.id, name: state.name, detail: keyOf.get(state.teamId) }))) ??
			null,
	};
}

async function draftView(api: Api, workspaceId: string, run: ImportRun): Promise<ImportRunView> {
	if (configured(run)) return { kind: "asking", run };

	const sources = await api.GET("/workspaces/{workspaceId}/imports/sources", {
		params: { path: { workspaceId } },
	});

	return {
		kind: "connect",
		run,
		maxFileBytes: sources.data?.find((source) => source.kind === run.sourceKind)?.maxFileBytes,
	};
}

async function reportView(
	api: Api,
	workspaceId: string,
	run: ImportRun,
	kind: "imported" | "reverted" | "failed"
): Promise<ImportRunView> {
	const report = await api.GET("/workspaces/{workspaceId}/imports/{importRunId}/report", {
		params: { path: { workspaceId, importRunId: run.id } },
	});

	if (!report.data) return { kind: "unavailable" };

	return { kind, run, report: report.data };
}

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<ImportRunPageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();
	const path = { workspaceId: workspace.id, importRunId: params.importRunId };

	const found = await locals.api.GET("/workspaces/{workspaceId}/imports/{importRunId}", {
		params: { path },
	});

	if (found.error || !found.data) {
		if (found.response.status === 403) return { view: { kind: "forbidden" } };
		if (found.response.status === 404) return { view: { kind: "not_found" } };

		return { view: { kind: "unavailable" } };
	}

	const run = found.data;

	switch (run.status) {
		case "draft":
			return { view: await draftView(locals.api, workspace.id, run) };

		case "staging":
			return { view: { kind: "staging", run } };

		case "staged": {
			const [plan, targets] = await Promise.all([
				locals.api.GET("/workspaces/{workspaceId}/imports/{importRunId}/mappings", {
					params: { path },
				}),
				targetsFor(locals.api, scope, workspace.id),
			]);

			if (!plan.data) return { view: { kind: "unavailable" } };

			return { view: { kind: "staged", run, plan: plan.data, targets } };
		}

		case "mapped": {
			const preview = await locals.api.GET(
				"/workspaces/{workspaceId}/imports/{importRunId}/preview",
				{ params: { path } }
			);

			if (!preview.data) return { view: { kind: "unavailable" } };

			if (preview.data.triageTeams.length > 0 && !run.acknowledgeTriage) {
				return {
					view: {
						kind: "triage_ack",
						run,
						preview: preview.data,
						teams: preview.data.triageTeams,
					},
				};
			}

			return { view: { kind: "preview", run, preview: preview.data } };
		}

		case "executing":
			return { view: { kind: "executing", run } };

		case "reverting":
			return { view: { kind: "reverting", run } };

		case "imported":
			return { view: await reportView(locals.api, workspace.id, run, "imported") };

		case "reverted":
			return { view: await reportView(locals.api, workspace.id, run, "reverted") };

		case "failed":
			return { view: await reportView(locals.api, workspace.id, run, "failed") };
	}
};
