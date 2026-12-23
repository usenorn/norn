import { z } from "zod";
import { agentInstructionsMaxLength, agentInstructionsTooLong } from "#lib/agents/instructions.js";
import type { Workspace } from "#lib/workspace/settings.js";

export const workspaceSlugPattern = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;

export const workspaceSettingsSchema = z.object({
	name: z.string().trim().min(1, "Enter a workspace name.").max(80, "Keep the name under 80 characters."),
	slug: z
		.string()
		.trim()
		.toLowerCase()
		.min(2, "Use at least 2 characters.")
		.max(40, "Keep the identifier under 40 characters.")
		.regex(workspaceSlugPattern, "Lowercase letters, numbers and dashes. It is the workspace address."),
	timezone: z.string().trim().min(1, "Choose a timezone."),
	weekStartsOn: z.enum(["monday", "sunday"]),
	agentInstructions: z.string().trim().max(agentInstructionsMaxLength, agentInstructionsTooLong).default(""),
	defaultTeamId: z.string().trim().default(""),
});

export type WorkspaceSettingsInput = z.infer<typeof workspaceSettingsSchema>;

export const workspaceSettingsFields = Object.keys(
	workspaceSettingsSchema.shape
) as (keyof WorkspaceSettingsInput)[];

export function workspaceSettingsValues(workspace: Workspace): WorkspaceSettingsInput {
	return {
		name: workspace.name,
		slug: workspace.slug,
		timezone: workspace.timezone,
		weekStartsOn: workspace.weekStartsOn,
		agentInstructions: workspace.agentInstructions ?? "",
		defaultTeamId: workspace.defaultTeamId ?? "",
	};
}
