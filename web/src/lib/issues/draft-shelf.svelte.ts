import { Turns } from "#lib/api/turns.js";
import { dropDraft, keepDraft, readDrafts, type DraftFields, type IssueDraft } from "./drafts";

export type ShelfState = "unread" | "ready" | "unavailable";

export class Writing {
	id = $state("");

	readonly turns = new Turns();

	constructor(id = "") {
		this.id = id;
	}
}

export class DraftShelf {
	state = $state<ShelfState>("unread");

	#workspaceId: () => string;
	#held = $state.raw<IssueDraft[]>([]);
	#leaving = $state.raw<string[]>([]);
	#reading = 0;
	#writes = 0;

	constructor(workspaceId: () => string) {
		this.#workspaceId = workspaceId;
	}

	get drafts(): IssueDraft[] {
		return this.#held.filter((draft) => !this.#leaving.includes(draft.id));
	}

	async read(): Promise<void> {
		const turn = ++this.#reading;
		let drafts: IssueDraft[] | null;
		let writes: number;

		do {
			writes = this.#writes;
			drafts = await readDrafts(this.#workspaceId());

			if (turn !== this.#reading) return;
		} while (writes !== this.#writes);

		if (drafts) {
			this.#held = drafts;
			this.state = "ready";
		} else if (this.state === "unread") {
			this.state = "unavailable";
		}
	}

	keep(writing: Writing, fields: Omit<DraftFields, "draftId">): Promise<boolean> {
		const workspaceId = this.#workspaceId();

		return writing.turns.take("draft", async () => {
			const kept = await keepDraft(workspaceId, { ...fields, draftId: writing.id || undefined });

			if (!kept) return false;

			writing.id = kept.id;
			this.#writes += 1;
			this.#held = [kept, ...this.#held.filter((draft) => draft.id !== kept.id)];

			return true;
		});
	}

	retire(writing: Writing): Promise<boolean> {
		return writing.turns.take("draft", async () => {
			const { id } = writing;

			if (id === "") return true;

			writing.id = "";

			return this.drop(id);
		});
	}

	async drop(id: string): Promise<boolean> {
		if (this.#leaving.includes(id)) return true;

		this.#leaving = [...this.#leaving, id];

		const dropped = await dropDraft(this.#workspaceId(), id);

		this.#writes += 1;

		if (dropped) this.#held = this.#held.filter((draft) => draft.id !== id);

		this.#leaving = this.#leaving.filter((leaving) => leaving !== id);

		return dropped;
	}
}
