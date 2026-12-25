import { describe, expect, it } from "vitest";
import { emptyDocument, plainDocument } from "#lib/editor/document.js";
import { commentSlot, CommentDrafts, replySlot, rewriteSlot } from "./comment-drafts.svelte.js";

describe("what somebody has typed into a discussion", () => {
	it("keeps each composer apart, and the text of a reply that was closed by opening another", () => {
		const drafts = new CommentDrafts();

		drafts.write(commentSlot, plainDocument("main"), emptyDocument);
		drafts.replyingTo = "a";
		drafts.write(replySlot("a"), plainDocument("to a"), emptyDocument);
		drafts.replyingTo = "b";

		expect(drafts.of(commentSlot, emptyDocument)).toEqual(plainDocument("main"));
		expect(drafts.of(replySlot("a"), emptyDocument)).toEqual(plainDocument("to a"));
		expect(drafts.of(replySlot("b"), emptyDocument)).toEqual(emptyDocument);
	});

	it("counts nothing as unsent once the text is back where it started", () => {
		const drafts = new CommentDrafts();
		const before = plainDocument("before");

		drafts.write(rewriteSlot("a"), plainDocument("after"), before);
		expect(drafts.unsent).toBe(true);

		drafts.write(rewriteSlot("a"), before, before);
		drafts.write(commentSlot, plainDocument("  "), emptyDocument);
		expect(drafts.unsent).toBe(false);
	});

	it("drops a cancelled reply together with its refusal", () => {
		const drafts = new CommentDrafts();

		drafts.replyingTo = "a";
		drafts.write(replySlot("a"), plainDocument("no"), emptyDocument);
		drafts.refuse(replySlot("a"), "Refused");
		drafts.closeReply("a");

		expect(drafts.replyingTo).toBe("");
		expect(drafts.refusal(replySlot("a"))).toBeNull();
		expect(drafts.unsent).toBe(false);
	});
});
