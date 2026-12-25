import { keys } from "#lib/api/keys.js";
import type { TeamNotificationSetting } from "#lib/notifications/notifications.js";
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
	const unavailable: TeamNotificationSetting = { kind: "unavailable" };

	if (!team) return { notifications: unavailable };

	const { data } = await locals.api.GET(
		"/workspaces/{workspaceId}/teams/{teamId}/notification-settings",
		{ params: { path: { workspaceId: workspace.id, teamId: team.id } } }
	);

	const notifications: TeamNotificationSetting = data
		? { kind: "ready", settings: data }
		: unavailable;

	return { notifications };
};
