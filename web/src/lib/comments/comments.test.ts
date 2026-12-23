import { describe, expect, it } from "vitest";
import { findComment, threadWith, withReaction, type IssueComment } from "./comments.js";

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

describe("reacting", () => {
	it("adds one person once, and forgets a reaction nobody holds", () => {
		const once = withReaction(withReaction(comment("a"), "up", "me", true), "up", "me", true);

		expect(once.reactions).toEqual([{ reaction: "up", accountIds: ["me"] }]);
		expect(withReaction(once, "up", "me", false).reactions).toEqual([]);
	});
});
