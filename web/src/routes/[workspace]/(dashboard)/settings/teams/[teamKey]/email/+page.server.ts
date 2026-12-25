import { keys } from "#lib/api/keys.js";
import { teamOf } from "#lib/team/team-settings.js";
import { intakeFor, type IntakeSetting } from "#lib/triage/intake.js";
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
		const intake: IntakeSetting = { kind: "unavailable" };

		return { intake };
	}

	const { data, response } = await locals.api.GET(
		"/workspaces/{workspaceId}/teams/{teamId}/intake-address",
		{ params: { path: { workspaceId: workspace.id, teamId: team.id } } }
	);

	return { intake: intakeFor(data, response.status) };
};
