import { describe, expect, it } from "vitest";
import type { ExecutionEvent } from "./executions.js";
import { timelineView } from "./timeline.js";

function events(from: number, to: number): ExecutionEvent[] {
	return Array.from(
		{ length: to - from + 1 },
		(_, index) => ({ id: `event-${from + index}`, sequence: from + index }) as ExecutionEvent
	);
}

const sequences = (held: ExecutionEvent[]) => held.map((event) => event.sequence);

describe("reading on through a run's timeline", () => {
	it("continues after the last event read, not after the newest one pushed", () => {
		const view = timelineView(events(1, 50), null, events(120, 121));

		expect(view.cursor).toBe(50);
		expect(view.more).toBe(true);
		expect(sequences(view.read)).toEqual(sequences(events(1, 50)));
		expect(sequences(view.newest)).toEqual([120, 121]);
	});

	it("joins the newest events once everything before them has been read", () => {
		const view = timelineView(
			events(1, 50),
			{ events: events(51, 119), more: false },
			events(118, 121)
		);

		expect(sequences(view.read)).toEqual(sequences(events(1, 121)));
		expect(view.newest).toEqual([]);
		expect(view.cursor).toBe(119);
	});

	it("keeps what was read when the first page is read again", () => {
		const further = { events: events(51, 150), more: true };

		expect(timelineView(events(1, 50), further, []).cursor).toBe(150);
		expect(timelineView(events(1, 50), further, []).read).toHaveLength(150);
	});

	it("follows a short run without offering more", () => {
		const view = timelineView(events(1, 3), null, events(4, 5));

		expect(sequences(view.read)).toEqual([1, 2, 3, 4, 5]);
		expect(view.more).toBe(false);
	});
});
