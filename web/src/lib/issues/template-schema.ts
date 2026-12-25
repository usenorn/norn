import { z } from "zod";

export const templateNameLimit = 128;

export const templateSchema = z.object({
	name: z
		.string()
		.trim()
		.min(1, "Give the template a name.")
		.max(templateNameLimit, `Keep the name under ${templateNameLimit} characters.`),
	description: z.string().trim(),
	title: z.string().trim(),
	body: z.unknown(),
	requiredFields: z.array(
		z.enum(["assignee", "project", "cycle", "estimate", "dueOn", "labels", "priority"])
	),
});

export type TemplateInput = z.infer<typeof templateSchema>;
