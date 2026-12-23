import { describe, expect, it } from "vitest";
import { Recent } from "./recent.server";

function reader(values: Record<string, string | null>) {
	const reads: string[] = [];

	return {
		reads,
		read: (key: string) => async () => {
			reads.push(key);

			return values[key] ?? null;
		},
	};
}

describe("keeping what was read recently", () => {
	it("reads once for everybody asking at the same time, and again for nobody after", async () => {
		const kept = new Recent<string>(100, (value) => value.length);
		const { reads, read } = reader({ a: "one" });

		expect(await Promise.all([kept.take("a", read("a")), kept.take("a", read("a"))])).toEqual(["one", "one"]);
		expect(await kept.take("a", read("a"))).toBe("one");
		expect(reads).toEqual(["a"]);
	});

	it("lets go of what was used longest ago once it holds too much", async () => {
		const kept = new Recent<string>(6, (value) => value.length);
		const { reads, read } = reader({ a: "aaa", b: "bbb", c: "ccc" });

		await kept.take("a", read("a"));
		await kept.take("b", read("b"));
		await kept.take("a", read("a"));
		await kept.take("c", read("c"));
		await kept.take("a", read("a"));
		await kept.take("b", read("b"));

		expect(reads).toEqual(["a", "b", "c", "b"]);
	});

	it("does not remember a read that found nothing or failed", async () => {
		const kept = new Recent<string>(100, (value) => value.length);
		let turn = 0;

		const read = async () => {
			turn += 1;

			if (turn === 1) return null;
			if (turn === 2) throw new Error("storage went away");

			return "found";
		};

		expect(await kept.take("a", read)).toBe(null);
		await expect(kept.take("a", read)).rejects.toThrow("storage went away");
		expect(await kept.take("a", read)).toBe("found");
	});
});
