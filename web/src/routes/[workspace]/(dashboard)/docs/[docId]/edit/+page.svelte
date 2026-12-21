<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Check from "@lucide/svelte/icons/check";
	import { page } from "$app/state";
	import { Button } from "#lib/components/ui/button/index.js";
	import DocEditor from "#lib/docs/doc-editor.svelte";
	import DocsHeader from "#lib/docs/docs-header.svelte";
	import { ancestry, docPath, docsPath } from "#lib/docs/docs.js";
	import { docEditPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const slug = $derived(data.workspace.slug);
	const preview = $derived(
		import.meta.env.DEV ? docEditPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);
	const editing = $derived(preview?.editing ?? data.editing);
	const doc = $derived(editing.kind === "ready" ? editing.doc : null);
	const known = $derived(data.tree.kind === "ready" ? data.tree.docs : []);
	const trail = $derived(doc ? [...ancestry(known, doc.id), doc] : []);
</script>

<svelte:head>
	<title>Editing {doc ? doc.title : "doc"} · {data.workspace.name} · Norn</title>
</svelte:head>

<DocsHeader workspace={slug} {trail} title="Editing">
	{#snippet actions()}
		{#if doc}
			<Button size="sm" href={docPath(slug, doc.id)}>
				<Check aria-hidden="true" />
				Done
			</Button>
		{/if}
	{/snippet}
</DocsHeader>

<div class="flex-1 overflow-y-auto">
	<div
		class={indexBody({ layout: "editor" })}
	>
		{#if editing.kind === "loading"}
			<Skeleton class="h-8 w-2/3" aria-busy="true" />
			<Skeleton class="h-80" aria-hidden="true" />
		{:else if editing.kind === "not_found"}
			<div class="flex flex-col gap-2">
				<Heading size="label">No doc here</Heading>
				<SupportingText>
					There is no doc at this address in {data.workspace.name}, or it is not shared with you.
				</SupportingText>
				<div>
					<Button variant="secondary" size="sm" href={docsPath(slug)}>All docs</Button>
				</div>
			</div>
		{:else if editing.kind === "unavailable" || !doc}
			<LoadFailure resource="the doc editor" retry />
		{:else}
			{#key doc.id}
				<DocEditor
					{doc}
					workspaceId={data.workspace.id}
					workspace={slug}
					shownSave={preview?.save}
					shownConflict={preview?.conflict}
				/>
			{/key}
		{/if}
	</div>
</div>
