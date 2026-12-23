import { retryLine, unknownLine, type Outcome } from "#lib/api/attempt.js";
import type { components } from "#lib/api/dashboard.gen.js";

export type TeamMember = components["schemas"]["TeamMember"];

export type TeamRoster =
	| { kind: "loading" }
	| { kind: "empty" }
	| { kind: "ready"; members: TeamMember[] }
	| { kind: "unavailable" };

export type MemberFailure =
	| { kind: "already_member" }
	| { kind: "not_in_workspace" }
	| { kind: "forbidden" }
	| { kind: "uncertain" }
	| { kind: "unavailable" };

export function rosterFor(members: TeamMember[] | undefined): TeamRoster {
	if (!members) return { kind: "unavailable" };
	if (members.length === 0) return { kind: "empty" };

	return { kind: "ready", members };
}

export function membersOf(roster: TeamRoster): TeamMember[] {
	return "members" in roster ? roster.members : [];
}

export function memberFailure(outcome: Outcome<unknown>): MemberFailure {
	if (outcome.kind !== "refused") return { kind: "uncertain" };
	if (outcome.status === 403) return { kind: "forbidden" };
	if (outcome.status === 404) return { kind: "not_in_workspace" };

	const { code } = (outcome.problem ?? {}) as { code?: string };

	return code === "team_member_exists" ? { kind: "already_member" } : { kind: "unavailable" };
}

export function memberFailureMessage(failure: MemberFailure): string {
	switch (failure.kind) {
		case "already_member":
			return "They are already on this team.";
		case "not_in_workspace":
			return "That person is not in this workspace yet. Invite them first.";
		case "forbidden":
			return "Only workspace admins can change who is on a team.";
		case "uncertain":
			return unknownLine;
		default:
			return retryLine;
	}
}
