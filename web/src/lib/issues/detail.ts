import type { components } from "#lib/api/dashboard.gen.js";
import type { ActivityFeed } from "#lib/activity/activity.js";
import type { Agent } from "#lib/agents/agents.js";
import type { DelegationPanel } from "#lib/agents/delegation.js";
import type { AttachmentPanel } from "#lib/attachments/attachments.js";
import type { CommentThread } from "#lib/comments/comments.js";
import type { Cycle } from "#lib/cycles/cycles.js";
import type { DocBacklinks } from "#lib/docs/docs.js";
import type { Execution, IssueChangeSet } from "#lib/executions/executions.js";
import type { DecisionRight } from "#lib/executions/reviews.js";
import type { Label, LabelGroup } from "#lib/labels/labels.js";
import type { FollowState } from "#lib/notifications/notifications.js";
import type { Project } from "#lib/projects/projects.js";
import type { IssueQuestion } from "#lib/questions/questions.js";
import type { CodeLink, IssueShipping, MirrorConflict } from "#lib/source-control/source-control.js";
import type { WorkflowState } from "#lib/team/states.js";
import type { CriteriaPanel } from "./criteria.js";
import type { DescribedIssue, Issue, IssueCandidate } from "./issues.js";

export type Member = components["schemas"]["Membership"];

export type IssueSurroundings = {
	groups: LabelGroup[];
	activity: ActivityFeed;
	children: Issue[];
	relations: components["schemas"]["IssueRelationGroup"][];
	childProgress: components["schemas"]["IssueProgress"];
	candidates: IssueCandidate[];
	cycles: Cycle[];
	projects: Project[];
	comments: CommentThread;
	follow: FollowState;
	watchers: string[];
	attachments: AttachmentPanel;
	codeLinks: CodeLink[];
	delegation: DelegationPanel;
	agents: Agent[];
	runs: Execution[];
	changeset?: IssueChangeSet;
	questions: IssueQuestion[];
	right: DecisionRight;
	mirrorConflicts: MirrorConflict[];
	shipping: IssueShipping;
	docs: DocBacklinks;
	criteria: CriteriaPanel;
};

export type IssueShared = { states: WorkflowState[]; labels: Label[]; members: Member[] };

export type IssueDetail =
	| { kind: "loading" }
	| { kind: "not_found" }
	| ({ kind: "ready"; issue: DescribedIssue } & IssueShared & IssueSurroundings)
	| { kind: "unavailable" };

export type IssueOpened =
	| { kind: "not_found" }
	| { kind: "ready"; issue: DescribedIssue }
	| { kind: "unavailable" };

export type IssueAround =
	| { kind: "ready"; issueId: string; around: IssueSurroundings }
	| { kind: "unavailable"; issueId: string };

const arriving: IssueSurroundings = {
	groups: [],
	activity: { kind: "loading" },
	children: [],
	relations: [],
	childProgress: { notStarted: 0, active: 0, complete: 0, abandoned: 0 },
	candidates: [],
	cycles: [],
	projects: [],
	comments: { kind: "loading" },
	follow: "muted",
	watchers: [],
	attachments: { kind: "loading" },
	codeLinks: [],
	delegation: { kind: "loading" },
	agents: [],
	runs: [],
	questions: [],
	right: { canDecide: false },
	mirrorConflicts: [],
	shipping: { releases: [], deployments: [] },
	docs: { kind: "ready", docs: [] },
	criteria: { kind: "empty" },
};

export function detailOf(opened: IssueOpened, around: IssueAround | null, shared: IssueShared): IssueDetail {
	if (opened.kind !== "ready") return opened;

	const settled = around?.issueId === opened.issue.id ? around : null;

	if (settled?.kind === "unavailable") return { kind: "unavailable" };

	return {
		kind: "ready",
		issue: opened.issue,
		states: shared.states.filter((state) => state.teamId === opened.issue.teamId),
		labels: shared.labels,
		members: shared.members,
		...(settled?.around ?? arriving),
	};
}
