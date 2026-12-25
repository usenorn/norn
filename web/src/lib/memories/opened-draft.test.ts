import { describe, expect, it } from "vitest";
import type { MemoryDraft } from "./memories.js";
import { outlasts } from "./opened-draft.svelte.js";

const ready = { kind: "ready" } as MemoryDraft;
const unavailable: MemoryDraft = { kind: "unavailable" };

describe("a memory being written about", () => {
	it("outlasts a refresh that could not read it", () => {
		expect(outlasts({ memoryId: "a", draft: ready }, { memoryId: "a", draft: unavailable })).toBe(true);
	});

	it("gives way to another memory and to a fresh read", () => {
		expect(outlasts({ memoryId: "a", draft: ready }, { memoryId: "b", draft: unavailable })).toBe(false);
		expect(outlasts({ memoryId: "a", draft: unavailable }, { memoryId: "a", draft: ready })).toBe(false);
		expect(outlasts({ memoryId: "a", draft: ready }, { memoryId: "a", draft: ready })).toBe(false);
	});
});
