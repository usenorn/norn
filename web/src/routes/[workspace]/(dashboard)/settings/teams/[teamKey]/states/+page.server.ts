import { keys } from "#lib/api/keys.js";
import { statesFor, type StateList } from "#lib/team/states.js";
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
		const states: StateList = { kind: "unavailable" };

		return { states };
	}

	const { data } = await locals.api.GET("/workspaces/{workspaceId}/teams/{teamId}/states", {
		params: { path: { workspaceId: workspace.id, teamId: team.id } },
	});

	return { states: statesFor(data) };
};
