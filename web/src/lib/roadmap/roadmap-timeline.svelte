<script lang="ts">
	import { timelinePlacement, type RoadmapTimeline, type TimelineWindow } from "./public-roadmap";

	let { timeline, window }: { timeline: RoadmapTimeline | undefined; window: TimelineWindow } =
		$props();

	const placement = $derived(timelinePlacement(timeline, window));
</script>

{#if placement}
	<div class="relative my-1 h-px w-full border-t border-dashed border-line-strong" aria-hidden="true">
		{#if placement.kind === "span"}
			<div
				class="absolute -top-0.5 h-0.75 min-w-px bg-ink-600 before:absolute before:-top-0.5 before:h-1.75 before:w-px before:bg-ink-600 after:absolute after:right-0 after:-top-0.5 after:h-1.75 after:w-px after:bg-ink-600"
				style="left: {placement.offset}%; width: {placement.width}%"
			></div>
		{:else}
			<div
				class="absolute -top-1 size-2 -translate-x-1/2 rotate-45 rounded-xs bg-ink-700"
				style="left: {placement.offset}%"
			></div>
		{/if}
	</div>
{/if}
