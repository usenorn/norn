export type SaveOutcome = "saved" | "conflict" | "failed" | "unknown";

export type SaveState =
	| { kind: "idle" }
	| { kind: "waiting" }
	| { kind: "saving" }
	| { kind: "saved" }
	| { kind: "conflict" }
	| { kind: "failed" }
	| { kind: "unknown" };

export const saveDelay = 1200;

export class Autosave {
	#state = $state.raw<SaveState>({ kind: "idle" });
	#timer: ReturnType<typeof setTimeout> | null = null;
	#current: Promise<SaveOutcome> | null = null;
	#again = false;
	#save: () => Promise<SaveOutcome>;

	constructor(save: () => Promise<SaveOutcome>) {
		this.#save = save;
	}

	get state(): SaveState {
		return this.#state;
	}

	get settled(): boolean {
		return this.#current === null && this.#timer === null;
	}

	schedule() {
		this.#clear();
		this.#state = { kind: "waiting" };
		this.#timer = setTimeout(() => {
			this.#timer = null;
			void this.#run();
		}, saveDelay);
	}

	flush(): Promise<SaveOutcome> {
		this.#clear();

		return this.#run();
	}

	rest() {
		this.#clear();
		this.#state = { kind: "idle" };
	}

	stop() {
		this.#clear();
	}

	#clear() {
		if (this.#timer === null) return;

		clearTimeout(this.#timer);
		this.#timer = null;
	}

	#run(): Promise<SaveOutcome> {
		if (this.#current) {
			this.#again = true;

			return this.#current;
		}

		this.#current = this.#cycle().finally(() => (this.#current = null));

		return this.#current;
	}

	async #cycle(): Promise<SaveOutcome> {
		let outcome: SaveOutcome;

		do {
			this.#again = false;
			this.#state = { kind: "saving" };

			try {
				outcome = await this.#save();
			} catch {
				outcome = "unknown";
			}

			this.#state = { kind: outcome === "saved" && this.#timer !== null ? "waiting" : outcome };
		} while (outcome === "saved" && this.#again);

		return outcome;
	}
}

export function saveLine(state: SaveState): string {
	switch (state.kind) {
		case "waiting":
			return "Saving shortly";
		case "saving":
			return "Saving";
		case "saved":
			return "Saved";
		case "conflict":
			return "Somebody else saved first";
		case "failed":
			return "Not saved";
		case "unknown":
			return "We could not tell whether this saved";
		default:
			return "";
	}
}
