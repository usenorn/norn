<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import ReviewList from "#lib/components/norn/review-list.svelte";
	import { outcomeLabel, resourceLabel, type ImportPreviewLine } from "./imports";

	let {
		heading,
		note,
		lines,
		shown = 25,
	}: {
		heading: string;
		note: string;
		lines: ImportPreviewLine[];
		shown?: number;
	} = $props();
</script>

<ReviewList {heading} {note} items={lines} {shown}>
	{#snippet line(item: ImportPreviewLine)}
		<Metadata format="code">{resourceLabel(item.resource)}</Metadata>
		<span class="text-sm text-ink-900">{item.subject ?? item.externalId ?? "—"}</span>
		<Metadata>{outcomeLabel(item.outcome)}</Metadata>
		{#if item.detail}
			<span class="text-xs text-muted-foreground text-pretty">{item.detail}</span>
		{/if}
	{/snippet}
</ReviewList>
