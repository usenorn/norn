import { retryLine, unknownLine } from "#lib/api/attempt.js";
import type { components } from "#lib/api/dashboard.gen.js";
import { calendarDate, clockHour, instantAt, shiftDays } from "#lib/time.js";
import { teamSettingsPath } from "#lib/team/teams.js";

export type Notification = components["schemas"]["Notification"];
export type NotificationPage = components["schemas"]["NotificationPage"];
export type NotificationKind = components["schemas"]["NotificationKind"];
export type NotificationReason = components["schemas"]["NotificationReason"];
export type NotificationSubjectKind = components["schemas"]["NotificationSubjectKind"];
export type NotificationActorKind = components["schemas"]["NotificationActorKind"];
export type NotificationChannels = components["schemas"]["NotificationChannels"];
export type NotificationPreferences = components["schemas"]["NotificationPreferences"];
export type NotificationSettings = components["schemas"]["NotificationSettings"];
export type FollowState = components["schemas"]["FollowState"];

export type InboxListing =
	| { kind: "loading" }
	| { kind: "empty" }
	| { kind: "caught_up" }
	| { kind: "ready"; notifications: Notification[]; nextCursor?: string }
	| { kind: "unavailable" };

export type TeamNotificationSetting =
	| { kind: "loading" }
	| { kind: "ready"; settings: NotificationSettings }
	| { kind: "unavailable" };

export type InboxFilter = "unread" | "all";

export type NotificationFailure =
	| { kind: "snooze_past" }
	| { kind: "gone" }
	| { kind: "forbidden" }
	| { kind: "uncertain" }
	| { kind: "unavailable" };

const failureMessages: Record<NotificationFailure["kind"], string> = {
	snooze_past: "Pick a time that has not already passed.",
	gone: "That has already left your inbox.",
	forbidden: "You cannot change this.",
	uncertain: unknownLine,
	unavailable: retryLine,
};

export function notificationFailureMessage(failure: NotificationFailure): string {
	return failureMessages[failure.kind];
}

export function readNotificationFailure(problem: unknown): NotificationFailure {
	if (typeof problem !== "object" || problem === null || !("status" in problem)) {
		return { kind: "unavailable" };
	}

	const status = (problem as { status?: number }).status;

	if (status === 404) return { kind: "gone" };
	if (status === 403) return { kind: "forbidden" };
	if (status === 422) return { kind: "snooze_past" };

	return { kind: "unavailable" };
}

export function listingFor(page: NotificationPage | undefined, filter: InboxFilter): InboxListing {
	if (!page) return { kind: "unavailable" };

	if (page.notifications.length === 0) {
		return filter === "unread" && page.unread === 0 ? { kind: "caught_up" } : { kind: "empty" };
	}

	return {
		kind: "ready",
		notifications: page.notifications,
		nextCursor: page.nextCursor,
	};
}

export function threadKey(notification: Notification): string {
	return `${notification.subjectKind}:${notification.subjectId}`;
}

export function readThread(notifications: Notification[], key: string): Notification[] {
	return notifications.map((notification) =>
		threadKey(notification) === key ? { ...notification, unreadCount: 0 } : notification
	);
}

export function withoutThread(notifications: Notification[], key: string): Notification[] {
	return notifications.filter((notification) => threadKey(notification) !== key);
}

export function withThread(
	notifications: Notification[],
	returned: Notification
): Notification[] {
	return [...withoutThread(notifications, threadKey(returned)), returned].sort((first, second) =>
		second.lastEventAt.localeCompare(first.lastEventAt)
	);
}

export function listingOver(
	loaded: InboxListing,
	notifications: Notification[],
	nextCursor: string | undefined,
	filter: InboxFilter
): InboxListing {
	if (loaded.kind === "loading" || loaded.kind === "unavailable") return loaded;
	if (notifications.length > 0 || nextCursor) return { kind: "ready", notifications, nextCursor };
	if (loaded.kind !== "ready") return loaded;

	return filter === "unread" ? { kind: "caught_up" } : { kind: "empty" };
}

export type SnoozeChoice = { label: string; until: string };

const morningHour = 9;
const eveningHour = 18;
const hourMs = 3_600_000;

export function snoozeChoices(now: string, timezone: string): SnoozeChoice[] {
	const today = calendarDate(now, timezone);
	const weekday = new Date(`${today}T00:00:00Z`).getUTCDay();
	const untilMonday = (8 - weekday) % 7 || 7;

	return [
		{ label: "For an hour", until: new Date(Date.parse(now) + hourMs).toISOString() },
		...(clockHour(now, timezone) < eveningHour - 1
			? [{ label: "Until later today", until: instantAt(today, eveningHour, timezone) }]
			: []),
		{ label: "Until tomorrow", until: instantAt(shiftDays(today, 1), morningHour, timezone) },
		{ label: "Until next week", until: instantAt(shiftDays(today, untilMonday), morningHour, timezone) },
	];
}

export const reasonLabels: Record<NotificationReason, string> = {
	mentioned: "Mentioned you",
	approval: "Waiting on you",
	assigned: "Assigned to you",
	membership: "Added you",
	following: "Following",
};

export const actorKindLabels: Record<NotificationActorKind, string> = {
	user: "A person did this",
	token: "An integration did this",
	agent: "An agent did this",
	system: "Norn did this",
};

const kindVerbs: Record<NotificationKind, string> = {
	assigned: "assigned this to you",
	mentioned: "mentioned you",
	commented: "commented",
	state_changed: "changed the state",
	membership: "added you",
	approval_waiting: "is waiting for you to approve what it proposed",
	decision_waiting: "is waiting for your decision",
	memory_proposed: "proposed a memory for you to review",
	memory_evidence_changed: "found that a source behind your memory changed",
};

export function summary(notification: Notification): string {
	const verb =
		notification.reason === "mentioned" ? kindVerbs.mentioned : kindVerbs[notification.kind];
	const actor = notification.actorName ?? (notification.actorKind === "system" ? "Norn" : "Someone");

	if (notification.unreadCount > 1) {
		return `${actor} ${verb} and ${notification.unreadCount - 1} more`;
	}

	return `${actor} ${verb}`;
}

export function subjectPath(workspace: string, notification: Notification): string | null {
	if (notification.kind === "approval_waiting") {
		return `/${workspace}/agents/approvals`;
	}

	if (notification.kind === "decision_waiting") {
		return `/${workspace}/reviews`;
	}

	if (notification.subjectKind === "project") {
		return notification.projectSlug ? `/${workspace}/projects/${notification.projectSlug}` : null;
	}

	if (notification.subjectKind === "team") {
		return notification.teamKey ? teamSettingsPath(workspace, notification.teamKey) : null;
	}

	if (notification.subjectKind === "memory") {
		return `/${workspace}/memories/${notification.subjectId}`;
	}

	return `/${workspace}/issues/${notification.reference ?? notification.subjectId}`;
}

export type PreferenceRow = {
	key: keyof Omit<NotificationPreferences, "agents">;
	label: string;
	description: string;
};

export const preferenceRows: PreferenceRow[] = [
	{
		key: "assigned",
		label: "Assigned to you",
		description: "Someone put an issue in your hands.",
	},
	{
		key: "mentioned",
		label: "Mentions",
		description: "Someone wrote your name in a comment.",
	},
	{
		key: "commented",
		label: "Comments",
		description: "Someone replied on something you follow.",
	},
	{
		key: "stateChanged",
		label: "State changes",
		description: "Something you follow moved, or changed team.",
	},
	{
		key: "membership",
		label: "Added to a project or team",
		description: "Someone brought you into a group.",
	},
	{
		key: "approvals",
		label: "Waiting on you",
		description: "An agent has stopped and cannot carry on until you approve what it proposed.",
	},
];

export function defaultPreferences(): NotificationPreferences {
	return {
		assigned: { inbox: true, email: true },
		mentioned: { inbox: true, email: true },
		commented: { inbox: true, email: false },
		stateChanged: { inbox: true, email: false },
		membership: { inbox: true, email: false },
		approvals: { inbox: true, email: true },
		agents: { inbox: true, email: true },
	};
}
