<script lang="ts">
	import Notice from "#lib/components/norn/notice.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { memoryFailureMessage, memoryPath, type MemoryFailure } from "./memories";

	let {
		failure,
		title,
		retry,
		workspace,
		memoryId,
	}: {
		failure: MemoryFailure;
		title: string;
		retry: string;
		workspace: string;
		memoryId: string;
	} = $props();
</script>

{#if failure.kind === "stale"}
	<Notice variant="warning" title="Somebody changed this memory while you were writing">
		Nothing you wrote was saved over it. Read what it says now, then make your change again.
		{#snippet actions()}
			<Button variant="secondary" size="sm" href={retry} data-sveltekit-reload>Start from the latest</Button>
			<Button variant="ghost" size="sm" href={memoryPath(workspace, memoryId)}>Back to the memory</Button>
		{/snippet}
	</Notice>
{:else}
	<Notice variant="destructive" title={title}>
		{memoryFailureMessage(failure)}
	</Notice>
{/if}
