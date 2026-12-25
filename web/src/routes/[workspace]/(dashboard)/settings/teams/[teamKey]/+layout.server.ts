import { keys } from "#lib/api/keys.js";
import { settingsFor, type TeamSettings } from "#lib/team/team-settings.js";
import { managesTeams } from "#lib/workspace/members.js";
import type { LayoutServerLoad } from "./$types";

export const load: LayoutServerLoad = async ({ depends, params, locals, url }) => {
	const scope = locals.scope({ params, url });

	const [{ member, workspace }, teams, members] = await Promise.all([
		scope.reach(),
		scope.teams(),
		scope.members(),
	]);
	depends(keys.teams(workspace.id));
	depends(keys.members(workspace.id));

	const readOnly = !managesTeams(members, member.id);

	if (!teams) {
		const settings: TeamSettings = { kind: "unavailable" };

		return { settings, readOnly };
	}

	const team = teams.find((candidate) => candidate.key === params.teamKey.toUpperCase());
	const settings: TeamSettings = team ? settingsFor(team) : { kind: "not_found" };

	return { settings, readOnly };
};
