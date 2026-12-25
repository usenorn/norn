export type Reading<T> = { view: T; missed: boolean };

export class LastGood<T extends { kind: string }> {
	#held: { scope: string; view: T } | null = null;
	#mend: (view: T, last: T) => T;

	constructor(mend: (view: T, last: T) => T = (view) => view) {
		this.#mend = mend;
	}

	read(scope: string, view: T): Reading<T> {
		const last = this.#held?.scope === scope ? this.#held.view : null;

		if (view.kind === "unavailable") return { view: last ?? view, missed: last !== null };

		const mended = last ? this.#mend(view, last) : view;

		this.#held = { scope, view: mended };

		return { view: mended, missed: mended !== view };
	}
}
