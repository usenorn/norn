import { describe, expect, it } from "vitest";
import { clockHour, dueLabel, dueValue, instantAt } from "./time";

const now = "2026-09-10T12:00:00Z";
const timezone = "UTC";

function open(due: string): string {
	return dueLabel(due, now, timezone, false);
}

function settled(due: string): string {
	return dueLabel(due, now, timezone, true);
}

describe("dueLabel", () => {
	it("calls a past due date overdue while the issue is still open", () => {
		expect(open("2026-09-09")).toBe("Overdue by a day");
		expect(open("2026-09-03")).toBe("Overdue · 3 Sept");
		expect(open("2025-12-24")).toBe("Overdue · 24 Dec 2025");
	});

	it("drops overdue once the issue is complete or abandoned", () => {
		expect(settled("2026-09-09")).toBe("Due yesterday");
		expect(settled("2026-09-03")).toBe("Due 3 Sept");
		expect(settled("2025-12-24")).toBe("Due 24 Dec 2025");
	});

	it("reads the same for today and later whatever the state", () => {
		for (const label of [open, settled]) {
			expect(label("2026-09-10")).toBe("Due today");
			expect(label("2026-09-11")).toBe("Due tomorrow");
			expect(label("2026-09-24")).toBe("Due 24 Sept");
		}
	});

	it("says there is no due date when none is set", () => {
		expect(dueLabel(undefined, now, timezone, false)).toBe("No due date");
		expect(dueLabel(undefined, now, timezone, true)).toBe("No due date");
	});
});

describe("dueValue", () => {
	it("drops the word due where the field is already labelled Due", () => {
		expect(dueValue("2026-09-10", now, timezone, false)).toBe("Today");
		expect(dueValue("2026-09-11", now, timezone, false)).toBe("Tomorrow");
		expect(dueValue("2026-09-24", now, timezone, false)).toBe("24 Sept");
	});

	it("keeps overdue, which says more than the date", () => {
		expect(dueValue("2026-09-03", now, timezone, false)).toBe("Overdue · 3 Sept");
		expect(dueValue(undefined, now, timezone, false)).toBe("No due date");
	});
});

describe("instantAt", () => {
	it("names the instant a wall clock shows an hour in that timezone", () => {
		expect(instantAt("2026-12-24", 9, "UTC")).toBe("2026-12-24T09:00:00.000Z");
		expect(instantAt("2026-12-24", 9, "America/New_York")).toBe("2026-12-24T14:00:00.000Z");
		expect(instantAt("2026-12-24", 9, "Asia/Kolkata")).toBe("2026-12-24T03:30:00.000Z");
	});

	it("follows the clocks across a daylight saving change", () => {
		expect(instantAt("2026-03-29", 9, "Europe/Warsaw")).toBe("2026-03-29T07:00:00.000Z");
		expect(instantAt("2026-10-25", 9, "Europe/Warsaw")).toBe("2026-10-25T08:00:00.000Z");
	});

	it("reads back as the hour it was asked for", () => {
		expect(clockHour(instantAt("2026-06-01", 18, "Australia/Sydney"), "Australia/Sydney")).toBe(18);
	});
});
