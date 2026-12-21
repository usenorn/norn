<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import ArrowLeft from "@lucide/svelte/icons/arrow-left";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Progress } from "#lib/components/ui/progress/index.js";
	import RoadmapItemList from "./roadmap-item-list.svelte";
	import RoadmapStatus from "./roadmap-status.svelte";
	import {
		progressLabel,
		timelineLabel,
		timelineWindow,
		type PublicRoadmapItem,
	} from "./public-roadmap";

	let {
		roadmapTitle,
		item,
		entryHref,
		roadmapHref,
	}: {
		roadmapTitle: string;
		item: PublicRoadmapItem;
		entryHref: (id: string) => string;
		roadmapHref: string;
	} = $props();

	const dates = $derived(timelineLabel(item.timeline));
	const progress = $derived(progressLabel(item.progress));
	const window = $derived(item.issues ? timelineWindow(item.issues) : undefined);
</script>

<article class="flex flex-col gap-8">
	<header class="flex flex-col gap-3">
		<a
			href={roadmapHref}
			class="inline-flex min-w-0 items-center gap-1.5 self-start rounded-sm text-sm text-muted-foreground hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
		>
			<ArrowLeft class="size-3.5 shrink-0" aria-hidden="true" />
			<span class="break-words">{roadmapTitle}</span>
		</a>
		<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
			<Heading as="h1" size="title" class="min-w-0">
				{item.title}
			</Heading>
			{#if item.status}
				<RoadmapStatus status={item.status} />
			{/if}
		</div>
	</header>

	{#if dates || progress}
		<dl class="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-sm">
			{#if dates}
				<dt class="text-muted-foreground">Timeline</dt>
				<dd class="text-ink-900 tabular-nums">{dates}</dd>
			{/if}
			{#if progress && item.progress !== undefined}
				<dt class="text-muted-foreground">Progress</dt>
				<dd class="flex items-center gap-2 text-ink-900 tabular-nums">
					<Progress value={item.progress} class="w-24" aria-hidden="true" />
					<span>{progress}</span>
				</dd>
			{/if}
		</dl>
	{/if}

	{#if item.description}
		<p class="text-base leading-normal break-words whitespace-pre-line text-ink-900">
			{item.description}
		</p>
	{/if}

	{#if item.issues}
		<section class="flex flex-col gap-2" aria-labelledby="entry-issues">
			<h2 id="entry-issues"><Eyebrow class="text-ink-600">Issues</Eyebrow></h2>
			{#if item.issues.length > 0}
				<RoadmapItemList items={item.issues} {entryHref} {window} />
			{:else}
				<SupportingText>No issues are shared for this project yet.</SupportingText>
			{/if}
		</section>
	{/if}
</article>
