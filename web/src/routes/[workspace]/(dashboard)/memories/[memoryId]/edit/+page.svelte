<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import MemoriesHeader from "#lib/memories/memories-header.svelte";
	import { OpenedDraft } from "#lib/memories/opened-draft.svelte.js";
	import MemoryDraftStatus from "#lib/memories/memory-draft-status.svelte";
	import { correctMemoryPreviewStates } from "./preview";
	import CorrectForm from "./correct-form.svelte";
	import type { PageProps } from "./$types";

	let { data, params }: PageProps = $props();

	const slug = $derived(data.workspace.slug);
	const preview = $derived(
		import.meta.env.DEV ? correctMemoryPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);
	const opened = new OpenedDraft(() => ({
		memoryId: params.memoryId,
		draft: preview?.draft ?? data.draft,
	}));
	const draft = $derived(opened.current);
</script>

<svelte:head>
	<title>Correct a memory · {data.workspace.name} · Norn</title>
</svelte:head>

<MemoriesHeader workspace={slug} title="Correct" />

<div class="flex-1 overflow-y-auto">
	<div class={indexBody({ layout: "editor" })}>
		{#if draft.kind !== "ready"}
			<MemoryDraftStatus {draft} workspace={slug} workspaceName={data.workspace.name} />
		{:else}
			<div class="flex flex-col gap-1">
				<Heading>Correct this memory</Heading>
				<SupportingText>
					A correction fixes what the memory says and keeps its history. When a new fact replaces it,
					supersede it instead.
				</SupportingText>
			</div>

			{#key draft.memory.id}
				<CorrectForm {data} memory={draft.memory} />
			{/key}
		{/if}
	</div>
</div>
