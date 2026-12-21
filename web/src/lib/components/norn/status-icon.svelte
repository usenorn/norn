<script lang="ts">
	import Chisel from "./chisel.svelte";
	import { cn } from "#lib/utils.js";
	import { categoryLabels, type StateCategory } from "#lib/team/states.js";

	let {
		category,
		name,
		withLabel = false,
		decorative = false,
		class: className,
	}: {
		category: StateCategory;
		name?: string;
		withLabel?: boolean;
		decorative?: boolean;
		class?: string;
	} = $props();

	const tone = {
		not_started: "text-status-not-started",
		active: "text-status-active",
		complete: "text-status-complete",
		abandoned: "text-status-abandoned",
	};

	const glyph = $derived(category === "not_started" ? "not-started" : category);
	const label = $derived(name ?? categoryLabels[category]);
</script>

{#if withLabel}
	<span class={cn("inline-flex items-center gap-1.5 text-md text-foreground", className)}>
		<Chisel name={glyph} class="size-icon-row shrink-0 {tone[category]}" aria-hidden="true" />
		{label}
	</span>
{:else if decorative}
	<Chisel name={glyph} class={cn("size-icon-row shrink-0", tone[category], className)} aria-hidden="true" />
{:else}
	<Chisel name={glyph} class={cn("size-icon-row shrink-0", tone[category], className)} aria-label={label} />
{/if}
