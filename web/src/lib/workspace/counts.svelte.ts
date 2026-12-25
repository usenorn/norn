import { getContext, setContext } from "svelte";
import { Overlay } from "#lib/api/overlay.svelte.js";

export type Counts = { waiting: number; unread: number };

const key = Symbol("norn.counts");

export class NavigationCounts {
	#loaded: () => Counts;
	#changes = new Overlay<Counts>();

	constructor(loaded: () => Counts) {
		this.#loaded = loaded;
	}

	get shown(): Counts {
		return this.#changes.over(this.#loaded());
	}

	begin(change: (counts: Counts) => Counts): number {
		return this.#changes.begin(change);
	}

	settle(id: number) {
		this.#changes.settle(id, this.#loaded());
	}

	drop(id: number) {
		this.#changes.drop(id);
	}
}

export function provideCounts(loaded: () => Counts): NavigationCounts {
	return setContext(key, new NavigationCounts(loaded));
}

export function useCounts(): NavigationCounts {
	return getContext<NavigationCounts>(key);
}

export function fewer(count: number, by = 1): number {
	return Math.max(0, count - by);
}
