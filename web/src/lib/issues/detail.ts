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
import type { ProjectSummary } from "#lib/projects/projects.js";
import type { IssueQuestion } from "#lib/questions/questions.js";
import type { CodeLink, IssueShipping, MirrorConflict } from "#lib/source-control/source-control.js";
import type { WorkflowState } from "#lib/team/states.js";
import type { CriteriaPanel } from "./criteria.js";
import type { DescribedIssue, Issue } from "./issues.js";

export type Member = components["schemas"]["Membership"];

export type IssueSurroundings = {
	groups: LabelGroup[];
	activity: ActivityFeed;
	children: Issue[];
	relations: components["schemas"]["IssueRelationGroup"][];
	childProgress: components["schemas"]["IssueProgress"];
	cycles: Cycle[];
	projects: ProjectSummary[];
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

type IssueRelation = components["schemas"]["IssueRelation"];
type RelationGroup = components["schemas"]["IssueRelationGroup"];

export function withRelation(groups: RelationGroup[], added: IssueRelation): RelationGroup[] {
	const cleared = withoutRelation(groups, added.id);

	return cleared.some((group) => group.kind === added.kind)
		? cleared.map((group) =>
				group.kind === added.kind ? { ...group, relations: [...group.relations, added] } : group
			)
		: [...cleared, { kind: added.kind, relations: [added] }];
}

export function withoutRelation(groups: RelationGroup[], relationId: string): RelationGroup[] {
	return groups
		.map((group) => ({
			...group,
			relations: group.relations.filter((relation) => relation.id !== relationId),
		}))
		.filter((group) => group.relations.length > 0);
}

const progressOf = {
	not_started: "notStarted",
	active: "active",
	complete: "complete",
	abandoned: "abandoned",
} as const;

export function withChildState(
	around: IssueSurroundings,
	childId: string,
	state: Issue["state"]
): IssueSurroundings {
	const child = around.children.find((held) => held.id === childId);

	if (!child) return around;

	const childProgress = { ...around.childProgress };

	childProgress[progressOf[child.state.category]] -= 1;
	childProgress[progressOf[state.category]] += 1;

	return {
		...around,
		childProgress,
		children: around.children.map((held) => (held.id === childId ? { ...held, state } : held)),
	};
}

export function withChild(around: IssueSurroundings, child: Issue): IssueSurroundings {
	if (around.children.some((held) => held.id === child.id)) return around;

	const counted = progressOf[child.state.category];

	return {
		...around,
		childProgress: { ...around.childProgress, [counted]: around.childProgress[counted] + 1 },
		children: [...around.children, child],
	};
}

const arriving: IssueSurroundings = {
	groups: [],
	activity: { kind: "loading" },
	children: [],
	relations: [],
	childProgress: { notStarted: 0, active: 0, complete: 0, abandoned: 0 },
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
