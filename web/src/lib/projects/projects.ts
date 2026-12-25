import { retryLine, unknownLine, type Outcome } from "#lib/api/attempt.js";
import type { components } from "#lib/api/dashboard.gen.js";
import type { ActivityFeed } from "#lib/activity/activity.js";
import type { Listed } from "#lib/api/listed.js";
import type { DocBacklinks } from "#lib/docs/docs.js";
import type { Issue } from "#lib/issues/issues.js";
import type { ProjectMemories } from "#lib/memories/memories.js";
import type { StateCategory } from "#lib/team/states.js";
import type { Team } from "#lib/team/teams.js";
import { totalIssues, type IssueProgress } from "#lib/issues/board.js";
import { calendarDate, daysBetween, onCalendarDate, onDate } from "#lib/time.js";

const targetSoonDays = 14;

export type Project = components["schemas"]["Project"];
export type ProjectSummary = components["schemas"]["ProjectSummary"];
export type ProjectState = components["schemas"]["ProjectState"];
export type ProjectHealth = components["schemas"]["ProjectHealth"];
export type ProjectMember = components["schemas"]["ProjectMember"];
export type ProjectStatusUpdate = components["schemas"]["ProjectStatusUpdate"];
export type ProjectLink = components["schemas"]["ProjectLink"];

export const projectStates: ProjectState[] = [
	"planned",
	"active",
	"paused",
	"completed",
	"cancelled",
];

export const stateLabels: Record<ProjectState, string> = {
	planned: "Planned",
	active: "In progress",
	paused: "Paused",
	completed: "Completed",
	cancelled: "Cancelled",
};

export const stateNotes: Record<ProjectState, string> = {
	planned: "Agreed, but not started.",
	active: "Work is happening now.",
	paused: "Deliberately set down, to be picked up again.",
	completed: "Finished. It can be archived.",
	cancelled: "Stopped for good. It can be archived.",
};

export const healths: ProjectHealth[] = ["on_track", "at_risk", "off_track"];

export const healthLabels: Record<ProjectHealth, string> = {
	on_track: "On track",
	at_risk: "At risk",
	off_track: "Off track",
};

export function stateLabel(state: ProjectState): string {
	return stateLabels[state];
}

export function healthLabel(health: ProjectHealth | undefined): string {
	return health ? healthLabels[health] : "No update yet";
}

export function finished(state: ProjectState): boolean {
	return state === "completed" || state === "cancelled";
}

export function projectPath(workspace: string, project: ProjectSummary): string {
	return `/${workspace}/projects/${project.slug}`;
}

export function projectsPath(workspace: string): string {
	return `/${workspace}/projects`;
}

export type ProjectListing =
	| { kind: "loading" }
	| { kind: "unavailable" }
	| { kind: "empty" }
	| { kind: "no_matches" }
	| { kind: "ready"; projects: ProjectSummary[] };

export type ProjectPart = "members" | "links" | "updates";

export type ProjectDetail =
	| { kind: "loading" }
	| { kind: "unavailable" }
	| { kind: "not_found" }
	| {
			kind: "ready";
			project: Project;
			members: ProjectMember[];
			links: ProjectLink[];
			docs: DocBacklinks;
			memories: ProjectMemories;
			updates: ProjectStatusUpdate[];
			unread: ProjectPart[];
			rows: Listed<Issue>;
			activity: ActivityFeed;
	  };

export type ProjectFailure =
	| { kind: "slug_taken" }
	| { kind: "archived" }
	| { kind: "not_archived" }
	| { kind: "not_finished" }
	| { kind: "member_exists" }
	| { kind: "has_scoped_agents" }
	| { kind: "has_docs" }
	| { kind: "has_memories" }
	| { kind: "invalid"; fields: string[] }
	| { kind: "forbidden" }
	| { kind: "unavailable" };

const failureMessages: Record<ProjectFailure["kind"], string> = {
	slug_taken: "Another project in this workspace already uses that address.",
	archived: "This project is archived. Bring it back before changing it.",
	not_archived: "This project is not archived.",
	not_finished: "Only a completed or cancelled project can be archived.",
	member_exists: "They are already on this project.",
	has_scoped_agents:
		"Agents are scoped to this project, so deleting it would leave them without one. Change their scope on the agent's settings page first.",
	has_docs:
		"Docs are shared with this project, so deleting it would leave them without an audience. Share them elsewhere first.",
	has_memories:
		"Memories are shared with this project or apply to it, so deleting it would leave them without one. Share or supersede them first.",
	invalid: "Check the highlighted fields and try again.",
	forbidden: "Only the project lead or a workspace administrator can change this project.",
	unavailable: retryLine,
};

export type ProjectRefusal = { line: string; fields: string[] };

export function projectRefusal(outcome: Exclude<Outcome<unknown>, { kind: "done" }>): ProjectRefusal {
	if (outcome.kind === "unknown") return { line: unknownLine, fields: [] };

	const failure = readProjectFailure(outcome.problem);

	return {
		line: projectFailureMessage(failure),
		fields: failure.kind === "invalid" ? failure.fields : [],
	};
}

export function projectFailureMessage(failure: ProjectFailure): string {
	return failureMessages[failure.kind];
}

const conflictKinds: Record<string, ProjectFailure["kind"]> = {
	project_slug_taken: "slug_taken",
	project_archived: "archived",
	project_not_archived: "not_archived",
	project_not_finished: "not_finished",
	project_member_exists: "member_exists",
	project_has_scoped_agents: "has_scoped_agents",
	project_has_docs: "has_docs",
	project_has_memories: "has_memories",
};

export function readProjectFailure(problem: unknown): ProjectFailure {
	if (typeof problem !== "object" || problem === null) return { kind: "unavailable" };

	if ("code" in problem && typeof problem.code === "string") {
		const kind = conflictKinds[problem.code];
		if (kind) return { kind } as ProjectFailure;
	}

	if ("errors" in problem && Array.isArray(problem.errors)) {
		return {
			kind: "invalid",
			fields: problem.errors.map((entry: { field?: string }) => entry.field ?? ""),
		};
	}

	if ("status" in problem && problem.status === 403) return { kind: "forbidden" };

	return { kind: "unavailable" };
}

export type CategoryGroup = { category: StateCategory; issues: Issue[] };

const categoryOrder: StateCategory[] = ["not_started", "active", "complete", "abandoned"];

export function groupByCategory(issues: Issue[]): CategoryGroup[] {
	return categoryOrder
		.map((category) => ({
			category,
			issues: issues.filter((issue) => issue.state.category === category),
		}))
		.filter((group) => group.issues.length > 0);
}

export function teamProjectsPath(workspace: string, teamKey: string): string {
	return `/${workspace}/teams/${teamKey}/projects`;
}

export type ProjectStanding = "on_track" | "at_risk" | "completed" | "cancelled";

export function projectStanding(project: ProjectSummary): ProjectStanding {
	if (project.state === "completed") return "completed";
	if (project.state === "cancelled") return "cancelled";
	if (project.health === "at_risk" || project.health === "off_track") return "at_risk";

	return "on_track";
}

export const standingLabels: Record<ProjectStanding, string> = {
	on_track: "On track",
	at_risk: "At risk",
	completed: "Completed",
	cancelled: "Cancelled",
};

export function targetLine(project: ProjectSummary, now: string, timezone: string): string {
	const standing = projectStanding(project);

	if (standing === "completed") {
		return project.archivedAt
			? `completed ${onDate(project.archivedAt, timezone)}`
			: "completed";
	}

	if (standing === "cancelled") {
		return project.archivedAt
			? `cancelled ${onDate(project.archivedAt, timezone)}`
			: "cancelled";
	}

	if (!project.targetOn) return "no target date";

	const days = daysBetween(calendarDate(now, timezone), project.targetOn);
	const target = `target ${onCalendarDate(project.targetOn)}`;

	if (days > 0 && days <= targetSoonDays) {
		return `${target} · ${days} ${days === 1 ? "day" : "days"}`;
	}

	return days < 0 ? `${target} · ${-days} ${days === -1 ? "day" : "days"} over` : target;
}

export type ScopeSegment = { label: string; count: number; token: string };

export function scopeSegments(progress: IssueProgress): ScopeSegment[] {
	return [
		{ label: "Done", count: progress.complete, token: "state-complete" },
		{ label: "In progress", count: progress.active, token: "state-active" },
		{ label: "Not started", count: progress.notStarted, token: "state-not-started" },
		{ label: "Cancelled", count: progress.abandoned, token: "state-abandoned" },
	].filter((segment) => segment.count > 0);
}

export function progressLabel(progress: IssueProgress): string {
	const total = totalIssues(progress);

	if (total === 0) return "no issues yet";

	return `${progress.complete}/${total} done · ${Math.round((progress.complete / total) * 100)}%`;
}

const everyTeam = "Every team";

function namedTeams(teamIds: string[], teams: Team[]): string[] {
	return teams.filter((team) => teamIds.includes(team.id)).map((team) => team.name);
}

export function teamsLine(project: ProjectSummary, teams: Team[]): string {
	const named = namedTeams(project.teamIds ?? [], teams);

	return named.length > 0 ? named.join(" · ") : everyTeam;
}

export function teamsChoice(teamIds: string[], teams: Team[]): string {
	const named = namedTeams(teamIds, teams);

	if (named.length === 0) return everyTeam;
	if (named.length > 2) return `${named.length} teams`;

	return named.join(" · ");
}
