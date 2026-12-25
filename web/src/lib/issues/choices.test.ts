import { describe, expect, it } from "vitest";
import { choiceOptions, choicesOf } from "./choices";

const option = (entry: { id: string }) => ({ value: entry.id, label: entry.id });

describe("choices", () => {
	it("keeps a list that failed to refresh rather than dropping it", () => {
		expect(choicesOf({ current: [{ id: "a" }], error: new Error("offline") })).toEqual({
			kind: "ready",
			entries: [{ id: "a" }],
		});
	});

	it("tells a list still on its way from one that failed", () => {
		expect(choicesOf(null).kind).toBe("loading");
		expect(choicesOf({ current: undefined, error: new Error("offline") }).kind).toBe("unavailable");
	});

	it("shows what is chosen while the rest of the list arrives, with nothing false to pick", () => {
		const held = { value: "a", label: "a", checked: true };
		const shown = choiceOptions({ kind: "loading" }, held, option);

		expect(shown[0]).toEqual(held);
		expect(shown[1].disabled).toBe(true);
		expect(choiceOptions({ kind: "ready", entries: [{ id: "b" }] }, held, option)).toEqual([
			{ value: "b", label: "b" },
		]);
	});
});
