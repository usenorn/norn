import { Tentative } from "./tentative.svelte.js";

type Change<T> = (value: T) => T;

export class Overlay<T extends object> {
	#changes = new Tentative<Change<T>>();

	over(loaded: T): T {
		return this.#changes.over(loaded).reduce((value, change) => change(value), loaded);
	}

	begin(change: Change<T>): number {
		return this.#changes.begin(change);
	}

	settle(id: number, loaded: T | null, change?: Change<T>) {
		if (loaded) this.#changes.settle(id, loaded, change);
		else this.#changes.drop(id);
	}

	drop(id: number) {
		this.#changes.drop(id);
	}
}
