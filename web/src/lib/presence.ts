import { onDestroy } from "svelte";

export type Presence = { readonly here: boolean };

export function presence(): Presence {
	let here = true;

	onDestroy(() => (here = false));

	return {
		get here() {
			return here;
		},
	};
}
