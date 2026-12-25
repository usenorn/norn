<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import MemoriesHeader from "#lib/memories/memories-header.svelte";
	import { OpenedDraft } from "#lib/memories/opened-draft.svelte.js";
	import MemoryDraftStatus from "#lib/memories/memory-draft-status.svelte";
	import MemorySection from "#lib/memories/memory-section.svelte";
	import { memoryPath } from "#lib/memories/memories.js";
	import { supersedeMemoryPreviewStates } from "./preview";
	import SupersedeForm from "./supersede-form.svelte";
	import type { PageProps } from "./$types";

	let { data, params }: PageProps = $props();

	const slug = $derived(data.workspace.slug);
	const preview = $derived(
		import.meta.env.DEV ? supersedeMemoryPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);
	const opened = new OpenedDraft(() => ({
		memoryId: params.memoryId,
		draft: preview?.draft ?? data.draft,
	}));
	const draft = $derived(opened.current);
</script>

<svelte:head>
	<title>Supersede a memory · {data.workspace.name} · Norn</title>
</svelte:head>

<MemoriesHeader workspace={slug} title="Supersede" />

<div class="flex-1 overflow-y-auto">
	<div class={indexBody({ layout: "editor" })}>
		{#if draft.kind !== "ready"}
			<MemoryDraftStatus {draft} workspace={slug} workspaceName={data.workspace.name} />
		{:else}
			<div class="flex flex-col gap-1">
				<Heading>Record what replaces it</Heading>
				<SupportingText>
					The replacement is a new memory linked to this one. Once it is accepted, this one is kept as
					superseded and agents recall the replacement instead.
				</SupportingText>
			</div>

			<MemorySection title="It replaces">
				<a
					href={memoryPath(slug, draft.memory.id)}
					class="text-sm text-pretty break-words text-ink-900 underline-offset-2 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
				>
					{draft.memory.statement}
				</a>
			</MemorySection>

			{#key draft.memory.id}
				<SupersedeForm {data} memory={draft.memory} />
			{/key}
		{/if}
	</div>
</div>
