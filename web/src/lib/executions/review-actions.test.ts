import { flushSync, mount, unmount } from "svelte";
import { describe, expect, it, vi } from "vitest";
import { Drafts } from "#lib/drafts.svelte.js";
import ReviewThread from "./review-thread.svelte";
import type { ReviewComment } from "./review";

vi.hoisted(() => {
	vi.stubGlobal("matchMedia", () => ({
		matches: false,
		addEventListener: () => {},
		removeEventListener: () => {},
	}));
});

const root: ReviewComment = {
	id: "00000000-0000-4000-8000-000000000001",
	executionId: "RUN-1",
	pending: false,
	repository: "northwind/billing",
	path: "ledger.go",
	side: "new",
	line: 12,
	headSha: "abc",
	outdated: false,
	revision: 1,
	body: "Rename this.",
	authorName: "Rae Okafor",
	authorKind: "person",
	mine: true,
	createdAt: "2026-12-23T09:00:00Z",
};

function opened(answers: Partial<Record<"onreply" | "onresolve", () => Promise<string | null>>>) {
	const target = document.createElement("div");

	document.body.append(target);

	const held = mount(ReviewThread, {
		target,
		props: {
			thread: { root, replies: [] },
			drafts: new Drafts(),
			timezone: "UTC",
			open: true,
			onreply: answers.onreply ?? (async () => null),
			onedit: async () => null,
			ondelete: async () => null,
			onresolve: answers.onresolve ?? (async () => null),
		},
	});

	flushSync();

	return { target, close: () => (unmount(held), target.remove()) };
}

function button(target: HTMLElement, name: string): HTMLButtonElement {
	const found = [...target.querySelectorAll("button")].find((one) => one.textContent?.trim() === name);

	if (!found) throw new Error(`no button named ${name}`);

	return found;
}

function press(target: HTMLElement, name: string) {
	button(target, name).click();
	flushSync();
}

async function settled() {
	await new Promise((wake) => setTimeout(wake, 0));

	flushSync();
}

function write(target: HTMLElement, words: string) {
	const field = target.querySelector("textarea")!;

	field.value = words;
	field.dispatchEvent(new Event("input", { bubbles: true }));
	flushSync();
}

describe("a review thread", () => {
	it("keeps a refused reply where it was written, with the reason beside it", async () => {
		const { target, close } = opened({ onreply: async () => "These changes moved on." });

		press(target, "Reply");
		write(target, "Still reads oddly.");
		press(target, "Reply now");
		await settled();

		expect(target.querySelector("textarea")?.value).toBe("Still reads oddly.");
		expect(target.querySelector("[role=alert]")?.textContent).toBe("These changes moved on.");
		close();
	});

	it("marks only the button that was pressed as busy", async () => {
		let answer: (line: string | null) => void = () => {};
		const { target, close } = opened({ onreply: () => new Promise((settle) => (answer = settle)) });

		press(target, "Reply");
		write(target, "Agreed.");
		press(target, "Reply now");

		expect(button(target, "Reply now").getAttribute("aria-busy")).toBe("true");
		expect(button(target, "Add to review").getAttribute("aria-busy")).toBe(null);

		answer(null);
		await settled();
		expect(target.querySelector("textarea")).toBe(null);
		close();
	});

	it("says in the thread why it could not be resolved", async () => {
		const { target, close } = opened({ onresolve: async () => "Only the assignee can." });

		press(target, "Resolve");
		await settled();

		expect(target.querySelector("[role=alert]")?.textContent).toBe("Only the assignee can.");
		close();
	});
});
