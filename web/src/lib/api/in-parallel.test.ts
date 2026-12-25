import { describe, expect, it } from "vitest";
import { inParallel } from "./in-parallel";

describe("running work in parallel", () => {
	it("never runs more than the limit at once and answers in the order asked", async () => {
		let running = 0;
		let most = 0;

		const answers = await inParallel([5, 1, 4, 2, 3], 2, async (item) => {
			running += 1;
			most = Math.max(most, running);
			await new Promise((settle) => setTimeout(settle, item));
			running -= 1;

			return item * 10;
		});

		expect(answers).toEqual([50, 10, 40, 20, 30]);
		expect(most).toBe(2);
	});

	it("answers nothing for nothing", async () => {
		expect(await inParallel([], 5, async () => 1)).toEqual([]);
	});
});
