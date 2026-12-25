type Kept<T> = { value: Promise<T | null>; weight: number };

export class Recent<T> {
	#kept = new Map<string, Kept<T>>();
	#weight = 0;
	#capacity: number;
	#weigh: (value: T) => number;

	constructor(capacity: number, weigh: (value: T) => number) {
		this.#capacity = capacity;
		this.#weigh = weigh;
	}

	async take(key: string, read: () => Promise<T | null>): Promise<T | null> {
		const held = this.#kept.get(key);

		if (held) {
			this.#kept.delete(key);
			this.#kept.set(key, held);

			return held.value;
		}

		const kept: Kept<T> = { value: read(), weight: 0 };

		this.#kept.set(key, kept);

		try {
			const value = await kept.value;

			if (value === null) this.#drop(key, kept);
			else this.#settle(key, kept, this.#weigh(value));

			return value;
		} catch (error) {
			this.#drop(key, kept);

			throw error;
		}
	}

	#settle(key: string, kept: Kept<T>, weight: number) {
		if (this.#kept.get(key) !== kept) return;

		kept.weight = weight;
		this.#weight += weight;

		for (const [oldest, held] of this.#kept) {
			if (this.#weight <= this.#capacity) return;

			this.#drop(oldest, held);
		}
	}

	#drop(key: string, kept: Kept<T>) {
		if (this.#kept.get(key) !== kept) return;

		this.#kept.delete(key);
		this.#weight -= kept.weight;
	}
}
