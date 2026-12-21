<script lang="ts">
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Bot from "@lucide/svelte/icons/bot";
	import Cog from "@lucide/svelte/icons/cog";
	import Plug from "@lucide/svelte/icons/plug";
	import { Button } from "#lib/components/ui/button/index.js";
	import {
		actorKindLabels,
		actorLabel,
		changeLine,
		readable,
		type ActivityEvent,
		type ActivityFeed,
	} from "#lib/activity/activity.js";
	import { moreFailedLine } from "#lib/api/listed.js";
	import type { ColumnPaging } from "#lib/issues/paging.js";

	let {
		feed,
		when,
		paging = { kind: "idle" },
		hideComments = false,
		emptyLine = "Nothing has happened yet.",
		onmore,
	}: {
		feed: ActivityFeed;
		when: (instant: string) => string;
		paging?: ColumnPaging;
		hideComments?: boolean;
		emptyLine?: string;
		onmore: () => void;
	} = $props();

	const ready = $derived(feed.kind === "ready" ? feed : null);
	const shown = $derived(
		(ready?.events ?? []).filter((event) => !hideComments || readable(event))
	);

	function marker(event: ActivityEvent) {
		if (event.actorKind === "agent") return Bot;
		if (event.actorKind === "token") return Plug;
		if (event.actorKind === "system") return Cog;

		return null;
	}
</script>

{#if feed.kind === "loading"}
	<Skeleton class="h-16" aria-busy="true" />
{:else if feed.kind === "unavailable"}
	<SupportingText>Couldn’t load the activity history.</SupportingText>
{:else if feed.kind === "empty" || shown.length === 0}
	<SupportingText>{emptyLine}</SupportingText>
{:else}
	<ol class="flex flex-col gap-3">
		{#each shown as event (event.id)}
			{@const Marker = marker(event)}
			<li class="flex flex-col gap-1 text-sm">
				<div class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
					<span class="flex items-center gap-1 font-medium text-ink-900">
						{#if Marker}
							<Marker
								class="size-3.5 shrink-0 text-muted-foreground"
								aria-label={actorKindLabels[event.actorKind]}
							/>
						{/if}
						{actorLabel(event)}
					</span>
					<Metadata format="number">
						<time datetime={event.createdAt}>{when(event.createdAt)}</time>
					</Metadata>
					{#if event.bulkActionId}
						<span class="caption text-ink-600">
							In bulk
						</span>
					{/if}
				</div>

				{#if event.changes.length === 1}
					<span class="text-ink-900">{changeLine(event.changes[0])}</span>
				{:else}
					<ul class="flex flex-col gap-0.5 list-disc pl-4 marker:text-muted-foreground">
						{#each event.changes as change (change.id)}
							<li class="text-ink-900">{changeLine(change)}</li>
						{/each}
					</ul>
				{/if}
			</li>
		{/each}
	</ol>

	{#if ready?.nextCursor || paging.kind === "unavailable"}
		<div class="flex flex-col items-start gap-2">
			{#if paging.kind === "unavailable"}
				<p role="status" class="text-sm text-muted-foreground">{moreFailedLine}</p>
			{/if}
			{#if ready?.nextCursor}
				<Button
					variant="secondary"
					size="sm"
					loading={paging.kind === "loading"}
					onclick={onmore}
				>
					Load more history
				</Button>
			{/if}
		</div>
	{/if}
{/if}
