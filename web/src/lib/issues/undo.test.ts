import { beforeEach, describe, expect, it, vi } from "vitest";

const dismissToast = vi.hoisted(() => vi.fn());

vi.mock("#lib/toast/toasts.js", () => ({ dismissToast }));

const { offerUndo, withdrawUndo } = await import("./undo");

describe("an offered undo", () => {
	beforeEach(() => {
		withdrawUndo(["one", "two"]);
		dismissToast.mockClear();
	});

	it("goes away once the same property of that issue changes again", () => {
		offerUndo("one", ["state"], 1);
		withdrawUndo(["one"], ["state"]);

		expect(dismissToast.mock.calls).toEqual([[1]]);
	});

	it("stays while another property or another issue changes", () => {
		offerUndo("one", ["state"], 1);
		withdrawUndo(["one"], ["priority"]);
		withdrawUndo(["two"], ["state"]);

		expect(dismissToast).not.toHaveBeenCalled();
	});

	it("goes away with every property when the whole issue is changed", () => {
		offerUndo("one", ["state"], 1);
		offerUndo("one", ["priority"], 2);
		withdrawUndo(["one"]);

		expect(dismissToast.mock.calls).toEqual([[1], [2]]);
	});
});
