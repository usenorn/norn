<script lang="ts">
	import Illustration from "#lib/components/norn/illustration.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { page } from "$app/state";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import DocsHeader from "#lib/docs/docs-header.svelte";
	import DocsTreePanel from "#lib/docs/docs-tree-panel.svelte";
	import { newDocPath } from "#lib/docs/docs.js";
	import { docsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const tree = $derived(
		(import.meta.env.DEV ? docsPreviewStates[page.url.searchParams.get("state") ?? ""]?.tree : undefined) ??
			data.tree
	);
</script>

<svelte:head>
	<title>Docs · {data.workspace.name} · Norn</title>
</svelte:head>

<DocsHeader workspace={data.workspace.slug}>
	{#snippet actions()}
		<Button size="sm" href={newDocPath(data.workspace.slug)} class="@min-[44rem]/docs:hidden">
			<Chisel name="add" />
			New doc
		</Button>
	{/snippet}
</DocsHeader>

<div class="flex-1 overflow-y-auto">
	<div class="px-2 py-3 pb-[calc(--spacing(10)+env(safe-area-inset-bottom))] @min-[44rem]/docs:hidden">
		<DocsTreePanel workspace={data.workspace.slug} {tree} size="touch" />
	</div>
	<div class="mx-auto hidden w-full max-w-180 px-4 py-10 @min-[44rem]/docs:block">
		{#if tree.kind === "ready"}
			<Empty.Root>
				<Illustration subject="review" />
				<Empty.Header>
					<Empty.Title>Pick a doc to read</Empty.Title>
					<Empty.Description>Choose a workspace, project or private doc from the sidebar.</Empty.Description>
				</Empty.Header>
			</Empty.Root>
		{:else if tree.kind !== "loading"}
			<DocsTreePanel workspace={data.workspace.slug} {tree} />
		{/if}
	</div>
</div>
