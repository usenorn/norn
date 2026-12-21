<script lang="ts">
	import { totalIssues, type IssueProgress } from "#lib/issues/board.js";
	import { progressLabel, scopeSegments } from "./projects";
	import { cn } from "#lib/utils.js";

	let { progress, label, class: className }: { progress: IssueProgress; label?: string; class?: string } = $props();

	const total = $derived(totalIssues(progress));
	const segments = $derived(scopeSegments(progress));
</script>

<span class={cn("flex min-w-0 items-center gap-2.5", className)}>
	<span
		class="flex h-1.5 min-w-0 flex-1 overflow-hidden rounded-xs bg-paper-3"
		role="progressbar"
		aria-valuenow={progress.complete}
		aria-valuemin={0}
		aria-valuemax={total || 1}
		aria-label="{progress.complete} of {total} done"
	>
		{#each segments as segment (segment.label)}
			<span
				class="block h-full"
				style:flex-grow={segment.count}
				style:background-color={`var(--${segment.token})`}
				title="{segment.count} {segment.label.toLowerCase()}"
			></span>
		{/each}
	</span>
	<span class="shrink-0 text-xs whitespace-nowrap text-muted-foreground tabular-nums">
		{label ?? progressLabel(progress)}
	</span>
</span>
