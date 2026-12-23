import { getRequestEvent, query } from "$app/server";
import { z } from "zod";
import type { DocReaders } from "./docs";
import { readReaders } from "./docs.server";

const readersAsked = z.object({
	workspaceId: z.uuid(),
	audience: z.object({
		visibility: z.enum(["workspace", "project", "personal"]),
		projectId: z.uuid().optional(),
	}),
	author: z.object({ accountId: z.uuid().optional(), name: z.string().max(400).optional() }),
});

export const docReaders = query(
	readersAsked,
	({ workspaceId, audience, author }): Promise<DocReaders> =>
		readReaders(getRequestEvent().locals.api, workspaceId, audience, author)
);
