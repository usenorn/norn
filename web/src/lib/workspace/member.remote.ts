import { error } from "@sveltejs/kit";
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

const matchAsked = z.object({ workspaceId: z.uuid(), text: z.string().trim().min(1).max(200) });

const offeredAtOnce = 20;

export const matchingMembers = query(matchAsked, async ({ workspaceId, text }) => {
	const { data, response } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/members",
		{ params: { path: { workspaceId }, query: { query: text, limit: offeredAtOnce } } }
	);

	if (!data) error(response.status, "The members could not be searched.");

	return data.members.filter((member) => !member.deactivatedAt);
});
