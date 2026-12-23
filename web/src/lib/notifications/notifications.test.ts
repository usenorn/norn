import { describe, expect, it } from "vitest";
import {
	listingOver,
	snoozeChoices,
	withThread,
	withoutThread,
	type Notification,
} from "./notifications";

function thread(subjectId: string, lastEventAt: string): Notification {
	return { subjectKind: "issue", subjectId, lastEventAt, unreadCount: 1 } as Notification;
}

describe("snoozeChoices", () => {
	it("counts days on the workspace clock rather than in fixed hours", () => {
		const choices = snoozeChoices("2026-12-23T03:00:00Z", "America/New_York");

		expect(choices.map((choice) => choice.until)).toEqual([
			"2026-12-23T04:00:00.000Z",
			"2026-12-23T14:00:00.000Z",
			"2026-12-28T14:00:00.000Z",
		]);
	});

	it("offers later today only while there is a later today", () => {
		const labels = (now: string) => snoozeChoices(now, "UTC").map((choice) => choice.label);

		expect(labels("2026-12-23T10:00:00Z")).toContain("Until later today");
		expect(labels("2026-12-23T17:30:00Z")).not.toContain("Until later today");
	});

	it("means the coming Monday by next week, even on a Monday", () => {
		const last = snoozeChoices("2026-12-28T10:00:00Z", "UTC").at(-1);

		expect(last?.until).toBe("2027-01-04T09:00:00.000Z");
	});
});

describe("an inbox under changes nobody has confirmed yet", () => {
	const older = thread("older", "2026-12-01T09:00:00Z");
	const newer = thread("newer", "2026-12-02T09:00:00Z");

	it("puts a returned thread back where its time belongs", () => {
		expect(withThread(withoutThread([newer, older], "issue:newer"), newer)).toEqual([newer, older]);
	});

	it("is caught up once the last unread thread leaves, unless more are waiting to load", () => {
		const loaded = { kind: "ready", notifications: [newer] } as const;

		expect(listingOver({ ...loaded, notifications: [newer] }, [], undefined, "unread").kind).toBe("caught_up");
		expect(listingOver({ ...loaded, notifications: [newer] }, [], "next", "unread").kind).toBe("ready");
	});
});
