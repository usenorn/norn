import { getRequestEvent, query } from "$app/server";
import { z } from "zod";
import type { FileDiff } from "./diff";
import { readFileDiff } from "./diff.server";

const fileAsked = z.object({
	workspaceId: z.uuid(),
	executionId: z.string().min(1).max(100),
	artifactId: z.uuid(),
	path: z.string().min(1).max(4096),
});

export const fileDiff = query(
	fileAsked,
	(asked): Promise<FileDiff> => readFileDiff(getRequestEvent().locals.api, asked)
);
