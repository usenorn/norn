import { retryLine } from "#lib/api/attempt.js";
import type { components, operations } from "#lib/api/dashboard.gen.js";

export { joinedOn, lastActive } from "#lib/time.js";

export type Membership = components["schemas"]["Membership"];
export type AccountKind = components["schemas"]["AccountKind"];
export type MembershipRole = components["schemas"]["MembershipRole"];
export type MembershipSource = components["schemas"]["MembershipSource"];
export type MemberAuthMethod = components["schemas"]["SessionAuthMethod"];
export type MemberPage = components["schemas"]["MemberPage"];
export type MemberRemovalPreview = components["schemas"]["MemberRemovalPreview"];
export type MemberTeam = components["schemas"]["Team"];

export const memberPageSize = 25;
export const searchDebounceMs = 250;

export const membershipRoles: MembershipRole[] = ["admin", "member", "viewer"];

export const machineKinds: AccountKind[] = ["agent", "integration"];

export function machine(kind: AccountKind | undefined): boolean {
	return kind !== undefined && machineKinds.includes(kind);
}

export type MemberSegment = "people" | "agents";

export const memberSegments: MemberSegment[] = ["people", "agents"];

export const segmentLabels: Record<MemberSegment, string> = {
	people: "People",
	agents: "Agents & integrations",
};

export function segmentFrom(value: string | null): MemberSegment {
	return value === "agents" ? "agents" : "people";
}

export function kindsFor(segment: MemberSegment): AccountKind[] {
	return segment === "agents" ? machineKinds : ["person"];
}

export function assignable(kind: AccountKind | undefined): boolean {
	return !machine(kind);
}

export function assignees(members: Membership[]): Membership[] {
	return members.filter((member) => assignable(member.kind));
}

export const roleLabels: Record<MembershipRole, string> = {
	admin: "Admin",
	member: "Member",
	viewer: "Viewer",
};

export const roleNotes: Record<MembershipRole, string> = {
	admin: "Everything a member can do, plus workspace settings, members, and teams.",
	member: "Creates and works on issues in the teams they can see.",
	viewer: "Reads and comments. Cannot create or change issues.",
};

export type MemberListing =
	| { kind: "loading" }
	| { kind: "empty" }
	| { kind: "results"; members: Membership[]; nextCursor?: string }
	| { kind: "no_matches"; query: string }
	| { kind: "unavailable" };

export type MemberRemoval =
	| { kind: "closed" }
	| { kind: "loading"; accountId: string }
	| { kind: "not_in_view"; accountId: string }
	| { kind: "ready"; member: Membership; teams: MemberTeam[]; soleAdmin: boolean }
	| { kind: "unavailable"; accountId: string };

export type MembershipFailure =
	| { kind: "last_admin"; name: string; intent: "demote" | "remove" }
	| { kind: "self_role" }
	| { kind: "directory_managed"; name: string }
	| { kind: "forbidden" }
	| { kind: "unavailable" };

type ChangeRoleResponses = operations["changeWorkspaceMemberRole"]["responses"];
type RemoveResponses = operations["removeWorkspaceMember"]["responses"];

export type ChangeMemberRoleProblem =
	ChangeRoleResponses[401 | 403 | 404 | 409 | 422 | 500]["content"]["application/problem+json"];

export type RemoveMemberProblem =
	RemoveResponses[401 | 403 | 404 | 409 | 422 | 500]["content"]["application/problem+json"];

export function listingFor(page: MemberPage | undefined, query: string): MemberListing {
	if (!page) return { kind: "unavailable" };

	if (page.members.length > 0) {
		return { kind: "results", members: page.members, nextCursor: page.nextCursor };
	}

	return query ? { kind: "no_matches", query } : { kind: "empty" };
}

export function removalFor(
	accountId: string,
	preview: MemberRemovalPreview | undefined,
	status: number
): MemberRemoval {
	if (preview) {
		return {
			kind: "ready",
			member: preview.member,
			teams: preview.teams,
			soleAdmin: preview.soleAdmin,
		};
	}

	return status === 404 ? { kind: "not_in_view", accountId } : { kind: "unavailable", accountId };
}

export type FoundMember =
	| { kind: "member"; member: Membership }
	| { kind: "nobody" }
	| { kind: "unavailable" };

export type MemberRows = { members: Membership[]; elsewhere: Membership | null };

export function withMember(
	rows: MemberRows,
	accountId: string,
	change: (member: Membership) => Membership
): MemberRows {
	const changed = (member: Membership) =>
		member.accountId === accountId ? change(member) : member;

	return {
		members: rows.members.map(changed),
		elsewhere: rows.elsewhere && changed(rows.elsewhere),
	};
}

export function withoutMember(rows: MemberRows, accountId: string): MemberRows {
	return {
		members: rows.members.filter((member) => member.accountId !== accountId),
		elsewhere: rows.elsewhere?.accountId === accountId ? null : rows.elsewhere,
	};
}

export function membersOf(listing: MemberListing): Membership[] {
	return listing.kind === "results" ? listing.members : [];
}

export function roleOf(members: Membership[], accountId: string): MembershipRole | null {
	return members.find((member) => member.accountId === accountId)?.role ?? null;
}

export function managesTeams(members: Membership[], accountId: string): boolean {
	return roleOf(members, accountId) === "admin";
}

export function memberName(
	member: Pick<Membership, "accountId" | "displayName" | "email">
): string {
	return member.displayName || member.email || member.accountId;
}

export type PersonDetail = {
	accountId: string;
	name: string;
	standing: string;
	email?: string;
};

export function personDetail(member: Membership): PersonDetail | null {
	const name = member.displayName || member.email;

	if (!name) return null;

	return {
		accountId: member.accountId,
		name,
		standing: member.kind === "agent" ? "Agent" : roleLabels[member.role],
		email: member.displayName ? member.email : undefined,
	};
}

export function isDeactivated(member: Membership): boolean {
	return Boolean(member.deactivatedAt);
}

export function isDirectoryManaged(member: Membership): boolean {
	return member.source === "directory";
}


export function authMethodLabel(method: MemberAuthMethod | undefined): string | null {
	if (!method) return null;

	return method === "sso" ? "Single sign-on" : "Password";
}

export function roleFailureFor(
	problem: ChangeMemberRoleProblem | undefined,
	member: Membership
): MembershipFailure {
	if (problem?.status === 403) return { kind: "forbidden" };

	if (problem && "code" in problem) {
		if (problem.code === "self_role_change") return { kind: "self_role" };
		if (problem.code === "directory_managed") {
			return { kind: "directory_managed", name: memberName(member) };
		}
		if (problem.code === "last_admin") {
			return { kind: "last_admin", name: memberName(member), intent: "demote" };
		}
	}

	return { kind: "unavailable" };
}

export function removalFailureFor(
	problem: RemoveMemberProblem | undefined,
	member: Membership
): MembershipFailure {
	if (problem?.status === 403) return { kind: "forbidden" };

	if (problem && "code" in problem) {
		if (problem.code === "directory_managed") {
			return { kind: "directory_managed", name: memberName(member) };
		}
		if (problem.code === "last_admin") {
			return { kind: "last_admin", name: memberName(member), intent: "remove" };
		}
	}

	return { kind: "unavailable" };
}

export function membershipFailureTitle(failure: MembershipFailure): string {
	switch (failure.kind) {
		case "last_admin":
			return `${failure.name} is the only admin`;
		case "self_role":
			return "You cannot change your own role";
		case "directory_managed":
			return `${failure.name} is managed by your directory`;
		case "forbidden":
			return "Only admins can manage members";
		default:
			return "Couldn’t update workspace membership";
	}
}

export function membershipFailureMessage(failure: MembershipFailure): string {
	switch (failure.kind) {
		case "last_admin":
			return failure.intent === "demote"
				? "A workspace always needs one administrator. Make someone else an admin first, then change this."
				: "A workspace always needs one administrator. Make someone else an admin first, then remove this one.";
		case "self_role":
			return "Ask another admin to change it for you.";
		case "directory_managed":
			return "Roles and membership for this account come from your identity provider. Change them there — Norn follows what the directory says.";
		case "forbidden":
			return "Ask a workspace administrator to make this change.";
		default:
			return retryLine;
	}
}

export function membershipFailureLine(failure: MembershipFailure): string {
	return `${membershipFailureTitle(failure)}. ${membershipFailureMessage(failure)}`;
}

export function roleMessage(code: string): string {
	switch (code) {
		case "required":
			return "Choose a role.";
		case "unsupported_value":
			return "That is not a role.";
		default:
			return "That role cannot be used.";
	}
}
