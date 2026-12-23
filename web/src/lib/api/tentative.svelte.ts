type Held<T> = { id: number; value: T; settledOver: unknown };

const unanswered = Symbol("unanswered");

export class Tentative<T> {
	#held = $state.raw<Held<T>[]>([]);
	#sequence = 0;

	over(loaded: unknown): T[] {
		return this.#held
			.filter((change) => change.settledOver === unanswered || change.settledOver === loaded)
			.map((change) => change.value);
	}

	begin(value: T): number {
		const id = ++this.#sequence;

		this.#held = [...this.#held, { id, value, settledOver: unanswered }];

		return id;
	}

	settle(id: number, loaded: unknown, value?: T) {
		this.#held = this.#held
			.filter((change) => change.settledOver === unanswered || change.settledOver === loaded)
			.map((change) =>
				change.id === id ? { id, value: value ?? change.value, settledOver: loaded } : change
			);
	}

	drop(id: number) {
		this.#held = this.#held.filter((change) => change.id !== id);
	}
}
