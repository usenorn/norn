import { beforeEach, describe, expect, it, vi } from "vitest";
import { plainDocument } from "#lib/editor/document.js";
import type { DescribedIssue } from "./issues.js";
import { IssueWriting } from "./issue-writing.svelte.js";
import { forget } from "./versions.js";

const { failed } = vi.hoisted(() => ({ failed: vi.fn() }));

vi.mock("#lib/toast/toasts.js", () => ({ showFailure: failed }));
vi.mock("#lib/api/index.js", () => ({ api: {} }));

const issue = {
	id: "one",
	reference: "BIL-1",
	version: 3,
	title: "Before",
	descriptionDoc: plainDocument("before"),
} as DescribedIssue;

const place = { reference: "BIL-1", href: "/w/issues/BIL-1", refresh: () => Promise.resolve() };

function harness(answer: () => { status: number; error?: object }) {
	const sent: { issueId: string; version: number; keepalive: boolean }[] = [];
	const writing = new IssueWriting(
		{ accountId: "me", workspaceId: "w", issueId: issue.id },
		async (target, body, keepalive) => {
			sent.push({ issueId: target.issueId, version: body.expectedVersion, keepalive });

			const { status, error } = answer();
			const response = new Response(null, { status });

			return error
				? { error, response }
				: { data: { ...issue, version: 4, descriptionDoc: body.descriptionDoc }, response };
		}
	);

	writing.attend(place);
	writing.open("description", issue);

	return { sent, writing };
}

describe("text written on an issue that is left", () => {
	beforeEach(() => {
		forget();
		failed.mockReset();
	});

	it("is saved to the issue it was written on, before the autosave was due", async () => {
		const { sent, writing } = harness(() => ({ status: 200 }));

		writing.describe(plainDocument("after"));
		await writing.leave();

		expect(sent).toEqual([{ issueId: "one", version: 3, keepalive: false }]);
		expect(writing.editing).toBeNull();
		expect(writing.lasting).toBe(false);
	});

	it("is kept, and said to be kept, when it could not be saved", async () => {
		const { writing } = harness(() => ({ status: 403, error: { status: 403 } }));

		writing.describe(plainDocument("after"));
		await writing.leave();

		expect(writing.described).toEqual(plainDocument("after"));
		expect(writing.lasting).toBe(true);
		expect(failed).toHaveBeenCalledWith(
			"The description of BIL-1 was not saved.",
			expect.objectContaining({ href: place.href })
		);
	});

	it("keeps a title somebody was still typing", async () => {
		const { sent, writing } = harness(() => ({ status: 200 }));

		writing.open("title", issue);
		writing.title = "After";
		await writing.leave();

		expect(sent).toEqual([]);
		expect(writing.editing).toBe("title");
		expect(writing.title).toBe("After");
		expect(writing.lasting).toBe(true);
	});

	it("outlives the page when the tab is hidden", async () => {
		const { sent, writing } = harness(() => ({ status: 200 }));

		writing.describe(plainDocument("after"));
		writing.flushWhileHiding();
		await vi.waitFor(() => expect(writing.rewritten).toBe(false));

		expect(sent.map((one) => one.keepalive)).toEqual([true]);
	});

	it("stops saving over somebody else until the writer chooses", async () => {
		const { sent, writing } = harness(() => ({
			status: 409,
			error: { code: "issue_stale", conflicts: ["description"] },
		}));

		writing.describe(plainDocument("mine"));
		await writing.saver.flush();
		expect(writing.conflicted).toBe(true);

		writing.describe(plainDocument("mine again"));
		await writing.leave();
		expect(sent).toHaveLength(1);

		writing.keepMine({ ...issue, version: 9 });
		expect(writing.version).toBe(9);
		expect(writing.described).toEqual(plainDocument("mine again"));
	});
});
