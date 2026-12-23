import { describe, expect, it } from "vitest";
import { moved, tooLargeLine, waitLine, working, type ImportRun } from "./imports";

const run = (status: ImportRun["status"], attempt = 0) => ({ status, attempt }) as ImportRun;

describe("whether a run moved since it was shown", () => {
	it("has not while a worker has yet to take it", () => {
		expect(moved(run("draft"), run("draft"))).toBe(false);
	});

	it("has once its status changes, even straight to a settled one", () => {
		expect(moved(run("draft"), run("staged", 1))).toBe(true);
	});

	it("has when a new attempt ended in the same status", () => {
		expect(moved(run("failed", 1), run("failed", 2))).toBe(true);
	});
});

describe("waiting on a source", () => {
	it("counts seconds, then minutes with padded seconds", () => {
		expect(waitLine(42)).toBe("42 s");
		expect(waitLine(65)).toBe("1 min 05 s");
	});
});

describe("a phase carried out by the worker", () => {
	it("is a status somebody waits on, not one that waits on them", () => {
		expect(["staging", "executing", "reverting"].every(working)).toBe(true);
		expect(["draft", "staged", "mapped", "imported"].some(working)).toBe(false);
	});
});

describe("a file above the instance limit", () => {
	it("is refused with both sizes", () => {
		expect(tooLargeLine(6 << 20, 4 << 20)).toMatch(/6.*MB.*4.*MB/);
	});
});
