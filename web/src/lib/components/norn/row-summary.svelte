<script lang="ts">
	import type { Snippet } from "svelte";

	let {
		reference,
		due,
		late,
		assignee,
		children,
	}: {
		reference: string;
		due: string;
		late: boolean;
		assignee: string;
		children: Snippet;
	} = $props();
</script>

<span class="flex min-w-0 flex-1 flex-col gap-0.5 sm:block">
	{@render children()}
	<span class="truncate text-xs text-muted-foreground tabular-nums sm:hidden">
		{reference}
		{#if due}
			{#if late}
			<span class="mx-0.5 inline-block size-1.5 rounded-full bg-priority-urgent align-middle" aria-hidden="true"></span>
		{:else}
			·
		{/if}
		{due}
		{/if}
		{#if assignee}
			· {assignee}
		{/if}
	</span>
</span>
