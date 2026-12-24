import type { Client } from "openapi-fetch";
import type { paths } from "#lib/api/dashboard.gen.js";
import type { Agent } from "#lib/agents/agents.js";
import {
	docReadersShown,
	type Doc,
	type DocAudience,
	type DocLinks,
	type DocReaders,
	type DocOutline,
	type DocBacklinks,
} from "./docs";

export type DocRead = { kind: "ready"; doc: Doc } | { kind: "not_found" } | { kind: "unavailable" };

export async function readDoc(api: Client<paths>, workspaceId: string, docId: string): Promise<DocRead> {
	const { data, error, response } = await api.GET("/workspaces/{workspaceId}/docs/{docId}", {
		params: { path: { workspaceId, docId } },
	});

	if (response.status === 404 || response.status === 400) return { kind: "not_found" };
	if (error || !data) return { kind: "unavailable" };

	return { kind: "ready", doc: data };
}

export async function readOutline(api: Client<paths>, workspaceId: string): Promise<DocOutline | null> {
	const { data } = await api.GET("/workspaces/{workspaceId}/docs/outline", {
		params: { path: { workspaceId } },
	});

	return data ?? null;
}

export async function readAgents(api: Client<paths>, workspaceId: string): Promise<Agent[]> {
	const { data } = await api.GET("/workspaces/{workspaceId}/agents", {
		params: { path: { workspaceId } },
	});

	return (data ?? []).map((listed) => listed.agent);
}

export async function readReaders(
	api: Client<paths>,
	workspaceId: string,
	audience: DocAudience,
	author: { accountId?: string; name?: string }
): Promise<DocReaders> {
	switch (audience.visibility) {
		case "personal":
			return { kind: "author", accountId: author.accountId, name: author.name ?? "Its author" };
		case "workspace": {
			const { data } = await api.GET("/workspaces/{workspaceId}/members", {
				params: { path: { workspaceId }, query: { kind: ["person"], limit: docReadersShown } },
			});

			if (!data) return { kind: "unavailable" };

			return {
				kind: "people",
				people: data.members.map((member) => ({
					accountId: member.accountId,
					name: member.displayName || member.email || "A member",
				})),
				more: Boolean(data.nextCursor),
			};
		}
		case "project": {
			if (!audience.projectId) return { kind: "unavailable" };

			const { data } = await api.GET("/workspaces/{workspaceId}/projects/{projectId}/members", {
				params: { path: { workspaceId, projectId: audience.projectId } },
			});

			if (!data) return { kind: "unavailable" };

			return {
				kind: "people",
				people: data
					.slice(0, docReadersShown)
					.map((member) => ({ accountId: member.accountId, name: member.displayName || member.email })),
				more: data.length > docReadersShown,
			};
		}
	}
}

export async function readDocLinks(api: Client<paths>, workspaceId: string, docId: string): Promise<DocLinks> {
	const { data } = await api.GET("/workspaces/{workspaceId}/docs/{docId}/links", {
		params: { path: { workspaceId, docId } },
	});

	return data ? { kind: "ready", links: data.links } : { kind: "unavailable" };
}

export async function readIssueDocs(
	api: Client<paths>,
	workspaceId: string,
	issueId: string
): Promise<DocBacklinks> {
	const { data } = await api.GET("/workspaces/{workspaceId}/issues/{issueId}/docs", {
		params: { path: { workspaceId, issueId } },
	});

	return data ? { kind: "ready", docs: data.docs } : { kind: "unavailable" };
}

export async function readProjectDocs(
	api: Client<paths>,
	workspaceId: string,
	projectId: string
): Promise<DocBacklinks> {
	const { data } = await api.GET("/workspaces/{workspaceId}/projects/{projectId}/docs", {
		params: { path: { workspaceId, projectId } },
	});

	return data ? { kind: "ready", docs: data.docs } : { kind: "unavailable" };
}
