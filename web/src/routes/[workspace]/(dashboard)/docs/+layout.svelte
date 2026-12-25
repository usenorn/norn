<script lang="ts">
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import RepeatedIconSource from "#lib/components/norn/repeated-icon-source.svelte";
	import { docIcon } from "#lib/docs/doc-icon.svelte";
	import { afterNavigate } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import DocsTreePanel from "#lib/docs/docs-tree-panel.svelte";
	import { newDocPath } from "#lib/docs/docs.js";
	import { provideRetitledDocs } from "#lib/docs/retitled-docs.svelte.js";
	import { docsPreviewStates } from "./preview";
	import type { LayoutProps } from "./$types";

	let { data, children }: LayoutProps = $props();

	const retitled = provideRetitledDocs();

	afterNavigate(({ to }) => {
		if (!retitled.any || to?.route.id?.endsWith("/edit")) return;

		void retitled.settle(() => invalidate(keys.docs(data.workspace.id)));
	});

	const tree = $derived(
		(import.meta.env.DEV && page.route.id?.endsWith("/docs")
			? docsPreviewStates[page.url.searchParams.get("state") ?? ""]?.tree
			: undefined) ?? data.tree
	);
</script>

<RepeatedIconSource {...docIcon} />

<div class="@container/docs flex min-h-0 min-w-0 flex-1">
	<aside
		aria-label="All docs"
		class="hidden w-56 flex-none flex-col border-r border-line-default bg-paper-3 @min-[44rem]/docs:flex @min-[64rem]/docs:w-64"
	>
		<PageBar divided>
			<span class="flex-1 text-sm font-semibold text-foreground">All docs</span>
			<Button variant="ghost" size="sm" href={newDocPath(data.workspace.slug)}>
				<Chisel name="add" />
				New doc
			</Button>
		</PageBar>
		<div class="min-h-0 flex-1 overflow-y-auto px-2 py-3">
			<DocsTreePanel workspace={data.workspace.slug} {tree} currentId={page.params.docId} placement="sidebar" />
		</div>
	</aside>
	<div class="flex min-h-0 min-w-0 flex-1 flex-col">
		{@render children()}
	</div>
</div>
