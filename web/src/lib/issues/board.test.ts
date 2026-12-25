import { describe, expect, it } from "vitest";
import { columnsFor } from "./board";
import type { Issue } from "./issues";

const issue = (id: string, stateId: string) =>
	({ id, reference: id, title: id, priority: "none", state: { id: stateId, name: stateId } }) as Issue;

describe("columns of a list that is not grouped", () => {
	it("are one group, however many statuses the total was counted over", () => {
		const columns = columnsFor(
			{
				issues: [issue("a", "todo"), issue("b", "done")],
				tallies: [
					{ key: "todo", issues: 1 },
					{ key: "done", issues: 1 },
				],
				nextCursor: undefined,
			},
			"none",
			{ states: [], members: [], projects: [], tab: "all", backlogStateIds: [] },
			{}
		);

		expect(columns).toHaveLength(1);
		expect(columns[0]).toMatchObject({ key: "all", total: 2, load: { kind: "complete" } });
	});
});

describe("a person missing from the shared member list", () => {
	it("still heads their column by name", () => {
		const columns = columnsFor(
			{
				issues: [{ ...issue("a", "todo"), assigneeAccountId: "far", assigneeName: "Ines Duarte" }],
				tallies: [{ key: "far", issues: 1 }],
				nextCursor: undefined,
			},
			"assignee",
			{ states: [], members: [], projects: [], tab: "all", backlogStateIds: [] },
			{}
		);

		expect(columns).toMatchObject([
			{ key: "far", name: "Ines Duarte", mark: { kind: "assignee", name: "Ines Duarte" } },
		]);
	});
});
