import { getRequestEvent, query } from "$app/server";
import { z } from "zod";
import type { RepositoryOffer } from "./source-control";

const offerAsked = z.object({ workspaceId: z.uuid(), connectionId: z.uuid() });

export const repositoryOffer = query(offerAsked, async (path): Promise<RepositoryOffer> => {
	const { data } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/source-control/connections/{connectionId}/available-repositories",
		{ params: { path } }
	);

	return data ? { kind: "offered", repositories: data } : { kind: "unreadable" };
});
