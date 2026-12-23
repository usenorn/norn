import { keys } from "#lib/api/keys.js";
import { statesFor } from "#lib/team/states.js";
import { teamOf } from "#lib/team/team-settings.js";
import type { PageServerLoad } from "./$types";
import { teamSettingsOf } from "#lib/team/team-settings.server.js";

const branchTemplate = "{handle}/{reference}-{title}";

export const load: PageServerLoad = async ({ depends, route, locals, params }) => {
	depends(keys.page(route.id));

	const [{ workspace }, settings] = await Promise.all([
		locals.scope.reach(),
		teamSettingsOf(locals.scope, params.teamKey),
	]);
	const team = teamOf(settings);

	if (!team) {
		return {
			rules: [],
			sourceControlSettings: { teamId: "", branchTemplate },
			states: statesFor(undefined),
		};
	}

	const path = { workspaceId: workspace.id, teamId: team.id };

	const [rules, scmSettings, states] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/teams/{teamId}/source-control/rules", {
			params: { path },
		}),
		locals.api.GET("/workspaces/{workspaceId}/teams/{teamId}/source-control/settings", {
			params: { path },
		}),
		locals.api.GET("/workspaces/{workspaceId}/teams/{teamId}/states", { params: { path } }),
	]);

	return {
		rules: rules.data ?? [],
		sourceControlSettings: scmSettings.data ?? { teamId: team.id, branchTemplate },
		states: statesFor(states.data),
	};
};
