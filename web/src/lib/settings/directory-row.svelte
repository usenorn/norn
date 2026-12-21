<script lang="ts">
	import ChevronRight from "@lucide/svelte/icons/chevron-right";
	import type { Snippet } from "svelte";
	import Chisel, { type Glyph } from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import type { IconComponent } from "#lib/utils.js";

	let {
		title,
		description,
		compactDescription = false,
		value,
		glyph,
		icon: Icon,
		leading,
		trailing,
		detail,
		mark,
		href,
		onclick,
		disabled,
	}: {
		title: string;
		description?: string;
		compactDescription?: boolean;
		value?: string | number;
		glyph?: Glyph;
		icon?: IconComponent;
		leading?: Snippet;
		trailing?: Snippet;
		detail?: Snippet;
		mark?: Snippet;
		href?: string;
		onclick?: () => void;
		disabled?: boolean;
	} = $props();
</script>

<Button variant="row" size="directory" {href} {onclick} {disabled}>
	{#if leading}
		{@render leading()}
	{:else}
		<span class="grid size-8 place-items-center rounded-md bg-paper-3 text-ink-700">
			{#if mark}
				{@render mark()}
			{:else if glyph}
				<Chisel name={glyph} aria-hidden="true" />
			{:else if Icon}
				<Icon aria-hidden="true" />
			{/if}
		</span>
	{/if}
	<span class="flex min-w-0 flex-col gap-0.5">
		<span class="truncate font-semibold text-ink-900" {title}>{title}</span>
		{#if description}
			<Metadata size="label" class={compactDescription ? "truncate" : "truncate @max-[473px]:sr-only"} title={description}>{description}</Metadata>
		{/if}
		{@render detail?.()}
	</span>
	<span class="flex max-w-[32cqi] items-center gap-2">
		{#if trailing}
			{@render trailing()}
		{:else if value !== undefined}
			<Metadata size="label" format="number" class="truncate" title={String(value)}>{value}</Metadata>
		{/if}
	</span>
	<ChevronRight class="text-ink-400 motion-control group-hover/button:translate-x-0.5 motion-reduce:transform-none" aria-hidden="true" />
</Button>
