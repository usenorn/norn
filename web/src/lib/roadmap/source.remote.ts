import { getRequestEvent, query } from "$app/server";
import { z } from "zod";
import { issueSourceText, projectSourceText, type SourceText } from "./admin";

const issueAsked = z.object({ workspaceId: z.uuid(), issueId: z.uuid() });

export const issueSource = query(issueAsked, async (path): Promise<SourceText> => {
	const { data } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/issues/{issueId}",
		{ params: { path } }
	);

	return data ? issueSourceText(data) : { kind: "unreadable" };
});

const projectAsked = z.object({ workspaceId: z.uuid(), projectId: z.uuid() });

export const projectSource = query(projectAsked, async (path): Promise<SourceText> => {
	const { data } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/projects/{projectId}",
		{ params: { path } }
	);

	return data ? projectSourceText(data) : { kind: "unreadable" };
});
