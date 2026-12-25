import { z } from "zod";

export const projectLinkSchema = z.object({
	label: z
		.string()
		.trim()
		.min(1, "Say what the link is.")
		.max(60, "Keep the label under 60 characters."),
	url: z
		.url({ protocol: /^https?$/, message: "Use a full address, starting with https://." })
		.max(2000, "Keep the address under 2000 characters."),
});

export type ProjectLinkInput = z.infer<typeof projectLinkSchema>;
