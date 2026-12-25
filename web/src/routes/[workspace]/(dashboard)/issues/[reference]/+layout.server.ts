import { keys } from "#lib/api/keys.js";
import { issuesListing } from "#lib/issues/listing.server.js";
import { issuesPath, teamIssuesPath } from "#lib/issues/listing.js";
import { listReturn } from "#lib/issues/return-to-list.js";
import { taskListing } from "#lib/tasks/listing.server.js";
import { workspacePath } from "#lib/workspace/navigation.js";
import type { IssueQueue } from "#lib/issues/queue.js";
import type { LayoutServerLoad } from "./$types";

export const load: LayoutServerLoad = async ({
	url,
	params,
	locals,
	cookies,
	depends,
	route,
	isDataRequest,
}) => {
	const scope = locals.scope({ params, url });

	const from = listReturn(url, params.workspace, "");
	if (!from) return { queue: null };

	const source = new URL(from, url.origin);
	const [{ workspace, member }, teams, states, views] = await Promise.all([
		scope.reach(),
		scope.teams(),
		scope.states(),
		scope.views(),
	]);
	depends(keys.states(workspace.id));
	depends(keys.teams(workspace.id));
	depends(keys.views(workspace.id));
	const { now } = scope;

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
	};

	if (source.pathname === workspacePath(workspace.slug, "/my-tasks")) {
		return offered(from, isDataRequest, async () => ({
			kind: "tasks",
			listing: await taskListing({ ...request, memberName: member.name }),
		}));
	}

	const team = teams?.find((entry) => teamIssuesPath(workspace.slug, entry.key) === source.pathname);
	if (!team && source.pathname !== issuesPath(workspace.slug)) return { queue: null };

	return offered(from, isDataRequest, async () => ({
		kind: "issues",
		basePath: source.pathname,
		listing: await issuesListing({
		...request,
		teams: teams ?? [],
		states,
		scope: team ? { kind: "team", team } : { kind: "workspace", views: views ?? [] },
		}),
	}));
};

async function offered(from: string, streamed: boolean, read: () => Promise<IssueQueue>) {
	const queue = read().catch(() => null);

	return { queue: { from, listing: streamed ? queue : await queue } };
}
