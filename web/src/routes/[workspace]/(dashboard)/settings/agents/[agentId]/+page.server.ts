import type { RequestEvent } from "@sveltejs/kit";
import type { ActivityFeed } from "#lib/activity/activity.js";
import { keys } from "#lib/api/keys.js";
import {
	listedCapabilities,
	listedLibrary,
	type AgentCapabilities,
	type AgentLibraryListing,
} from "#lib/agents/agent-capabilities.js";
import { agentActivityPage } from "#lib/agents/agent-record.js";
import { agentTab } from "#lib/agents/agent-tabs.js";
import {
	connectMcpServer,
	mcpConnectForm,
	type McpConnectForm,
} from "#lib/agents/mcp-connect.server.js";
import {
	connectTelegram,
	telegramConnectForm,
	type TelegramConnectForm,
} from "#lib/agents/telegram-connect.server.js";
import type { TelegramPanel } from "#lib/agents/telegram.js";
import { agentRecordPreviewStates } from "./preview";
import type { Actions, PageServerLoad } from "./$types";

export type AgentPanel =
	| { kind: "record" }
	| {
			kind: "capabilities";
			capabilities: AgentCapabilities;
			library: AgentLibraryListing;
			connectForm: McpConnectForm;
	  }
	| { kind: "telegram"; telegram: TelegramPanel; connectForm: TelegramConnectForm }
	| { kind: "activity"; feed: ActivityFeed };

type AgentPath = { workspaceId: string; agentId: string };

export const load: PageServerLoad = async ({
	depends,
	locals,
	params,
	route,
	url,
}): Promise<{ panel: AgentPanel }> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const preview = import.meta.env.DEV
		? agentRecordPreviewStates[url.searchParams.get("state") ?? ""]
		: undefined;
	const tab = preview?.tab ?? agentTab(url.searchParams);
	const { workspace } = await scope.reach();
	const path = { workspaceId: workspace.id, agentId: params.agentId };

	switch (tab) {
		case "capabilities":
			depends(keys.agentCapabilities(workspace.id, params.agentId));
			depends(keys.agentLibrary(workspace.id));

			return { panel: await capabilitiesPanel(locals.api, path, url.pathname) };
		case "telegram":
			depends(keys.agentTelegram(workspace.id, params.agentId));

			return { panel: await telegramPanel(locals.api, path) };
		case "activity":
			return { panel: await activityPanel(locals.api, path) };
		default:
			return { panel: { kind: "record" } };
	}
};

async function capabilitiesPanel(
	api: RequestEvent["locals"]["api"],
	path: AgentPath,
	pathname: string
): Promise<AgentPanel> {
	const [capabilities, library, connectForm] = await Promise.all([
		api.GET("/workspaces/{workspaceId}/agents/{agentId}/capabilities", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/agent-library", {
			params: { path: { workspaceId: path.workspaceId } },
		}),
		mcpConnectForm(path.workspaceId, `${pathname}?tab=capabilities`),
	]);

	return {
		kind: "capabilities",
		capabilities: capabilities.data
			? listedCapabilities(capabilities.data.skills, capabilities.data.mcpServers)
			: capabilities.response.status === 403 || capabilities.response.status === 404
				? { kind: "forbidden" }
				: { kind: "unavailable" },
		library: library.data
			? listedLibrary(library.data)
			: library.response.status === 403
				? { kind: "forbidden" }
				: { kind: "unavailable" },
		connectForm,
	};
}

async function telegramPanel(
	api: RequestEvent["locals"]["api"],
	path: AgentPath
): Promise<AgentPanel> {
	const [telegram, connectForm] = await Promise.all([
		api.GET("/workspaces/{workspaceId}/agents/{agentId}/telegram", { params: { path } }),
		telegramConnectForm(path.workspaceId, path.agentId),
	]);

	return {
		kind: "telegram",
		telegram: telegram.data
			? { kind: "connected", bot: telegram.data }
			: telegram.response.status === 404
				? { kind: "disconnected" }
				: telegram.response.status === 403
					? { kind: "forbidden" }
					: { kind: "unavailable" },
		connectForm,
	};
}

async function activityPanel(
	api: RequestEvent["locals"]["api"],
	path: AgentPath
): Promise<AgentPanel> {
	const { data } = await api.GET("/workspaces/{workspaceId}/agents/{agentId}/activity", {
		params: { path, query: { limit: agentActivityPage } },
	});

	if (!data) return { kind: "activity", feed: { kind: "unavailable" } };
	if (data.events.length === 0) return { kind: "activity", feed: { kind: "empty" } };

	return {
		kind: "activity",
		feed: { kind: "ready", events: data.events, nextCursor: data.nextCursor },
	};
}

export const actions: Actions = {
	connect: connectMcpServer,
	telegram: connectTelegram,
};
