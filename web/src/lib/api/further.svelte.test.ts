import { flushSync } from "svelte";
import { describe, expect, it } from "vitest";
import { Further } from "./further.svelte.js";
import type { Page } from "./listed.js";

type Row = { id: string };

function surface() {
	const asked: ((page: Page<Row> | null) => void)[] = [];
	let source = $state.raw({});
	let scope = $state("open");
	let further!: Further<Row>;
	const end = $effect.root(() => {
		further = new Further<Row>(() => ({
			source,
			scope,
			nextCursor: "a",
			read: () => new Promise((answer) => asked.push(answer)),
			keyOf: (row) => row.id,
		}));
	});

	return {
		further,
		end,
		asked,
		reload: () => ((source = {}), flushSync()),
		narrow: (next: string) => ((scope = next), flushSync()),
	};
}

const settled = () => new Promise((done) => setTimeout(done, 0));
const page = (id: string, nextCursor?: string): Page<Row> => ({ rows: [{ id }], nextCursor });

describe("reading further while the first page changes", () => {
	it("keeps the page that was asked for when a refresh lands first", async () => {
		const { further, asked, reload, end } = surface();

		void further.more();
		asked[0](page("one", "b"));
		await settled();

		void further.more();
		reload();
		asked[1](page("two"));
		await settled();

		expect(further.after([]).map((row) => row.id)).toEqual(["one", "two"]);

		asked[2](page("one", "b"));
		await settled();
		asked[3](page("two again"));
		await settled();
		expect(further.after([]).map((row) => row.id)).toEqual(["one", "two again"]);
		end();
	});

	it("forgets a failure when the list is narrowed", async () => {
		const { further, asked, narrow, end } = surface();

		void further.more();
		asked[0](null);
		await settled();
		expect(further.failed).toBe(true);

		narrow("closed");
		expect(further.failed).toBe(false);
		expect(further.loading).toBe(false);
		end();
	});
});
