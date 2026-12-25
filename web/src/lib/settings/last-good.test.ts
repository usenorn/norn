import { expect, test } from "vitest";
import { LastGood } from "./last-good";

type View = { kind: "unavailable" } | { kind: "list"; rows: string[]; log: string[] | null };

const list = (rows: string[], log: string[] | null = []): View => ({ kind: "list", rows, log });

test("a failed read keeps what the last good one showed and says it was missed", () => {
	const good = new LastGood<View>();
	const first = list(["a"]);

	expect(good.read("w", first)).toEqual({ view: first, missed: false });

	const missed = good.read("w", { kind: "unavailable" });

	expect(missed.view).toBe(first);
	expect(missed.missed).toBe(true);
	expect(good.read("w", list(["b"]))).toEqual({ view: list(["b"]), missed: false });
});

test("a failed first read, or one for something else, is shown as failed", () => {
	const good = new LastGood<View>();

	expect(good.read("w", { kind: "unavailable" }).view.kind).toBe("unavailable");

	good.read("w", list(["a"]));

	expect(good.read("other", { kind: "unavailable" })).toEqual({
		view: { kind: "unavailable" },
		missed: false,
	});
});

test("a read that lost one part borrows only that part", () => {
	const good = new LastGood<View>((view, last) =>
		view.kind === "list" && last.kind === "list" && view.log === null
			? { ...view, log: last.log }
			: view
	);

	good.read("w", list(["a"], ["sent"]));

	expect(good.read("w", list(["b"], null))).toEqual({ view: list(["b"], ["sent"]), missed: true });
});
