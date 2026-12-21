<script lang="ts">
	import Stitch from "#lib/components/norn/stitch.svelte";
	import { Spinner } from "#lib/components/ui/spinner/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { saveLine, type SaveState } from "./autosave.svelte";

	let { standing, onretry }: { standing: SaveState; onretry: () => void } = $props();

	const line = $derived(saveLine(standing));
	const quiet = $derived(standing.kind === "saved" || standing.kind === "waiting" || standing.kind === "saving");
</script>

<span class="inline-flex items-center gap-1.5 text-xs {quiet ? 'text-muted-foreground' : 'text-destructive'}" aria-live="polite">
	{#if quiet}
		<span class="size-3.5 shrink-0">
			{#if standing.kind === "saving"}
				<Spinner size={14} aria-hidden="true" />
			{:else if standing.kind === "saved"}
				<Stitch size={14} />
			{/if}
		</span>
	{/if}
	{line}
</span>
{#if standing.kind === "failed" || standing.kind === "unknown"}
	<Button type="button" variant="secondary" size="sm" onclick={onretry}>Try again</Button>
{/if}
