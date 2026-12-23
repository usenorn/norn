import { keys } from "#lib/api/keys.js";
import { issuesListing } from "#lib/issues/listing.server.js";
import { issuesPath, teamIssuesPath } from "#lib/issues/listing.js";
import { listReturn } from "#lib/issues/return-to-list.js";
import { taskListing } from "#lib/tasks/listing.server.js";
import { workspacePath } from "#lib/workspace/navigation.js";
import type { LayoutServerLoad } from "./$types";

export const load: LayoutServerLoad = async ({ url, params, locals, cookies, depends, route }) => {
	const from = listReturn(url, params.workspace, "");
	if (!from) return { queue: null };

	const source = new URL(from, url);
	const [{ workspace, member }, teams, states, views] = await Promise.all([
		locals.scope.reach(),
		locals.scope.teams(),
		locals.scope.states(),
		locals.scope.views(),
	]);
	const { now } = locals.scope;

	depends(keys.page(route.id));
	depends(keys.issues(workspace.id));

	const request = {
		api: locals.api,
		workspaceId: workspace.id,
		timezone: workspace.timezone,
		now,
		memberId: member.id,
		url: source,
		cookies,
		rememberDisplay: false,
	};

	if (source.pathname === workspacePath(workspace.slug, "/my-tasks")) {
		const listing = await taskListing({ ...request, memberName: member.name });

		return { queue: { kind: "tasks" as const, listing } };
	}

	const team = teams?.find((entry) => teamIssuesPath(workspace.slug, entry.key) === source.pathname);
	if (!team && source.pathname !== issuesPath(workspace.slug)) return { queue: null };

	const listing = await issuesListing({
		...request,
		teams: teams ?? [],
		states,
		scope: team ? { kind: "team", team } : { kind: "workspace", views: views ?? [] },
	});

	return { queue: { kind: "issues" as const, basePath: source.pathname, listing } };
};
