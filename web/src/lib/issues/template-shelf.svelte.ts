import { SvelteMap } from "svelte/reactivity";
import { readTemplates, templatesFor, type TemplateList } from "./templates";

export class TemplateShelf {
	#workspaceId: () => string;
	#held = new SvelteMap<string, TemplateList>();
	#reading = new Map<string, number>();

	constructor(workspaceId: () => string) {
		this.#workspaceId = workspaceId;
	}

	of(teamId: string): TemplateList {
		return this.#held.get(teamId) ?? { kind: "loading" };
	}

	async read(teamId: string): Promise<void> {
		const turn = (this.#reading.get(teamId) ?? 0) + 1;

		this.#reading.set(teamId, turn);

		if (this.#held.get(teamId)?.kind === "unavailable") this.#held.delete(teamId);

		const list = templatesFor(await readTemplates(this.#workspaceId(), teamId));

		if (turn !== this.#reading.get(teamId)) return;
		if (list.kind === "unavailable" && this.#held.has(teamId)) return;

		this.#held.set(teamId, list);
	}
}
