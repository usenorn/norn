import { describe, expect, it } from "vitest";
import { aheadOf, findComment, holdsReaction, threadWith, withReaction, type IssueComment } from "./comments.js";

const comment = (id: string, fields: Partial<IssueComment> = {}) =>
	({ id, body: id, reactions: [], replies: [], mentions: [], ...fields }) as unknown as IssueComment;
const ids = (thread: ReturnType<typeof threadWith>) =>
	thread.kind === "ready" ? thread.comments.map((held) => held.id) : thread.kind;

describe("a discussion assembled from what has been heard", () => {
	it("files a reply under the comment it answers, once", () => {
		const page = { kind: "ready" as const, comments: [comment("a")] };
		const reply = comment("r", { parentCommentId: "a" });
		const thread = threadWith(page, null, [reply, reply]);

		expect(ids(thread)).toEqual(["a"]);
		expect(thread.kind === "ready" && thread.comments[0].replies.map((held) => held.id)).toEqual(["r"]);
	});

	it("keeps earlier pages through a reload, and prefers the reloaded copy", () => {
		const page = { kind: "ready" as const, comments: [comment("b", { body: "new" })], nextCursor: "1" };
		const earlier = { comments: [comment("b", { body: "old" }), comment("a")], nextCursor: "2" };
		const thread = threadWith(page, earlier, []);

		expect(ids(thread)).toEqual(["b", "a"]);
		expect(thread).toMatchObject({ nextCursor: "2", comments: [{ body: "new" }, {}] });
	});

	it("opens an empty discussion with the first comment", () => {
		expect(ids(threadWith({ kind: "empty" }, null, [comment("a")]))).toEqual(["a"]);
	});

	it("keeps the replies of a comment whose answer came back without them", () => {
		const page = { kind: "ready" as const, comments: [comment("a", { replies: [comment("r")] })] };
		const thread = threadWith(page, null, [comment("a", { body: "edited" })]);

		expect(thread.kind === "ready" && findComment(thread.comments, "r")).toBeTruthy();
	});
});

describe("a reload that was read before a comment was posted", () => {
	it("keeps the comment it does not list, and drops the copies it does", () => {
		const page = { kind: "ready" as const, comments: [comment("a", { replies: [comment("r")] })] };

		expect(aheadOf(page, [comment("a"), comment("r"), comment("new")]).map((held) => held.id)).toEqual([
			"new",
		]);
		expect(aheadOf({ kind: "empty" }, [comment("new")])).toHaveLength(1);
	});

	it("never brings a deleted comment back", () => {
		const standing = comment("a", { deleted: false, editedAt: "2026-08-01T10:00:00Z" });
		const gone = comment("a", { deleted: true });

		expect(aheadOf({ kind: "ready", comments: [gone] }, [standing])).toHaveLength(0);
		expect(aheadOf({ kind: "ready", comments: [standing] }, [gone])).toHaveLength(1);
	});

	it("keeps an edit the reload has not caught up with", () => {
		const page = { kind: "ready" as const, comments: [comment("a", { editedAt: "2026-08-01T10:00:00Z" })] };

		expect(aheadOf(page, [comment("a", { editedAt: "2026-08-01T10:05:00Z" })])).toHaveLength(1);
		expect(aheadOf(page, [comment("a", { editedAt: "2026-08-01T09:00:00Z" })])).toHaveLength(0);
	});
});

describe("reacting", () => {
	it("adds one person once, and forgets a reaction nobody holds", () => {
		const once = withReaction(withReaction(comment("a"), "up", "me", true), "up", "me", true);

		expect(once.reactions).toEqual([{ reaction: "up", accountIds: ["me"] }]);
		expect(withReaction(once, "up", "me", false).reactions).toEqual([]);
		expect(holdsReaction(once, "up", "me")).toBe(true);
		expect(holdsReaction(once, "up", "someone")).toBe(false);
	});
});
