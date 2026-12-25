import { z } from "zod";
import { needsAddress } from "./criteria";

export const evidenceSchema = z
	.object({
		kind: z.enum(["test", "screenshot", "pull_request", "person"]).default("test"),
		label: z
			.string()
			.trim()
			.min(1, "Say what the evidence is.")
			.max(200, "Keep this under 200 characters."),
		url: z.string().trim().max(2048, "Keep the link under 2,048 characters.").default(""),
	})
	.superRefine((entered, context) => {
		if (!needsAddress(entered.kind)) return;

		if (!/^https?:\/\/\S+$/i.test(entered.url)) {
			context.addIssue({
				code: "custom",
				path: ["url"],
				message: "Enter a link to the evidence, starting with https://.",
			});
		}
	});

export type EvidenceInput = z.infer<typeof evidenceSchema>;
