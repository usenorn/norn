<script lang="ts">
	import Notice from "#lib/components/norn/notice.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { memoryFailureMessage, memoryPath, type MemoryWriteFailure } from "./memories";

	let {
		failure,
		title,
		retry,
		workspace,
		memoryId,
		overwrite,
		busy,
		onoverwrite,
	}: {
		failure: MemoryWriteFailure;
		title: string;
		retry: string;
		workspace: string;
		memoryId: string;
		overwrite: string;
		busy: boolean;
		onoverwrite: (version: number) => void;
	} = $props();
</script>

{#if failure.kind === "overtaken"}
	{@const now = failure.now}
	<Notice variant="warning" title="Somebody changed this memory while you were writing">
		What you wrote is still here, and nothing was saved over their change. It now says: “{now.statement}”
		{#snippet actions()}
			<Button variant="secondary" size="sm" loading={busy} onclick={() => onoverwrite(now.version)}>
				{overwrite}
			</Button>
			<Button variant="ghost" size="sm" href={memoryPath(workspace, memoryId)} target="_blank">
				Read theirs in a new tab
			</Button>
		{/snippet}
	</Notice>
{:else if failure.kind === "stale"}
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
