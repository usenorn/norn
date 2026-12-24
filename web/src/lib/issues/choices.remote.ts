import { error } from "@sveltejs/kit";
import { getRequestEvent, query } from "$app/server";
import { z } from "zod";
import type { Agent } from "#lib/agents/agents.js";
import type { Cycle } from "#lib/cycles/cycles.js";
import type { ProjectSummary } from "#lib/projects/projects.js";

const unavailable = "This list could not be loaded.";

export const openProjects = query(
	z.object({ workspaceId: z.uuid() }),
	async (path): Promise<ProjectSummary[]> => {
		const { data } = await getRequestEvent().locals.api.GET("/workspaces/{workspaceId}/projects", {
			params: { path },
		});

		if (!data) error(503, unavailable);

		return data.filter((project) => !project.archived);
	}
);

export const openCycles = query(
	z.object({ workspaceId: z.uuid(), teamId: z.uuid() }),
	async ({ workspaceId, teamId }): Promise<Cycle[]> => {
		const { data } = await getRequestEvent().locals.api.GET("/workspaces/{workspaceId}/cycles", {
			params: { path: { workspaceId }, query: { teamId } },
		});

		if (!data) error(503, unavailable);

		return data.filter((cycle) => cycle.phase !== "closed");
	}
);

export const agentsWithinReach = query(
	z.object({ workspaceId: z.uuid(), issueId: z.uuid() }),
	async (path): Promise<Agent[]> => {
		const { data } = await getRequestEvent().locals.api.GET(
			"/workspaces/{workspaceId}/issues/{issueId}/delegation/agents",
			{ params: { path } }
		);

		if (!data) error(503, unavailable);

		return data;
	}
);
