import { error } from "@sveltejs/kit";
import { getRequestEvent, query } from "$app/server";
import { z } from "zod";

const changesAsked = z.object({ workspaceId: z.uuid(), runId: z.uuid() });

export const runChanges = query(changesAsked, async (path) => {
	const { data, response } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/directory/runs/{runId}/changes",
		{ params: { path } }
	);

	if (!data) error(response.status, "The changes could not be read.");

	return data;
});
