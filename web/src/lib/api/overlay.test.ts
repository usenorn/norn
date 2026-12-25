import { describe, expect, it } from "vitest";
import { Overlay } from "./overlay.svelte.js";

const loaded = { names: ["one", "two"] };
const without = (name: string) => (value: typeof loaded) => ({
	names: value.names.filter((held) => held !== name),
});
const having = (name: string) => (value: typeof loaded) => ({ names: [...value.names, name] });

describe("changes laid over what was loaded", () => {
	it("show at once and go back alone when dropped", () => {
		const overlay = new Overlay<typeof loaded>();
		const first = overlay.begin(without("one"));

		overlay.begin(having("three"));
		expect(overlay.over(loaded).names).toEqual(["two", "three"]);

		overlay.drop(first);
		expect(overlay.over(loaded).names).toEqual(["one", "two", "three"]);
	});

	it("stand once settled, until a newer load carries them", () => {
		const overlay = new Overlay<typeof loaded>();

		overlay.settle(overlay.begin(having("draft")), loaded, having("three"));
		expect(overlay.over(loaded).names).toEqual(["one", "two", "three"]);

		const newer = { names: ["one", "two", "three"] };
		expect(overlay.over(newer)).toBe(newer);
	});

	it("outlive a newer load while still unanswered", () => {
		const overlay = new Overlay<typeof loaded>();

		overlay.begin(without("one"));

		expect(overlay.over({ names: ["one", "four"] }).names).toEqual(["four"]);
	});
});
