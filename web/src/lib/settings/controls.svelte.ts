import { onMount } from "svelte";

export function settingsControlsReady() {
	let ready = $state(false);

	onMount(() => {
		ready = true;
	});

	return () => ready;
}
