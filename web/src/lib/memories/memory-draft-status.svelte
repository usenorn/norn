<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { memoriesPath, memoryPath, memoryStatusLabels, type MemoryDraft } from "./memories";

	let {
		draft,
		workspace,
		workspaceName,
	}: {
		draft: Exclude<MemoryDraft, { kind: "ready" }>;
		workspace: string;
		workspaceName: string;
	} = $props();
</script>

{#if draft.kind === "loading"}
	<Skeleton class="h-8 w-2/3" aria-busy="true" />
	<Skeleton class="h-80" aria-hidden="true" />
{:else if draft.kind === "not_found"}
	<div class="flex flex-col gap-2">
		<Heading size="label">No memory here</Heading>
		<SupportingText>
			There is no memory at this address in {workspaceName}, or it is not shared with you.
		</SupportingText>
		<div>
			<Button variant="secondary" size="sm" href={memoriesPath(workspace)}>All memories</Button>
		</div>
	</div>
{:else if draft.kind === "unavailable"}
	<LoadFailure resource="this memory" retry />
{:else}
	<Alert.Root>
		<Chisel name="private" />
		{#if draft.kind === "read_only"}
			<Alert.Title>You can read this memory</Alert.Title>
			<Alert.Description>Only its author, its contributors, and its maintainers can change it.</Alert.Description>
		{:else}
			<Alert.Title>This memory takes no more changes</Alert.Title>
			<Alert.Description>
				It is {memoryStatusLabels[draft.memory.status].toLowerCase()}. Record a new memory if something else
				holds now.
			</Alert.Description>
		{/if}
		<Alert.Action placement="below">
			<Button variant="secondary" size="sm" href={memoryPath(workspace, draft.memory.id)}>Back to the memory</Button>
		</Alert.Action>
	</Alert.Root>
{/if}
