import { flushSync, mount, unmount } from "svelte";
import { beforeAll, describe, expect, it, vi } from "vitest";
import DecisionActions from "./decision-actions.svelte";

beforeAll(() => {
	vi.stubGlobal("matchMedia", () => ({
		matches: false,
		addEventListener: () => {},
		removeEventListener: () => {},
	}));
});

const copy = {
	approveLabel: "Approve the plan",
	confirmPrompt: "Build this plan?",
	confirmLabel: "Approve it",
	requestLabel: "Ask for changes",
	feedbackLabel: "What should change",
	feedbackPlaceholder: "Say what should change.",
	sendLabel: "Send it back",
	sendHint: "The coding agent revises the plan.",
	feedbackMaxLength: 4000,
};

function press(target: HTMLElement, name: string) {
	const button = [...target.querySelectorAll("button")].find(
		(one) => one.textContent?.trim() === name
	);

	if (!button) throw new Error(`no button named ${name}`);

	button.click();
	flushSync();
}

function said(target: HTMLElement): HTMLTextAreaElement {
	const field = target.querySelector("textarea");

	if (!field) throw new Error("the feedback field is not open");

	return field;
}

function typed(target: HTMLElement, words: string) {
	const field = said(target);

	field.value = words;
	field.dispatchEvent(new Event("input", { bubbles: true }));
	flushSync();
}

async function settled() {
	await new Promise((wake) => setTimeout(wake, 0));

	flushSync();
}

function mounted(props: {
	onapprove?: () => Promise<string | null>;
	onrequest?: (feedback: string) => Promise<string | null>;
	blocked?: string;
}) {
	const target = document.createElement("div");

	document.body.append(target);

	const held = mount(DecisionActions, {
		target,
		props: {
			...copy,
			blocked: props.blocked,
			onapprove: props.onapprove ?? (async () => null),
			onrequest: props.onrequest ?? (async () => null),
		},
	});

	flushSync();

	return { target, held };
}

function opened(onrequest: (feedback: string) => Promise<string | null>) {
	const { target, held } = mounted({ onrequest });

	press(target, "Ask for changes");

	return { target, held };
}

describe("deciding while something still blocks approval", () => {
	it("keeps approval out of reach and says why, but still lets changes be asked for", () => {
		const { target, held } = mounted({ blocked: "Answer the open question before approving." });

		const approve = [...target.querySelectorAll("button")].find(
			(button) => button.textContent?.trim() === "Approve the plan"
		);

		expect(approve?.disabled).toBe(true);
		expect(target.textContent).toContain("Answer the open question before approving.");

		press(target, "Ask for changes");
		expect(target.querySelector("textarea")).not.toBe(null);

		unmount(held);
		target.remove();
	});
});

describe("asking for changes", () => {
	it("keeps the words when the request is refused", async () => {
		let asked = "";

		const { target, held } = opened(async (feedback) => {
			asked = feedback;

			return "The run moved on.";
		});

		typed(target, "Rename the endpoint.");
		press(target, "Send it back");
		await settled();

		expect(asked).toBe("Rename the endpoint.");
		expect(said(target).value).toBe("Rename the endpoint.");
		expect(target.querySelector("[role=alert]")?.textContent).toBe("The run moved on.");

		unmount(held);
		target.remove();
	});

	it("closes the panel only once the run has taken them", async () => {
		const { target, held } = opened(async () => null);

		typed(target, "Rename the endpoint.");
		press(target, "Send it back");
		await settled();

		expect(target.querySelector("textarea")).toBe(null);

		unmount(held);
		target.remove();
	});
});

describe("approving", () => {
	it("sends one approval however often it is pressed, and says why it was refused in place", async () => {
		let asked = 0;
		let answer: (line: string | null) => void = () => {};

		const { target, held } = mounted({
			onapprove: () => {
				asked += 1;

				return new Promise((settle) => (answer = settle));
			},
		});

		press(target, "Approve the plan");
		press(target, "Approve it");
		target.querySelector("button")?.click();
		await settled();
		expect(asked).toBe(1);

		answer("Somebody proposed a newer plan.");
		await settled();
		expect(target.querySelector("[role=alert]")?.textContent).toBe("Somebody proposed a newer plan.");

		unmount(held);
		target.remove();
	});
});

describe("where the keyboard goes", () => {
	it("rests on the way out while confirming, and returns to the button that asked", async () => {
		const { target, held } = mounted({});

		target.querySelector("button")?.focus();
		press(target, "Approve the plan");
		await settled();
		expect(document.activeElement?.textContent?.trim()).toBe("Not yet");

		press(target, "Not yet");
		await settled();
		expect(document.activeElement?.textContent?.trim()).toBe("Approve the plan");

		unmount(held);
		target.remove();
	});

	it("moves into the feedback field and back out again", async () => {
		const { target, held } = mounted({});

		target.querySelectorAll("button")[1]?.focus();
		press(target, "Ask for changes");
		await settled();
		expect(document.activeElement).toBe(said(target));

		press(target, "Cancel");
		await settled();
		expect(document.activeElement?.textContent?.trim()).toBe("Ask for changes");

		unmount(held);
		target.remove();
	});
});
