<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { runChanges } from "./changes.remote";
	import { changeLabel, detailPairs } from "./directory";

	let { workspaceId, runId }: { workspaceId: string; runId: string } = $props();

	const asked = $derived(runChanges({ workspaceId, runId }));
</script>

<div class="border-t border-line-subtle px-4 py-3">
	{#if asked.error}
		<div class="flex flex-wrap items-center gap-3" role="alert">
			<SupportingText size="caption">What this run changed could not be loaded.</SupportingText>
			<Button variant="secondary" size="sm" loading={asked.loading} onclick={() => asked.refresh()}>
				Try again
			</Button>
		</div>
	{:else if !asked.current}
		<div class="flex flex-col gap-2" aria-busy="true" aria-label="Loading what this run changed">
			<Skeleton class="h-4 w-64 max-w-full" />
			<Skeleton class="h-4 w-48 max-w-full" />
		</div>
	{:else if asked.current.length === 0}
		<SupportingText size="caption">This run changed nothing in the workspace.</SupportingText>
	{:else}
		<ul class="flex flex-col gap-2">
			{#each asked.current as change (change.id)}
				<li class="flex flex-wrap items-baseline gap-x-2 text-sm">
					<span class="text-ink-900">{changeLabel(change.kind)}</span>
					<Metadata>{change.subject}</Metadata>
					{#each detailPairs(change) as [key, value] (key)}
						<Metadata>{key}: {value}</Metadata>
					{/each}
				</li>
			{/each}
		</ul>
	{/if}
</div>
