import { z } from "zod";

export const startProjectSchema = z.object({
	name: z
		.string()
		.trim()
		.min(1, "Give the project a name.")
		.max(80, "Keep the name under 80 characters."),
	slug: z
		.string()
		.trim()
		.max(48, "Keep the address under 48 characters.")
		.refine((value) => value === "" || /^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(value), {
			message: "Use lower-case letters, numbers and single hyphens.",
		}),
});
