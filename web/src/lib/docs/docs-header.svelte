<script lang="ts">
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import type { Snippet } from "svelte";
	import ThreadIcon from "#lib/components/norn/thread-icon.svelte";
	import type { DocSummary } from "./docs";
	import { docPath, docsPath } from "./docs";

	let {
		workspace,
		trail = [],
		title,
		actions,
	}: {
		workspace: string;
		trail?: Pick<DocSummary, "id" | "title">[];
		title?: string;
		actions?: Snippet;
	} = $props();

	const crumb =
		"relative min-w-0 truncate text-md font-medium tracking-snug whitespace-nowrap text-muted-foreground motion-control hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring pointer-coarse:after:absolute pointer-coarse:after:-inset-3";
</script>

<PageBar divided>
	<ThreadIcon name="logs" />
	<nav aria-label="Breadcrumbs" class="flex min-w-0 flex-1 items-center gap-2">
		{#if title === undefined}
			<Heading as="h1">Docs</Heading>
		{:else}
			<a href={docsPath(workspace)} class="{crumb} shrink-0">Docs</a>
			{#each trail as ancestor (ancestor.id)}
				<span class="hidden text-md text-muted-foreground sm:inline" aria-hidden="true">/</span>
				<a href={docPath(workspace, ancestor.id)} class="{crumb} hidden max-w-40 sm:block">{ancestor.title}</a>
			{/each}
			<span class="text-md text-muted-foreground" aria-hidden="true">/</span>
			<Heading as="h1" class="min-w-0 truncate">{title}</Heading>
		{/if}
	</nav>
	{#if actions}
		<span class="ml-auto flex shrink-0 items-center gap-1.5">
			{@render actions()}
		</span>
	{/if}
</PageBar>
