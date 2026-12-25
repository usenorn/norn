import { describe, expect, it } from "vitest";
import { Drafts } from "./drafts.svelte.js";

describe("several drafts open at once", () => {
	it("keeps the first when another is opened, and when it is opened again", () => {
		const drafts = new Drafts();

		drafts.open("line-4");
		drafts.write("line-4", "This leaks the handle.");
		drafts.open("line-9");
		drafts.open("line-4");

		expect(drafts.of("line-4")).toBe("This leaks the handle.");
		expect(drafts.has("line-9")).toBe(true);
	});

	it("forgets a draft only when it is closed", () => {
		const drafts = new Drafts();

		drafts.open("a", "One");
		drafts.open("b", "Two");
		drafts.close("a");

		expect(drafts.has("a")).toBe(false);
		expect(drafts.of("b")).toBe("Two");
	});

	it("takes focus once, for the one just opened", () => {
		const drafts = new Drafts();
		const field = document.createElement("textarea");

		document.body.append(field);
		drafts.open("a");
		drafts.focusOnce("b")(field);
		expect(document.activeElement).not.toBe(field);

		drafts.focusOnce("a")(field);
		expect(document.activeElement).toBe(field);

		field.blur();
		drafts.focusOnce("a")(field);
		expect(document.activeElement).not.toBe(field);
		field.remove();
	});
});
