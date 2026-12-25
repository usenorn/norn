import { Pending } from "#lib/api/pending.svelte.js";
import { documentEmpty, sameDocument, type Document } from "#lib/editor/document.js";

export const commentSlot = "comment";

export function replySlot(commentId: string): string {
	return `reply:${commentId}`;
}

export function rewriteSlot(commentId: string): string {
	return `rewrite:${commentId}`;
}

export class CommentDrafts {
	replyingTo = $state("");
	rewriting = $state("");
	readonly sending = new Pending();

	#written = $state.raw<Record<string, Document>>({});
	#refusals = $state.raw<Record<string, string>>({});

	get unsent(): boolean {
		return this.sending.any || Object.keys(this.#written).length > 0;
	}

	of(slot: string, base: Document): Document {
		return this.#written[slot] ?? base;
	}

	write(slot: string, written: Document, base: Document) {
		if (sameDocument(written, base) || (documentEmpty(written) && documentEmpty(base))) {
			this.#written = without(this.#written, slot);
		} else {
			this.#written = { ...this.#written, [slot]: written };
		}
	}

	refusal(slot: string): string | null {
		return this.#refusals[slot] ?? null;
	}

	refuse(slot: string, line: string | null) {
		this.#refusals = line ? { ...this.#refusals, [slot]: line } : without(this.#refusals, slot);
	}

	drop(slot: string) {
		this.#written = without(this.#written, slot);
		this.#refusals = without(this.#refusals, slot);
	}

	closeReply(commentId: string) {
		this.drop(replySlot(commentId));
		if (this.replyingTo === commentId) this.replyingTo = "";
	}

	closeRewrite(commentId: string) {
		this.drop(rewriteSlot(commentId));
		if (this.rewriting === commentId) this.rewriting = "";
	}
}

function without<T>(held: Record<string, T>, slot: string): Record<string, T> {
	return Object.fromEntries(Object.entries(held).filter(([name]) => name !== slot));
}
