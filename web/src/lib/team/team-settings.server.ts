import { settingsFor, type TeamSettings } from "#lib/team/team-settings.js";
import type { WorkspaceScopeReader } from "#lib/workspace/scope.server.js";

export async function teamSettingsOf(
	scope: WorkspaceScopeReader,
	teamKey: string
): Promise<TeamSettings> {
	const teams = await scope.teams();

	if (!teams) return { kind: "unavailable" };

	const team = teams.find((candidate) => candidate.key === teamKey.toUpperCase());

	return team ? settingsFor(team) : { kind: "not_found" };
}
