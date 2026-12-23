type Change<T> = { id: number; apply: (value: T) => T; settledOver: T | null };

export class Overlay<T extends object> {
	#changes = $state.raw<Change<T>[]>([]);
	#sequence = 0;

	over(loaded: T): T {
		return this.#changes
			.filter((change) => change.settledOver === null || change.settledOver === loaded)
			.reduce((value, change) => change.apply(value), loaded);
	}

	begin(apply: (value: T) => T): number {
		const id = ++this.#sequence;

		this.#changes = [...this.#changes, { id, apply, settledOver: null }];

		return id;
	}

	settle(id: number, loaded: T | null, apply?: (value: T) => T) {
		if (!loaded) return this.drop(id);

		this.#changes = this.#changes
			.filter((change) => change.settledOver === null || change.settledOver === loaded)
			.map((change) =>
				change.id === id ? { id, apply: apply ?? change.apply, settledOver: loaded } : change
			);
	}

	drop(id: number) {
		this.#changes = this.#changes.filter((change) => change.id !== id);
	}
}
