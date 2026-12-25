import type { IssueProgress } from "#lib/issues/board.js";
import { keys } from "#lib/api/keys.js";
import { listed } from "#lib/api/listed.js";
import { issuePageSize } from "#lib/issues/filter.js";
import type { ProjectDetail, ProjectPart } from "#lib/projects/projects.js";
import { readProjectDocs } from "#lib/docs/docs.server.js";
import { readProjectMemories } from "#lib/memories/memories.server.js";
import { projectPreviewStates } from "./preview";
import type { components } from "#lib/api/dashboard.gen.js";
import { readActivity } from "#lib/activity/activity.server.js";
import type { PageServerLoad } from "./$types";

export type ProjectPageData = {
	detail: ProjectDetail;
	progress: IssueProgress | undefined;
};

const unavailable: ProjectPageData = {
	detail: { kind: "unavailable" },
	progress: undefined,
};

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<ProjectPageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	depends(keys.projects(workspace.id));
	depends(keys.issues(workspace.id));
	depends(keys.memories(workspace.id));

	if (import.meta.env.DEV && projectPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { detail: { kind: "loading" }, progress: undefined };
	}

	const found = await locals.api.GET("/workspaces/{workspaceId}/projects/by-slug/{projectSlug}", {
		params: { path: { workspaceId: workspace.id, projectSlug: params.slug } },
	});

	if (found.response.status === 404) return { ...unavailable, detail: { kind: "not_found" } };

	if (found.error || !found.data) return unavailable;

	const project = found.data;

	const path = { workspaceId: workspace.id, projectId: project.id };

	const [members, updates, issues, activity, progress, links, docs, memories] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/projects/{projectId}/members", { params: { path } }),
		locals.api.GET("/workspaces/{workspaceId}/projects/{projectId}/status", { params: { path } }),
		locals.api.GET("/workspaces/{workspaceId}/issues", {
			params: {
				path: { workspaceId: workspace.id },
				query: { projectId: project.id, limit: issuePageSize },
			},
		}),
		locals.api.GET("/workspaces/{workspaceId}/projects/{projectId}/activity", {
			params: { path: { workspaceId: workspace.id, projectId: project.id } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/issues/progress", {
			params: { path: { workspaceId: workspace.id }, query: { projectId: project.id } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/projects/{projectId}/links", {
			params: { path: { workspaceId: workspace.id, projectId: project.id } },
		}),
		readProjectDocs(locals.api, workspace.id, project.id),
		readProjectMemories(locals.api, workspace.id, project.id),
	]);

	const unread: ProjectPart[] = [];

	if (!members.data) unread.push("members");
	if (!links.data) unread.push("links");
	if (!updates.data) unread.push("updates");

	return {
		detail: {
			kind: "ready",
			project,
			members: members.data ?? [],
			links: links.data ?? [],
			docs,
			memories,
			updates: updates.data ?? [],
			unread,
			rows: listed(
				issues.data && {
					data: { rows: issues.data.issues, nextCursor: issues.data.nextCursor },
				}
			),
			activity: readActivity(activity.data),
		},
		progress: progress.data,
	};
};
