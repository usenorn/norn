import { describe, expect, it } from "vitest";
import { Turns } from "./turns.js";

const turn = () => new Promise((settle) => setTimeout(settle));

describe("taking turns", () => {
	it("holds a second change to one row until the first has settled, and never drops it", async () => {
		const turns = new Turns();
		const ran: string[] = [];
		let release = () => {};

		const first = turns.take("row", async () => {
			ran.push("first");
			await new Promise<void>((settle) => (release = settle));
			throw new Error("refused");
		});
		const second = turns.take("row", async () => ran.push("second"));

		void turns.take("other", async () => ran.push("other"));
		await turn();
		expect(ran).toEqual(["first", "other"]);

		release();
		await expect(first).rejects.toThrow("refused");
		await second;
		expect(ran).toEqual(["first", "other", "second"]);
	});
});
