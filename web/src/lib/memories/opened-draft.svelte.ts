import { untrack } from "svelte";
import type { MemoryDraft } from "./memories.js";

export type LoadedDraft = { memoryId: string; draft: MemoryDraft };

export function outlasts(held: LoadedDraft, next: LoadedDraft): boolean {
	return (
		held.memoryId === next.memoryId && held.draft.kind === "ready" && next.draft.kind !== "ready"
	);
}

export class OpenedDraft {
	#held = $state.raw<LoadedDraft>({ memoryId: "", draft: { kind: "loading" } });

	constructor(loaded: () => LoadedDraft) {
		this.#held = untrack(loaded);

		$effect.pre(() => {
			const next = loaded();

			if (!outlasts(untrack(() => this.#held), next)) this.#held = next;
		});
	}

	get current(): MemoryDraft {
		return this.#held.draft;
	}
}
