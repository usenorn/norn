import { beforeEach, describe, expect, it, vi } from "vitest";
import type { DescribedIssue } from "./issues.js";
import { forget } from "./versions.js";

const dismissToast = vi.hoisted(() => vi.fn());

vi.mock("#lib/toast/toasts.js", () => ({ dismissToast }));

const { IssueEdits } = await import("./issue-edits.svelte.js");
const { offerUndo } = await import("./undo.js");

const read = {
	id: "one",
	reference: "BIL-1",
	version: 3,
	priority: "none",
	estimate: undefined,
} as DescribedIssue;

type Asked = { expectedVersion: number; settle: (result: object) => void };

function harness(onanswer?: (issue: DescribedIssue) => void) {
	const asked: Asked[] = [];
	const edits = new IssueEdits(
		(_, body) =>
			new Promise((settle) => asked.push({ expectedVersion: body.expectedVersion, settle })),
		onanswer
	);

	return { asked, edits };
}

const answer = (fields: Partial<DescribedIssue>) => ({
	data: { ...read, ...fields },
	response: new Response(null, { status: 200 }),
});
const refusal = { error: { code: "issue_stale" }, response: new Response(null, { status: 409 }) };
const turn = () => new Promise((settle) => setTimeout(settle));

describe("editing an open issue", () => {
	beforeEach(() => forget());

	it("shows a change before the server has answered", () => {
		const { edits } = harness();

		void edits.change(read, { priority: "high" }, { priority: "high" });

		expect(edits.over(read).priority).toBe("high");
	});

	it("sends a second change against the version the first one produced", async () => {
		const { asked, edits } = harness();

		void edits.change(read, { priority: "high" }, { priority: "high" });
		void edits.change(read, { estimate: 5 }, { estimate: 5 });
		await turn();
		expect(asked).toHaveLength(1);

		asked[0].settle(answer({ priority: "high", version: 4 }));
		await turn();

		expect(asked.map((sent) => sent.expectedVersion)).toEqual([3, 4]);
		expect(edits.over(read)).toMatchObject({ priority: "high", estimate: 5 });
	});

	it("takes back only the change that was refused", async () => {
		const { asked, edits } = harness();

		const refused = edits.change(read, { priority: "high" }, { priority: "high" });
		void edits.change(read, { estimate: 5 }, { estimate: 5 });
		await turn();
		asked[0].settle(refusal);

		expect((await refused).kind).toBe("refused");
		expect(edits.over(read)).toMatchObject({ priority: "none", estimate: 5 });
	});

	it("gives way to a newer reading of the issue", async () => {
		const { asked, edits } = harness();

		const changed = edits.change(read, { priority: "high" }, { priority: "high" });
		await turn();
		asked[0].settle(answer({ priority: "high", version: 4 }));
		await changed;

		expect(edits.over(read).priority).toBe("high");
		expect(edits.over({ ...read, version: 5, priority: "low" }).priority).toBe("low");
	});

	it("never carries a change onto another issue", () => {
		const { edits } = harness();

		void edits.change(read, { priority: "high" }, { priority: "high" });

		expect(edits.over({ ...read, id: "two" }).priority).toBe("none");
	});

	it("reports each answer before the next change is sent", async () => {
		const heard: number[] = [];
		const { asked, edits } = harness((issue) => heard.push(issue.version));

		void edits.change(read, { priority: "high" }, {}, () => heard.at(-1) ?? 3);
		void edits.change(read, { estimate: 5 }, {}, () => heard.at(-1) ?? 3);
		await turn();
		asked[0].settle(answer({ version: 4 }));
		await turn();

		expect(asked[1].expectedVersion).toBe(4);
	});
});

describe("an Undo offered before a newer change", () => {
	it("is withdrawn, so it cannot put the older value back", async () => {
		const edits = new IssueEdits(async () => ({ data: read, response: new Response() }));

		offerUndo(read.id, ["priority"], 7);
		await edits.change(read, { priority: "high" }, { priority: "high" });

		expect(dismissToast).toHaveBeenCalledWith(7);
	});
});
