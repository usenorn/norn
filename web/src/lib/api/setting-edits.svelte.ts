import { page } from "$app/state";
import { showFailure } from "#lib/toast/toasts.js";
import { attempt, unknownLine, type ApiResult } from "./attempt.js";
import { Overlay } from "./overlay.svelte.js";
import { Turns } from "./turns.js";

export type SettingEdit<T, R> = {
	control: string;
	loaded: () => T;
	change?: (value: T) => T;
	run: (value: T) => Promise<ApiResult<R>>;
	confirmed?: (answer: R) => (value: T) => T;
	refused: (problem: unknown) => string;
};

const unchanged = <T>(value: T): T => value;

export class SettingEdits<T extends object> {
	#overlay = new Overlay<T>();
	#turns = new Turns();
	#refresh: () => Promise<void>;
	#saving = $state.raw<string[]>([]);
	#failures = $state.raw<Record<string, string>>({});
	#stale = false;

	constructor(refresh: () => Promise<void>) {
		this.#refresh = refresh;
	}

	over(loaded: T): T {
		return this.#overlay.over(loaded);
	}

	saving(control: string): boolean {
		return this.#saving.includes(control);
	}

	failure(control: string): string | null {
		return this.#failures[control] || null;
	}

	forgive(control: string) {
		this.#failures = { ...this.#failures, [control]: "" };
	}

	async perform<R>(edit: SettingEdit<T, R>): Promise<string | null> {
		const asked = page.url.pathname;
		const id = this.#overlay.begin(edit.change ?? unchanged);

		this.#saving = [...this.#saving, edit.control];
		this.#failures = { ...this.#failures, [edit.control]: "" };

		const outcome = await this.#turns.take("setting", () =>
			attempt({ run: () => edit.run(this.over(edit.loaded())) })
		);

		this.#saving = this.#saving.toSpliced(this.#saving.indexOf(edit.control), 1);

		if (outcome.kind === "done") {
			this.#overlay.settle(id, edit.loaded(), edit.confirmed?.(outcome.value));
		} else {
			this.#overlay.drop(id);
		}

		if (outcome.kind !== "refused") this.#stale = true;
		if (this.#stale && this.#saving.length === 0) {
			this.#stale = false;
			void this.#refresh();
		}

		if (outcome.kind === "done") return null;

		const line = outcome.kind === "unknown" ? unknownLine : edit.refused(outcome.problem);

		this.#failures = { ...this.#failures, [edit.control]: line };

		if (page.url.pathname !== asked) showFailure(line);

		return line;
	}
}
