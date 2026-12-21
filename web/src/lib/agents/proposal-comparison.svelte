<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Markdown from "#lib/issues/markdown.svelte";

	let {
		now,
		proposed,
		empty,
	}: {
		now: string;
		proposed: string;
		empty: string;
	} = $props();
</script>

<div class="grid gap-2 sm:grid-cols-2">
	<div class="flex min-w-0 flex-col gap-0.5">
		<Eyebrow class="text-ink-600">Now</Eyebrow>
		<div role="group" aria-label="Current version" class="min-w-0 overflow-x-auto rounded-md bg-paper-2 p-2">
			{#if now}
				<Markdown source={now} />
			{:else}
				<Metadata size="label">{empty}</Metadata>
			{/if}
		</div>
	</div>
	<div class="flex min-w-0 flex-col gap-0.5">
		<Eyebrow class="text-ink-600">Proposed</Eyebrow>
		<div role="group" aria-label="Proposed version" class="min-w-0 overflow-x-auto rounded-md bg-paper-2 p-2">
			<Markdown source={proposed} />
		</div>
	</div>
</div>
