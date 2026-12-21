<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import type { Snippet } from "svelte";

	let {
		title,
		description,
		emptyLine,
		empty,
		actions,
		children,
	}: {
		title: string;
		description: string;
		emptyLine: string;
		empty: boolean;
		actions?: Snippet;
		children?: Snippet;
	} = $props();
</script>

<section class="grid min-w-0 gap-3 sm:grid-cols-[minmax(0,1fr)_auto]">
	<div class="min-w-0">
		<Heading size="small">{title}</Heading>
		<p class="mt-0.5 text-xs leading-normal text-muted-foreground text-pretty">{description}</p>
	</div>
	{#if actions}
		<div class="flex flex-wrap gap-2 sm:row-span-2 sm:justify-end">
			{@render actions()}
		</div>
	{/if}
	<div class="min-w-0 sm:col-span-2">
		{#if !empty && children}
			{@render children()}
		{:else}
			<SupportingText size="caption">{emptyLine}</SupportingText>
		{/if}
	</div>
</section>
