import { onMount } from "svelte";

let hydrated = false;

export function markHydrated() {
	hydrated = true;
}

function whenIdle(work: () => void): () => void {
	if (typeof requestIdleCallback !== "function") {
		const timer = setTimeout(work, 50);

		return () => clearTimeout(timer);
	}

	const idle = requestIdleCallback(work, { timeout: 500 });

	return () => cancelIdleCallback(idle);
}

export class RowBudget {
	#rows = $state(Infinity);

	constructor(first: number, step: number, total: () => number) {
		if (hydrated) return;

		this.#rows = first;

		onMount(() => {
			let cancel = () => {};

			const grow = () => {
				if (this.#rows >= total()) {
					this.#rows = Infinity;

					return;
				}

				this.#rows += step;
				cancel = whenIdle(grow);
			};

			cancel = whenIdle(grow);

			return () => cancel();
		});
	}

	get rows(): number {
		return this.#rows;
	}

	get whole(): boolean {
		return this.#rows === Infinity;
	}
}
