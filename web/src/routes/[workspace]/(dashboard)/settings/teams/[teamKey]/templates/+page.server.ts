import { keys } from "#lib/api/keys.js";
import { templatesFor } from "#lib/issues/templates.js";
import { teamOf } from "#lib/team/team-settings.js";
import { teamSettingsOf } from "#lib/team/team-settings.server.js";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ depends, route, locals, params, url }) => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const [{ workspace }, settings] = await Promise.all([
		scope.reach(),
		teamSettingsOf(scope, params.teamKey),
	]);
	const team = teamOf(settings);

	if (!team) return { templates: templatesFor(undefined) };

	const { data } = await locals.api.GET("/workspaces/{workspaceId}/issue-templates", {
		params: { path: { workspaceId: workspace.id }, query: { teamId: team.id } },
	});

	return { templates: templatesFor(data?.templates) };
};
