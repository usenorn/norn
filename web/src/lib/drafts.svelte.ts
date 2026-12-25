import type { Attachment } from "svelte/attachments";

export class Drafts {
	#held = $state.raw<Record<string, string>>({});
	#opened = "";

	has(key: string): boolean {
		return key in this.#held;
	}

	of(key: string): string {
		return this.#held[key] ?? "";
	}

	open(key: string, initial = "") {
		this.#opened = key;
		if (!this.has(key)) this.write(key, initial);
	}

	write(key: string, text: string) {
		this.#held = { ...this.#held, [key]: text };
	}

	close(key: string) {
		const { [key]: _, ...rest } = this.#held;

		this.#held = rest;
	}

	focusOnce(key: string): Attachment<HTMLElement> {
		return (field) => {
			if (this.#opened !== key) return;

			this.#opened = "";
			field.focus();
		};
	}
}
