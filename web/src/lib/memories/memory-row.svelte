<script lang="ts">
	import type { Snippet } from "svelte";
	import Pill from "#lib/components/norn/pill.svelte";
	import type { ProjectSummary } from "#lib/projects/projects.js";
	import {
		memoryBasisLabels,
		memoryKindLabels,
		memoryPath,
		memoryStatusLabels,
		memoryStatusTones,
		scopeLine,
		sharedWithLine,
		type Memory,
	} from "./memories";

	let {
		memory,
		workspace,
		projects,
		actions,
		showStatus = true,
	}: { memory: Memory; workspace: string; projects: ProjectSummary[]; showStatus?: boolean; actions?: Snippet } = $props();
</script>

<div class="flex min-w-0 flex-col">
	<a
		href={memoryPath(workspace, memory.id)}
		class="flex min-w-0 flex-col gap-1.5 px-4 py-3 motion-row hover:bg-accent focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring sm:flex-row sm:items-center sm:gap-3"
	>
		<span class="min-w-0 flex-1 text-issue text-pretty wrap-anywhere text-foreground">{memory.statement}</span>
		<span class="flex min-w-0 flex-wrap items-center sm:w-[42%] sm:flex-none gap-x-2 gap-y-1 text-xs text-muted-foreground">
			<span>{memoryKindLabels[memory.kind]}</span>
			<span aria-hidden="true">·</span>
			<span class="max-w-60 truncate">{scopeLine(memory, projects)}</span>
			<span aria-hidden="true">·</span>
			<span class="max-w-40 truncate"><span class="sr-only">Shared with </span>{sharedWithLine(memory.audience, projects)}</span>
			{#if memory.basis === "inference"}
				<span aria-hidden="true">·</span>
				<span>{memoryBasisLabels[memory.basis]}</span>
			{/if}
			{#if showStatus}
				<Pill tone={memoryStatusTones[memory.status]}>{memoryStatusLabels[memory.status]}</Pill>
			{/if}
		</span>
	</a>
	{#if actions}
		<div class="px-3 pb-2.5">
			{@render actions()}
		</div>
	{/if}
</div>
