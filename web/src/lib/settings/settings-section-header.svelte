<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import type { Snippet } from "svelte";

	let {
		id,
		title,
		count,
		badge,
		children,
	}: {
		id: string;
		title: string;
		count?: number;
		badge?: Snippet;
		children: Snippet;
	} = $props();
</script>

<div class="flex min-w-0 flex-col gap-0.5">
	<ActionGroup>
		<Heading {id} size="section">
			{title}
			{#if count !== undefined}
				<Metadata format="number">{count}</Metadata>
			{/if}
		</Heading>
		{@render badge?.()}
	</ActionGroup>
	<SupportingText>{@render children()}</SupportingText>
</div>
