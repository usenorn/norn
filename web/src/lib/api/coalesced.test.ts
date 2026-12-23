import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { coalesced } from "./coalesced.js";

beforeEach(() => void vi.useFakeTimers());
afterEach(() => void vi.useRealTimers());

it("reads once for a burst, and once more for what arrives while it reads", async () => {
	const answers: (() => void)[] = [];
	const run = vi.fn(() => new Promise<void>((done) => answers.push(done)));
	const ask = coalesced(run, 100);

	ask();
	ask();
	await vi.advanceTimersByTimeAsync(100);
	expect(run).toHaveBeenCalledTimes(1);

	ask();
	ask();
	answers[0]();
	await vi.advanceTimersByTimeAsync(100);
	expect(run).toHaveBeenCalledTimes(2);

	answers[1]();
	await vi.advanceTimersByTimeAsync(500);
	expect(run).toHaveBeenCalledTimes(2);
});

it("still answers after a read fails", async () => {
	const run = vi.fn().mockRejectedValueOnce(new Error("offline")).mockResolvedValue(undefined);
	const ask = coalesced(run, 100);

	ask();
	await vi.advanceTimersByTimeAsync(100);
	ask();
	await vi.advanceTimersByTimeAsync(100);
	expect(run).toHaveBeenCalledTimes(2);
});
