import { redirect } from "@sveltejs/kit";
import type { Client } from "openapi-fetch";
import { keys } from "#lib/api/keys.js";
import type { components, paths } from "#lib/api/dashboard.gen.js";
import { readActivity } from "#lib/activity/activity.server.js";
import { currentDelegation } from "#lib/agents/delegation.js";
import type { AttachmentPanel } from "#lib/attachments/attachments.js";
import type { CommentThread } from "#lib/comments/comments.js";
import { readIssueDocs } from "#lib/docs/docs.server.js";
import { readDecisionRight } from "#lib/executions/decision.server.js";
import type { CriteriaPanel } from "#lib/issues/criteria.js";
import type { IssueAround, IssueOpened, IssuePart } from "#lib/issues/detail.js";
import type { DescribedIssue } from "#lib/issues/issues.js";
import type { PageServerLoad } from "./$types";

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;


export type IssuePageData = { opened: IssueOpened; around: IssueAround | Promise<IssueAround> | null };

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
	isDataRequest,
}): Promise<IssuePageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();
	const identifier = params.reference;

	const issue = uuid.test(identifier)
		? await locals.api.GET("/workspaces/{workspaceId}/issues/{issueId}", {
				params: { path: { workspaceId: workspace.id, issueId: identifier } },
			})
		: await locals.api.GET("/workspaces/{workspaceId}/issues/by-reference/{reference}", {
				params: { path: { workspaceId: workspace.id, reference: identifier } },
			});

	if (issue.error?.status === 404) return { opened: { kind: "not_found" }, around: null };
	if (issue.error?.status === 422) return { opened: { kind: "not_found" }, around: null };
	if (!issue.data) return { opened: { kind: "unavailable" }, around: null };

	if (issue.data.reference !== identifier) {
		redirect(308, `/${params.workspace}/issues/${issue.data.reference}${url.search}`);
	}

	depends(keys.issue(issue.data.id));

	const issueId = issue.data.id;
	const around = surroundingsOf(
		locals.api,
		workspace.id,
		issue.data,
		url.searchParams.get("comment")
	).catch((): IssueAround => ({ kind: "unavailable", issueId }));

	return {
		opened: { kind: "ready", issue: issue.data },
		around: isDataRequest ? around : await around,
	};
};

async function surroundingsOf(
	api: Client<paths>,
	workspaceId: string,
	issue: DescribedIssue,
	comment: string | null
): Promise<IssueAround> {
	const path = { workspaceId, issueId: issue.id };

	const [
		activity,
		children,
		relations,
		comments,
		attachments,
		follow,
		watchers,
		codeLinks,
		mirrorConflicts,
		shipping,
		delegations,
		questions,
		runs,
		changeset,
		right,
		docs,
		criteria,
	] = await Promise.all([
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/activity", {
			params: { path },
		}),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/children", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/relations", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/comments", {
			params: { path, query: comment ? { around: comment } : {} },
		}),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/attachments", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/follow", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/followers", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/code-links", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/mirror-conflicts", {
			params: { path },
		}),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/shipping", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/delegation", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/questions", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/executions", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/changeset", { params: { path } }),
		readDecisionRight(api, workspaceId, path.issueId),
		readIssueDocs(api, workspaceId, path.issueId),
		api.GET("/workspaces/{workspaceId}/issues/{issueId}/criteria", { params: { path } }),
	]);

	if (!activity.data || !children.data || !relations.data) {
		return { kind: "unavailable", issueId: issue.id };
	}

	return {
		kind: "ready",
		issueId: issue.id,
		around: {
			unread: unreadParts({
				watching: [follow, watchers],
				changes: [codeLinks, mirrorConflicts, shipping],
				runs: [runs, changeset],
				questions: [questions],
			}),
			activity: readActivity(activity.data),
			children: children.data.issues,
			childProgress: children.data.progress,
			relations: relations.data.groups,
			comments: readThread(comments.data),
			attachments: readAttachments(attachments.data),
			follow: follow.data?.state ?? "muted",
			watchers: (watchers.data?.followers ?? []).map((watcher) => watcher.accountId),
			codeLinks: codeLinks.data ?? [],
			delegation: delegations.data
				? currentDelegation(delegations.data)
				: { kind: "unavailable" },
			runs: runs.data ?? [],
			changeset: changeset.data,
			questions: questions.data?.questions ?? [],
			right,
			mirrorConflicts: mirrorConflicts.data ?? [],
			shipping: shipping.data ?? { releases: [], deployments: [] },
			docs,
			criteria: readCriteria(criteria.data),
		},
	};
}

function unreadParts(answers: Record<IssuePart, { response: Response }[]>): IssuePart[] {
	const parts = Object.entries(answers) as [IssuePart, { response: Response }[]][];

	return parts
		.filter(([, asked]) =>
			asked.some(({ response }) => response.status === 429 || response.status >= 500)
		)
		.map(([part]) => part);
}

function readCriteria(page: components["schemas"]["AcceptanceCriterionList"] | undefined): CriteriaPanel {
	if (!page) return { kind: "unavailable" };
	if (page.criteria.length === 0) return { kind: "empty" };

	return { kind: "ready", criteria: page.criteria };
}

function readThread(page: components["schemas"]["IssueCommentPage"] | undefined): CommentThread {
	if (!page) return { kind: "unavailable" };
	if (page.comments.length === 0) return { kind: "empty" };

	return { kind: "ready", comments: page.comments, nextCursor: page.nextCursor };
}

function readAttachments(
	page: components["schemas"]["AttachmentList"] | undefined
): AttachmentPanel {
	if (!page) return { kind: "unavailable" };
	if (page.attachments.length === 0) return { kind: "empty" };

	return { kind: "ready", attachments: page.attachments };
}
