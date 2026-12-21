<script lang="ts">
	import Chisel from "./chisel.svelte";
	import { cn } from "#lib/utils.js";
	import { priorityLabel, type IssuePriority } from "#lib/issues/issues.js";

	let {
		priority,
		withLabel = false,
		class: className,
	}: { priority: IssuePriority; withLabel?: boolean; class?: string } = $props();

	const tone = {
		urgent: "text-priority-urgent",
		high: "text-priority-high",
		medium: "text-priority-medium",
		low: "text-priority-low",
		none: "text-priority-none",
	};
</script>

{#snippet glyph()}
	{@const classes = cn("size-icon-toolbar shrink-0", tone[priority], className)}
	{#if priority === "none"}
		<svg viewBox="0 0 16 16" class={classes} role="img" aria-label={priorityLabel(priority)}>
			<path d="M3 8h10" stroke="currentColor" stroke-width="1.5" />
		</svg>
	{:else}
		<Chisel name="priority-{priority}" class={classes} aria-label={priorityLabel(priority)} />
	{/if}
{/snippet}

{#if withLabel}
	<span class="inline-flex items-center gap-1.5 text-md text-foreground">
		{@render glyph()}
		{priorityLabel(priority)}
	</span>
{:else}
	{@render glyph()}
{/if}
