<script lang="ts">
	import type { Snippet } from "svelte";
	import RoamIndicator from "./roam/roam-indicator.svelte";
	import ShortcutHints from "./shortcut-hints.svelte";
	import type { ShortcutId } from "./shortcuts";

	let { ids, lead }: { ids: readonly ShortcutId[]; lead?: Snippet } = $props();
</script>

<div
	class="hidden h-10 min-w-0 flex-none items-center gap-3 border-t border-line-subtle bg-card px-4 md:flex"
>
	{#if lead}
		<span class="flex shrink-0 items-center whitespace-nowrap">
			{@render lead()}
		</span>
	{/if}
	<ShortcutHints {ids} class="flex-1 justify-end" />
	<RoamIndicator />
</div>
