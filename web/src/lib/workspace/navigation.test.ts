import { describe, expect, it } from "vitest";
import { countLabel } from "./navigation";

describe("a navigation count", () => {
	it.each([
		[1, "1"],
		[999, "999"],
		[1000, "999+"],
		[4210, "999+"],
	])("shows %i as %s", (count, label) => {
		expect(countLabel(count)).toBe(label);
	});
});
