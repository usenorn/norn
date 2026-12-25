import { getContext, setContext } from "svelte";
import { SvelteMap } from "svelte/reactivity";

const contextKey = Symbol("retitled docs");

export class RetitledDocs {
	#titles = new SvelteMap<string, string>();

	get any(): boolean {
		return this.#titles.size > 0;
	}

	retitle(docId: string, title: string) {
		this.#titles.set(docId, title);
	}

	titleOf(doc: { id: string; title: string }): string {
		return this.#titles.get(doc.id) ?? doc.title;
	}

	async settle(reload: () => Promise<unknown>) {
		const listed = [...this.#titles];

		await reload();

		for (const [docId, title] of listed) {
			if (this.#titles.get(docId) === title) this.#titles.delete(docId);
		}
	}
}

export function provideRetitledDocs(): RetitledDocs {
	return setContext(contextKey, new RetitledDocs());
}

export function useRetitledDocs(): RetitledDocs {
	return getContext<RetitledDocs>(contextKey);
}
