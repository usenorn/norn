import { z } from "zod";

export const issueEditSchema = z.object({
	title: z
		.string()
		.trim()
		.min(1, "Give the issue a title.")
		.max(200, "Keep the title under 200 characters."),
	description: z.string().default(""),
});

export type IssueEditInput = z.infer<typeof issueEditSchema>;
