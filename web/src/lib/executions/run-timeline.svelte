<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { moreFailedLine } from "#lib/api/listed.js";
	import { atClock, onDateAndTime } from "#lib/time.js";
	import { actorLine, eventLabel, eventLine, type ExecutionEvent } from "./executions";

	let {
		timeline,
		newest,
		timezone,
		more,
		loading,
		failed,
		onmore,
	}: {
		timeline: ExecutionEvent[];
		newest: ExecutionEvent[];
		timezone: string;
		more: boolean;
		loading: boolean;
		failed: boolean;
		onmore: () => void;
	} = $props();
</script>

{#snippet entries(events: ExecutionEvent[])}
	<ol class="flex min-w-0 flex-col">
		{#each events as event (event.id)}
			<li class="flex min-w-0 items-baseline gap-2.5 border-b border-line-subtle py-1.5 last:border-b-0">
				<time
					class="w-12 flex-none tabular-nums text-2xs text-muted-foreground"
					datetime={event.occurredAt}
					title={onDateAndTime(event.occurredAt, timezone)}
				>
					{atClock(event.occurredAt, timezone)}
				</time>
				<span class="w-16 flex-none caption text-muted-foreground">
					{eventLabel(event.kind)}
				</span>
				<span class="min-w-0 flex-1 text-xs leading-normal break-words text-ink-900 text-pretty">
					{eventLine(event)}
				</span>
				<span class="hidden flex-none text-2xs text-muted-foreground sm:inline">
					{actorLine(event)}
				</span>
			</li>
		{/each}
	</ol>
{/snippet}

<section class="flex min-w-0 flex-col gap-2" aria-label="Timeline">
	<Eyebrow rule>Timeline</Eyebrow>

	{#if timeline.length === 0}
		<p class="py-2 text-xs text-muted-foreground">Nothing has happened yet.</p>
	{:else}
		{@render entries(timeline)}
	{/if}

	{#if more}
		<div class="flex flex-wrap items-center gap-2 pt-1">
			<Button variant="ghost" size="sm" {loading} onclick={onmore}>
				{failed ? "Try again" : "Read on"}
			</Button>
			{#if failed}
				<ControlFailure line={moreFailedLine} />
			{/if}
		</div>
	{/if}

	{#if newest.length > 0}
		<Metadata size="micro">Latest</Metadata>
		{@render entries(newest)}
	{/if}
</section>
