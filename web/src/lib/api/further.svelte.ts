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
	#surface: () => FurtherSurface<T>;
	#held = $state.raw<Held<T> | null>(null);
	#asking = $state.raw<string | null>(null);
	#failed = $state.raw<string | null>(null);
	#refreshing = false;

	#current = $derived.by(() =>
		this.#held?.scope === this.#surface().scope ? this.#held : null
	);

	constructor(surface: () => FurtherSurface<T>) {
		this.#surface = surface;

		$effect(() => {
			void surface().source;
			untrack(() => void this.#catchUp());
		});
	}

	get loading(): boolean {
		return this.#asking !== null && this.#asking === this.#surface().scope;
	}

	get failed(): boolean {
		return this.#failed !== null && this.#failed === this.#surface().scope;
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

		const { source, scope, read } = this.#surface();

		this.#asking = scope;
		this.#failed = null;

		const page = await read(cursor);

		if (this.#asking === scope) this.#asking = null;
		if (scope !== this.#surface().scope) return;

		if (page) {
			this.#held = {
				source: this.#current?.source ?? source,
				scope,
				rows: this.#joined(this.#current?.rows ?? [], page.rows),
				nextCursor: page.nextCursor,
			};
		} else {
			this.#failed = scope;
		}

		void this.#catchUp();
	}

	async #catchUp() {
		const held = this.#current;
		const { source, scope, nextCursor, read } = this.#surface();

		if (!held || held.source === source || this.loading || this.#refreshing) return;

		this.#refreshing = true;

		const page = await gather(read, nextCursor, held.rows.length);

		this.#refreshing = false;

		if (this.#held === held && !this.loading) {
			this.#held = page ? { source, scope, ...page } : { ...held, source };
		}

		void this.#catchUp();
	}

	#joined(first: T[], rest: T[]): T[] {
		const { keyOf } = this.#surface();
		const held = new Set(first.map(keyOf));

		return [...first, ...rest.filter((row) => !held.has(keyOf(row)))];
	}
}
