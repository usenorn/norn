<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import type { Snippet } from "svelte";
	import ArrowLeft from "@lucide/svelte/icons/arrow-left";
	import Folder from "@lucide/svelte/icons/folder";
	import Tags from "@lucide/svelte/icons/tags";
	import X from "@lucide/svelte/icons/x";
	import { Button } from "#lib/components/ui/button/index.js";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import PriorityIcon from "#lib/components/norn/priority-icon.svelte";
	import PropertyPicker from "#lib/issues/property-picker.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import LabelDot from "#lib/labels/label-dot.svelte";
	import {
		chosenCount,
		clearedLink,
		facetChips,
		facetLabelColor,
		facetOptions,
		type FacetCatalogue,
	} from "#lib/issues/facet-options.js";
	import { facetLabels, type FacetKind, type Facets } from "#lib/issues/facets.js";
	import type { LinkWith } from "#lib/issues/linking.js";

	let {
		facets,
		offered,
		catalogue,
		linkWith,
		open = $bindable(false),
		actions,
	}: {
		facets: Facets;
		offered: FacetKind[];
		catalogue: FacetCatalogue;
		linkWith: LinkWith;
		open?: boolean;
		actions?: Snippet;
	} = $props();

	let category = $state<FacetKind | null>(null);
	let search = $state("");

	const options = $derived(facetOptions(offered, catalogue, facets, category, search, linkWith));
	const chips = $derived(facetChips(offered, catalogue, facets));
	const chosen = $derived(chosenCount(offered, facets));
	const cleared = $derived(clearedLink(offered, linkWith));

	$effect(() => {
		if (!open) category = null;
	});

	function pick(value: string) {
		if (value === "") {
			category = null;

			return;
		}

		if (!category && offered.includes(value as FacetKind)) {
			category = value as FacetKind;
			open = true;
		}
	}
</script>

<PropertyPicker
	{options}
	bind:open
	bind:search
	placeholder={category
		? `Filter by ${facetLabels[category].toLowerCase()}…`
		: "Filter by property or value…"}
	class="w-59"
	empty="No matching property"
	onpick={pick}
>
	{#snippet trigger(props)}
		<Button {...props} variant="ghost">
			<Chisel name="filter" />
			<span class="@max-[720px]/register:sr-only">Filter</span>
		</Button>
	{/snippet}
	{#snippet shortcut()}
		<Kbd keys="F" />
	{/snippet}
	{#snippet mark(option)}
		{@const labelColor = facetLabelColor(catalogue, category, option.value)}
		{#if !category && search.trim() === ""}
			{#if option.value === "state"}
				<StatusIcon category="not_started" decorative />
			{:else if option.value === "assignee"}
				<Chisel name="teams" class="text-muted-foreground" aria-hidden="true" />
			{:else if option.value === "priority"}
				<PriorityIcon priority="high" />
			{:else if option.value === "label"}
				<Tags class="text-muted-foreground" aria-hidden="true" />
			{:else if option.value === "project"}
				<Folder class="text-muted-foreground" aria-hidden="true" />
			{:else}
				<Chisel name="due-date" class="text-muted-foreground" aria-hidden="true" />
			{/if}
		{:else if option.value === ""}
			<ArrowLeft class="text-muted-foreground" aria-hidden="true" />
		{:else if labelColor}
			<LabelDot color={labelColor} />
		{/if}
	{/snippet}
</PropertyPicker>

{#each chips as chip (chip.kind)}
	<span
		class="inline-flex h-control-sm shrink-0 items-center gap-1.5 rounded-option border border-line-default bg-card px-2 text-sm whitespace-nowrap text-foreground"
	>
		{#if chip.color}
			<LabelDot color={chip.color} />
		{/if}
		{chip.label}
		<a
			href={linkWith({ [chip.kind]: null })}
			aria-label="Remove the {facetLabels[chip.kind].toLowerCase()} filter"
			class="grid size-5 place-items-center rounded-check hover:bg-surface-hover"
		>
			<X class="size-3" aria-hidden="true" />
		</a>
	</span>
{/each}

{#if chosen > 1}
	<Button href={cleared} variant="ghost" size="sm">
		Clear all
	</Button>
{/if}

{@render actions?.()}
