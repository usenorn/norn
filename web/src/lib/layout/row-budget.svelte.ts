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

export type RowBudgetOptions = {
	first: number;
	step: number;
	total: () => number;
	onlyHydrating?: boolean;
	visible?: () => boolean;
};

export class RowBudget {
	#rows = $state(Infinity);

	constructor({ first, step, total, onlyHydrating = false, visible = () => true }: RowBudgetOptions) {
		if (onlyHydrating && hydrated) return;

		this.#rows = first;

		$effect(() => {
			const rows = this.#rows;

			if (rows === Infinity || !visible()) return;

			return whenIdle(() => {
				this.#rows = rows >= total() ? Infinity : rows + step;
			});
		});
	}

	get rows(): number {
		return this.#rows;
	}

	get whole(): boolean {
		return this.#rows === Infinity;
	}
}
