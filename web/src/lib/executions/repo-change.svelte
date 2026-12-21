<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import ExternalLink from "@lucide/svelte/icons/external-link";
	import CodeLinkPanel from "#lib/source-control/code-link-panel.svelte";
	import type { CodeLink } from "#lib/source-control/source-control.js";
	import {
		diffReach,
		diffStatLine,
		noDiffLine,
		publicationLine,
		publicationOf,
		pullRequestReach,
		reviewLinkLabel,
		type Execution,
		type ExecutionRepositoryChange,
	} from "./executions";

	let {
		execution,
		change,
		links,
		download,
		review,
	}: {
		execution?: Execution;
		change: ExecutionRepositoryChange;
		links: CodeLink[];
		download: string;
		review: string;
	} = $props();

	const reach = $derived(pullRequestReach(change, links));
	const publication = $derived(publicationOf(execution, change));
	const patch = $derived(diffReach(change));
	const commits = $derived(change.commits === 1 ? "1 commit" : `${change.commits} commits`);
</script>

<li class="flex min-w-0 flex-col gap-1.5 border-b border-line-subtle py-2.5 last:border-b-0">
	<div class="flex min-w-0 flex-wrap items-baseline gap-x-2.5 gap-y-1">
		<span class="font-mono text-xs text-ink-900">{change.repository}</span>
		<span class="font-mono text-2xs whitespace-nowrap text-muted-foreground">
			{commits} · {diffStatLine(change)}
		</span>
	</div>

	{#if change.branch}
		<p class="flex min-w-0 items-center gap-1.5">
			<Chisel name="branch" aria-hidden="true" class="size-3 shrink-0 text-muted-foreground" />
			<span class="min-w-0 font-mono text-2xs break-all text-muted-foreground">
				{change.branch}
			</span>
		</p>
	{/if}

	{#if publication.kind === "failed"}
		<p class="text-2xs break-words text-destructive">{publicationLine(publication)}</p>
	{:else if reach.kind === "linked"}
		<CodeLinkPanel links={[reach.link]} />
	{:else if reach.kind === "address"}
		<a
			href={reach.url}
			target="_blank"
			rel="noreferrer noopener"
			class="inline-flex min-w-0 items-center gap-1 text-xs break-all text-ink-900 underline underline-offset-2 hover:text-foreground"
		>
			{reach.url}
			<ExternalLink aria-hidden="true" class="size-3 shrink-0" />
		</a>
	{:else}
		<SupportingText size="micro">{publicationLine(publication)}</SupportingText>
	{/if}

	<div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
		<a href={review} class="text-xs text-ink-900 underline underline-offset-2 hover:text-foreground">
			{reviewLinkLabel(execution)}
		</a>

		{#if patch.kind === "available"}
			<a
				href={download}
				class="text-2xs text-muted-foreground underline underline-offset-2 hover:text-foreground"
			>
				Download the diff
			</a>
		{:else}
			<Metadata size="micro">{noDiffLine}</Metadata>
		{/if}
	</div>
</li>
