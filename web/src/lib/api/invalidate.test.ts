import { beforeEach, describe, expect, it, vi } from "vitest";

const held = vi.hoisted(() => ({
	calls: [] as string[],
	during: null as (() => void) | null,
	navigating: { to: null as object | null, complete: null as Promise<void> | null },
	page: { url: new URL("https://norn.test/northwind/issues") },
}));

vi.mock("$app/navigation", () => ({
	invalidate: async (key: string) => {
		held.calls.push(key);
		held.during?.();
		held.during = null;
	},
}));
vi.mock("$app/state", () => ({ navigating: held.navigating, page: held.page }));

import { invalidate } from "./invalidate.js";

beforeEach(() => {
	held.calls.length = 0;
	held.during = null;
	held.navigating.to = null;
	held.navigating.complete = null;
});

describe("invalidating around a navigation", () => {
	it("asks once when nothing else is going on", async () => {
		await invalidate("views");

		expect(held.calls).toEqual(["views"]);
	});

	it("waits for a navigation that is already under way", async () => {
		let arrive = () => {};

		held.navigating.to = {};
		held.navigating.complete = new Promise((done) => (arrive = done));

		const asked = invalidate("views");

		await Promise.resolve();
		expect(held.calls).toEqual([]);

		held.navigating.to = null;
		held.navigating.complete = null;
		arrive();
		await asked;
		expect(held.calls).toEqual(["views"]);
	});

	it("asks again when a navigation finished while it was loading", async () => {
		held.during = () => (held.page.url = new URL("https://norn.test/northwind/inbox"));

		await invalidate("views");

		expect(held.calls).toEqual(["views", "views"]);
	});

	it("goes on after a navigation that was given up", async () => {
		held.navigating.complete = Promise.reject(new Error("aborted"));

		await invalidate("views");

		expect(held.calls).toEqual(["views"]);
	});
});
