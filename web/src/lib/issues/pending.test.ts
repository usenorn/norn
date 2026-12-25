import { describe, expect, it } from "vitest";
import { bulkFields, lastPerIssue, perIssue } from "./pending.js";

describe("changes waiting on the server", () => {
	it("count once per issue however many are waiting", () => {
		expect(
			perIssue([
				{ issueId: "a", fields: { priority: "low" } },
				{ issueId: "b", fields: { priority: "high" } },
				{ issueId: "a", fields: { priority: "urgent", dueOn: "2026-01-01" } },
			])
		).toEqual([
			{ issueId: "a", fields: { priority: "urgent", dueOn: "2026-01-01" } },
			{ issueId: "b", fields: { priority: "high" } },
		]);
	});

	it("leave a card where it was dropped last", () => {
		expect(
			lastPerIssue([
				{ issueId: "a", key: "todo" },
				{ issueId: "b", key: "todo" },
				{ issueId: "a", key: "done" },
			])
		).toEqual([
			{ issueId: "b", key: "todo" },
			{ issueId: "a", key: "done" },
		]);
	});

	it("show a bulk change only where its result is already known", () => {
		expect(bulkFields({ priority: "low" }, [])).toEqual({ priority: "low" });
		expect(bulkFields({ clearAssignee: true }, [])).toEqual({
			assigneeAccountId: undefined,
			assigneeName: undefined,
		});
		expect(bulkFields({ status: "archived" }, [])).toBeNull();
	});
});
