import { describe, expect, it } from "vitest";
import {
	withChildState,
	withRelation,
	withoutRelation,
	type IssueSurroundings,
} from "./detail.js";

describe("what surrounds an open issue", () => {
	it("moves a sub-issue between the progress counts with its row", () => {
		const around = {
			children: [{ id: "c", state: { category: "active" } }],
			childProgress: { notStarted: 1, active: 1, complete: 0, abandoned: 0 },
		} as unknown as IssueSurroundings;
		const moved = withChildState(around, "c", {
			id: "s",
			name: "Done",
			category: "complete",
			position: 1,
		} as never);

		expect(moved.childProgress).toEqual({ notStarted: 1, active: 0, complete: 1, abandoned: 0 });
		expect(moved.children[0].state.category).toBe("complete");
	});

	it("groups a new link with its kind and drops a group left empty", () => {
		const link = { id: "r", kind: "blocks", issue: { id: "x" } } as never;
		const groups = withRelation([], link);

		expect(withRelation(groups, link)).toEqual(groups);
		expect(withoutRelation(groups, "r")).toEqual([]);
	});
});
