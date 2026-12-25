import { beforeEach, describe, expect, it, vi } from "vitest";

const sonner = vi.hoisted(() => ({ raised: 0, dismissed: [] as number[] }));

vi.mock("svelte-sonner", () => ({
	toast: {
		custom: () => ++sonner.raised,
		dismiss: (id: number) => sonner.dismissed.push(id),
	},
}));
vi.mock("#lib/components/norn/toast.svelte", () => ({ default: {} }));

const { showFailure, showSuccess, showToast } = await import("./toasts.js");

describe("raising a toast", () => {
	beforeEach(() => {
		showToast("clears the slate");
		sonner.dismissed.length = 0;
	});

	it("replaces one that only reported something", () => {
		const first = showSuccess("Saved");
		sonner.dismissed.length = 0;
		showSuccess("Saved again");

		expect(sonner.dismissed).toEqual([first]);
	});

	it("leaves one that offers an undo, a link or a failure", () => {
		const undo = showSuccess("Status changed", { action: "Undo", onaction: () => {} });
		const link = showSuccess("Created BIL-7", { href: "/acme/issues/BIL-7" });
		const failure = showFailure("That did not save");
		sonner.dismissed.length = 0;
		showSuccess("Something else");

		for (const kept of [undo, link, failure]) expect(sonner.dismissed).not.toContain(kept);
	});
});
