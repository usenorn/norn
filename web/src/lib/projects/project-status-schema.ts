import { z } from "zod";

export const projectStatusSchema = z.object({
	health: z.enum(["on_track", "at_risk", "off_track"]),
	body: z
		.string()
		.trim()
		.min(1, "Say what changed.")
		.max(2000, "Keep the update under 2000 characters."),
});

export type ProjectStatusInput = z.infer<typeof projectStatusSchema>;
