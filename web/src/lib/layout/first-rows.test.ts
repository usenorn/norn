import { describe, expect, it } from "vitest";
import { admitted } from "./first-rows";

describe("the rows the first render admits", () => {
	it("fills groups in order until the budget runs out", () => {
		expect(admitted([50, 50, 50, 10], 100)).toEqual([50, 50, 0, 0]);
		expect(admitted([30, 90, 10], 100)).toEqual([30, 70, 0]);
	});

	it("holds every group to the cap so side-by-side columns all start", () => {
		expect(admitted([50, 3, 50, 50], 40, 15)).toEqual([15, 3, 15, 7]);
	});

	it("admits everything once the budget is unlimited", () => {
		expect(admitted([50, 0, 2_000], Infinity)).toEqual([50, 0, 2_000]);
	});
});
