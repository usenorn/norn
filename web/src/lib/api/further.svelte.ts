import { untrack } from "svelte";
import { gather, type Page } from "./listed.js";

export type FurtherSurface<T> = {
	source: unknown;
	scope: string;
	nextCursor: string | undefined;
	read: (cursor: string) => Promise<Page<T> | null>;
	keyOf: (row: T) => string;
};

type Held<T> = Page<T> & { source: unknown; scope: string };

export class Further<T> {
	loading = $state(false);
	failed = $state(false);

	#surface: () => FurtherSurface<T>;
	#held = $state.raw<Held<T> | null>(null);
	#turn = 0;

	#current = $derived.by(() =>
		this.#held?.scope === this.#surface().scope ? this.#held : null
	);

	constructor(surface: () => FurtherSurface<T>) {
		this.#surface = surface;

		$effect(() => {
			const { source } = surface();
			const held = untrack(() => this.#current);

			if (held && held.source !== source) {
				untrack(() => void this.#refresh(held.rows.length));
			}
		});
	}

	get nextCursor(): string | undefined {
		return this.#current ? this.#current.nextCursor : this.#surface().nextCursor;
	}

	after(first: T[]): T[] {
		return this.#joined(first, this.#current?.rows ?? []);
	}

	change(apply: (rows: T[]) => T[]) {
		if (this.#held) this.#held = { ...this.#held, rows: apply(this.#held.rows) };
	}

	async more() {
		const cursor = this.nextCursor;

		if (!cursor || this.loading) return;

		const turn = ++this.#turn;
		const { source, scope, read } = this.#surface();

		this.loading = true;
		this.failed = false;

		const page = await read(cursor);

		this.loading = false;

		if (turn !== this.#turn || scope !== this.#surface().scope) return;

		if (!page) {
			this.failed = true;

			return;
		}

		this.#held = {
			source,
			scope,
			rows: this.#joined(this.#current?.rows ?? [], page.rows),
			nextCursor: page.nextCursor,
		};
	}

	async #refresh(wanted: number) {
		const turn = ++this.#turn;
		const { source, scope, nextCursor, read } = this.#surface();
		const page = await gather(read, nextCursor, wanted);

		if (turn === this.#turn && page) this.#held = { source, scope, ...page };
	}

	#joined(first: T[], rest: T[]): T[] {
		const { keyOf } = this.#surface();
		const held = new Set(first.map(keyOf));

		return [...first, ...rest.filter((row) => !held.has(keyOf(row)))];
	}
}
