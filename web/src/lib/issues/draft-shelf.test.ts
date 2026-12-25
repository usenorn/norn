import { beforeEach, describe, expect, it, vi } from "vitest";
import { plainDocument } from "#lib/editor/document.js";
import type { IssueDraft } from "./drafts";
import { draftFiles, DraftShelf, Writing } from "./draft-shelf.svelte";
import { pendingFrom } from "./new-issue-attachments";

const { put, drop } = vi.hoisted(() => ({ put: vi.fn(), drop: vi.fn() }));

vi.mock("#lib/api/index.js", () => ({ api: { PUT: put, DELETE: drop } }));

let sequence = 0;

function shelfOf(): DraftShelf {
	return new DraftShelf(() => "here");
}

const picture = () => pendingFrom([new File(["x"], "plan.png")], () => "one");

describe("an unfinished issue", () => {
	beforeEach(() => {
		put.mockReset();
		drop.mockReset();
		put.mockImplementation((_, { params, body }) =>
			Promise.resolve({
				data: {
					id: body.draftId ?? `draft-${++sequence}`,
					workspaceId: params.path.workspaceId,
					title: body.title,
					description: body.description,
					descriptionDoc: body.descriptionDoc,
					priority: "none",
					parentIssueId: body.parentIssueId,
				} as IssueDraft,
			})
		);
		drop.mockResolvedValue({});
	});

	it("keeps its attached files until it is dropped", async () => {
		const shelf = shelfOf();
		const writing = new Writing();
		const files = picture();

		await shelf.keep(writing, { title: "With a plan", description: plainDocument("") }, { files });
		expect(draftFiles(writing.id)).toEqual(files);

		await shelf.drop(writing.id);
		expect(draftFiles(writing.id)).toEqual([]);
	});

	it("comes back whole after being thrown away", async () => {
		const shelf = shelfOf();
		const files = picture();

		await shelf.keep(
			new Writing(),
			{ title: "Thrown", description: plainDocument("body"), parentIssueId: "parent" },
			{ files }
		);

		const [draft] = shelf.drafts;

		await shelf.drop(draft.id);
		expect(shelf.drafts).toEqual([]);

		expect(await shelf.restore(draft, files)).toBe(true);
		expect(shelf.drafts[0]).toMatchObject({ title: "Thrown", parentIssueId: "parent" });
		expect(shelf.drafts[0].id).not.toBe(draft.id);
		expect(shelf.drafts[0].descriptionDoc).toEqual(plainDocument("body"));
		expect(draftFiles(shelf.drafts[0].id)).toEqual(files);
	});

	it("is kept in the workspace it was written in", async () => {
		await shelfOf().keep(
			new Writing(),
			{ title: "Elsewhere", description: plainDocument("") },
			{ workspaceId: "there" }
		);

		expect(put.mock.calls[0][1].params.path.workspaceId).toBe("there");
	});
});
