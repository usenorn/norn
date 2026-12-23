import type { ActivityFeed } from "#lib/activity/activity.js";
import { keys } from "#lib/api/keys.js";
import { reachInstance } from "#lib/auth/instance.js";
import {
	listedCapabilities,
	listedLibrary,
	type AgentCapabilities,
	type AgentLibraryListing,
} from "#lib/agents/agent-capabilities.js";
import { connectMcpServer, mcpConnectForm, type McpConnectForm } from "#lib/agents/mcp-connect.server.js";
import { connectTelegram, telegramConnectForm, type TelegramConnectForm } from "#lib/agents/telegram-connect.server.js";
import type { TelegramPanel } from "#lib/agents/telegram.js";
import type { AgentRecord } from "#lib/agents/agent-record.js";
import type { APIScope } from "#lib/agents/agents.js";
import type { Project } from "#lib/projects/projects.js";
import type { Actions, PageServerLoad } from "./$types";

export type AgentRecordData = {
	record: AgentRecord;
	activity: ActivityFeed;
	capabilities: AgentCapabilities;
	library: AgentLibraryListing;
	selfHosted: boolean;
	connectForm: McpConnectForm;
	telegram: TelegramPanel;
	telegramForm: TelegramConnectForm;
	projects: Project[];
	grantable: APIScope[] | null;
};

export const load: PageServerLoad = async ({
	depends,
	locals,
	params,
	url,
}): Promise<AgentRecordData> => {
	const [{ workspace }, projects] = await Promise.all([
		locals.scope.reach(),
		locals.scope.projects(),
	]);
	depends(keys.projects(workspace.id));
	depends(keys.agent(workspace.id, params.agentId));
	depends(keys.agentCapabilities(workspace.id, params.agentId));
	depends(keys.agentLibrary(workspace.id));
	depends(keys.agentTelegram(workspace.id, params.agentId));

	const path = { workspaceId: workspace.id, agentId: params.agentId };

	const [agent, activity, capabilities, library, instance, connectForm, telegram, telegramForm, grants] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/agents/{agentId}", { params: { path } }),
		locals.api.GET("/workspaces/{workspaceId}/agents/{agentId}/activity", {
			params: { path, query: { limit: 50 } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/agents/{agentId}/capabilities", { params: { path } }),
		locals.api.GET("/workspaces/{workspaceId}/agent-library", {
			params: { path: { workspaceId: workspace.id } },
		}),
		reachInstance(locals.api, url),
		mcpConnectForm(workspace.id, `${url.pathname}?tab=capabilities`),
		locals.api.GET("/workspaces/{workspaceId}/agents/{agentId}/telegram", { params: { path } }),
		telegramConnectForm(workspace.id, params.agentId),
		locals.api.GET("/workspaces/{workspaceId}/agents/grantable-scopes", {
			params: { path: { workspaceId: workspace.id } },
		}),
	]);

	const listedCapability: AgentCapabilities = capabilities.data
		? listedCapabilities(capabilities.data.skills, capabilities.data.mcpServers)
		: capabilities.response.status === 403 || capabilities.response.status === 404
			? { kind: "forbidden" }
			: { kind: "unavailable" };

	const listedLibraryItems: AgentLibraryListing = library.data
		? listedLibrary(library.data)
		: library.response.status === 403
			? { kind: "forbidden" }
			: { kind: "unavailable" };

	const telegramPanel: TelegramPanel = telegram.data
		? { kind: "connected", bot: telegram.data }
		: telegram.response.status === 404
			? { kind: "disconnected" }
			: telegram.response.status === 403
				? { kind: "forbidden" }
				: { kind: "unavailable" };

	const shared = {
		capabilities: listedCapability,
		library: listedLibraryItems,
		selfHosted: instance.selfHosted,
		connectForm,
		telegram: telegramPanel,
		telegramForm,
		projects: projects.filter((project) => !project.archived),
		grantable: grants.data?.scopes ?? null,
	};

	if (agent.error || !agent.data) {
		const status = agent.response.status;
		const record: AgentRecord =
			status === 403
				? { kind: "forbidden" }
				: status === 404
					? { kind: "missing" }
					: status === 409
						? { kind: "authority_missing" }
						: { kind: "unavailable" };

		return { record, activity: { kind: "unavailable" }, ...shared };
	}

	const record: AgentRecord = { kind: "ready", value: agent.data };

	if (activity.error || !activity.data) {
		return { record, activity: { kind: "unavailable" }, ...shared };
	}

	if (activity.data.events.length === 0) {
		return { record, activity: { kind: "empty" }, ...shared };
	}

	return {
		record,
		activity: {
			kind: "ready",
			events: activity.data.events,
			nextCursor: activity.data.nextCursor,
		},
		...shared,
	};
};

export const actions: Actions = {
	connect: connectMcpServer,
	telegram: connectTelegram,
};
