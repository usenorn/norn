<script lang="ts" generics="T">
	import { Button } from "#lib/components/ui/button/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import type { Snippet } from "svelte";

	let {
		heading,
		note,
		items,
		shown = 25,
		line,
	}: {
		heading: string;
		note: string;
		items: T[];
		shown?: number;
		line: Snippet<[T]>;
	} = $props();

	const revealedAtOnce = 200;

	let revealed = $state(0);

	const visible = $derived(items.slice(0, shown + revealed));
	const hidden = $derived(items.length - visible.length);
</script>

<section class="flex flex-col gap-2">
	<div class="flex flex-col gap-0.5">
		<Heading as="h3" size="small">
			{heading}
			<Metadata format="number">{items.length}</Metadata>
		</Heading>
		<SupportingText>{note}</SupportingText>
	</div>

	{#if items.length === 0}
		<SupportingText>Nothing.</SupportingText>
	{:else}
		<ul class="flex flex-col gap-1 rounded-md border border-line-subtle bg-paper-0 p-3">
			{#each visible as item, index (index)}
				<li class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
					{@render line(item)}
				</li>
			{/each}
		</ul>

		{#if hidden > 0}
			<div>
				<Button
					variant="link" size="inline"
					onclick={() => (revealed += revealedAtOnce)}
				>
					{hidden > revealedAtOnce ? `Show ${revealedAtOnce} more of ${hidden}` : `Show the other ${hidden}`}
				</Button>
			</div>
		{/if}
	{/if}
</section>
