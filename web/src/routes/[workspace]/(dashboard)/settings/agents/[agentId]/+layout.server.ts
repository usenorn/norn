import { keys } from "#lib/api/keys.js";
import { reachInstance } from "#lib/auth/instance.js";
import type { AgentRecord } from "#lib/agents/agent-record.js";
import type { APIScope } from "#lib/agents/agents.js";
import type { LayoutServerLoad } from "./$types";

export type AgentRecordData = {
	record: AgentRecord;
	grantable: APIScope[] | null;
	selfHosted: boolean;
};

export const load: LayoutServerLoad = async ({
	depends,
	locals,
	params,
	untrack,
	url,
}): Promise<AgentRecordData> => {
	const scope = locals.scope({ params, url });

	const { workspace } = await scope.reach();

	depends(keys.agent(workspace.id, params.agentId));

	const [agent, grants, instance] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/agents/{agentId}", {
			params: { path: { workspaceId: workspace.id, agentId: params.agentId } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/agents/grantable-scopes", {
			params: { path: { workspaceId: workspace.id } },
		}),
		untrack(() => reachInstance(locals.api, url)),
	]);

	return {
		record: agent.data
			? { kind: "ready", value: agent.data }
			: { kind: missing(agent.response.status) },
		grantable: grants.data?.scopes ?? null,
		selfHosted: instance.selfHosted,
	};
};

function missing(status: number) {
	switch (status) {
		case 403:
			return "forbidden";
		case 404:
			return "missing";
		case 409:
			return "authority_missing";
		default:
			return "unavailable";
	}
}
