import { keys } from "#lib/api/keys.js";
import { teamOf } from "#lib/team/team-settings.js";
import type { PageServerLoad } from "./$types";
import { teamSettingsOf } from "#lib/team/team-settings.server.js";

export const load: PageServerLoad = async ({ depends, route, locals, params }) => {
	depends(keys.page(route.id));

	const [{ workspace }, settings] = await Promise.all([
		locals.scope.reach(),
		teamSettingsOf(locals.scope, params.teamKey),
	]);
	const team = teamOf(settings);

	if (!team) return { agents: null };

	const { data } = await locals.api.GET(
		"/workspaces/{workspaceId}/teams/{teamId}/agent-settings",
		{ params: { path: { workspaceId: workspace.id, teamId: team.id } } }
	);

	return { agents: data ?? null };
};
