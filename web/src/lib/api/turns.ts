export class Turns {
	#last = new Map<string, Promise<unknown>>();

	take<T>(key: string, run: () => Promise<T>): Promise<T> {
		const turn = (this.#last.get(key) ?? Promise.resolve()).then(run, run);

		this.#last.set(key, turn);

		const leave = () => {
			if (this.#last.get(key) === turn) this.#last.delete(key);
		};

		turn.then(leave, leave);

		return turn;
	}
}
