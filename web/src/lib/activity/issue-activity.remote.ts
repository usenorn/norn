import { getRequestEvent, query } from "$app/server";
import { z } from "zod";
import type { ActivityFeed } from "./activity";
import { readActivity } from "./activity.server";

const activityAsked = z.object({ workspaceId: z.uuid(), issueId: z.uuid() });

export const issueActivity = query(activityAsked, async (path): Promise<ActivityFeed> => {
	const { data } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/issues/{issueId}/activity",
		{ params: { path } }
	);

	return readActivity(data);
});
