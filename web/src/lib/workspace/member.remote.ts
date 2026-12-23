import { getRequestEvent, query } from "$app/server";
import { z } from "zod";
import type { FoundMember } from "./members";

const memberAsked = z.object({ workspaceId: z.uuid(), accountId: z.uuid() });

export const foundMember = query(memberAsked, async (path): Promise<FoundMember> => {
	const { data, response } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/members/{accountId}",
		{ params: { path } }
	);

	if (data) return { kind: "member", member: data };

	return { kind: response.status === 404 ? "nobody" : "unavailable" };
});
