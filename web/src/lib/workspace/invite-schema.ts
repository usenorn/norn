import { z } from "zod";
import { isEmailAddress, parseAddresses } from "./invites";
import { membershipRoles } from "./members";

const choicesSchema = z.record(
	z.string(),
	z.object({ role: z.enum(membershipRoles), teamIds: z.array(z.uuid()) })
);

export type InviteChoices = z.infer<typeof choicesSchema>;

export const inviteSchema = z.object({
	addresses: z
		.string()
		.trim()
		.min(1, "Paste at least one email address.")
		.refine((text) => parseAddresses(text).some(isEmailAddress), {
			error: "None of those look like email addresses.",
		}),
	choices: z.string().default(""),
});

export type InviteInput = z.infer<typeof inviteSchema>;

export function chosenFor(choices: string): InviteChoices {
	if (!choices) return {};

	try {
		return choicesSchema.safeParse(JSON.parse(choices)).data ?? {};
	} catch {
		return {};
	}
}
