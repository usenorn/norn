<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import type { Snippet } from "svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import ThreadIcon from "#lib/components/norn/thread-icon.svelte";
	import { memoriesPath } from "./memories";

	let {
		workspace,
		title,
		actions,
	}: {
		workspace: string;
		title?: string;
		actions?: Snippet;
	} = $props();

	const crumb =
		"relative min-w-0 truncate text-md font-medium tracking-snug whitespace-nowrap text-muted-foreground motion-control hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring pointer-coarse:after:absolute pointer-coarse:after:-inset-3";
</script>

<PageBar divided>
		<ThreadIcon name="history" />
		<nav aria-label="Breadcrumbs" class="flex min-w-0 flex-1 items-center gap-2">
			{#if title === undefined}
				<Heading as="h1">Memories</Heading>
			{:else}
				<a href={memoriesPath(workspace)} class="{crumb} shrink-0">Memories</a>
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
