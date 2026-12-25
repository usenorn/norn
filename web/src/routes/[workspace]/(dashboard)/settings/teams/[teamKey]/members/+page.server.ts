import { keys } from "#lib/api/keys.js";
import { rosterFor, type TeamRoster } from "#lib/team/members.js";
import { teamOf } from "#lib/team/team-settings.js";
import type { PageServerLoad } from "./$types";
import { teamSettingsOf } from "#lib/team/team-settings.server.js";

export const load: PageServerLoad = async ({ depends, route, locals, params, url }) => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const [{ workspace }, settings] = await Promise.all([
		scope.reach(),
		teamSettingsOf(scope, params.teamKey),
	]);
	const team = teamOf(settings);

	if (!team) {
		const roster: TeamRoster = { kind: "unavailable" };

		return { roster };
	}

	const members = await locals.api.GET("/workspaces/{workspaceId}/teams/{teamId}/members", {
		params: { path: { workspaceId: workspace.id, teamId: team.id } },
	});

	return { roster: rosterFor(members.data) };
};
