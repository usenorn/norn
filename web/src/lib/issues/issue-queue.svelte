<script lang="ts">
	import { provideShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import TaskListing from "#lib/tasks/task-listing.svelte";
	import Retry from "#lib/components/norn/retry.svelte";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { handedOver, type IssueQueue } from "./queue.js";
	import type { Team } from "#lib/team/teams.js";
	import type { WorkflowState } from "#lib/team/states.js";
	import IssueListing from "./issue-listing.svelte";
	import type { IssuesListingScope } from "./listing.js";

	let {
		scope,
		queue,
		current,
		covered,
		expanded,
	}: {
		scope: IssuesListingScope & { teams: Team[] | null; states: WorkflowState[] };
		queue: { from: string; listing: IssueQueue | null | Promise<IssueQueue | null> };
		current: string;
		covered: boolean;
		expanded: boolean;
	} = $props();

	const shortcuts = provideShortcuts();

	type Shown = { from: string; queue: IssueQueue | null };

	let arrived = $state.raw<Shown | null>(null);

	const shown = $derived.by((): Shown | null => {
		if (!(queue.listing instanceof Promise)) return { from: queue.from, queue: queue.listing };
		if (arrived?.from === queue.from) return arrived;

		const handed = handedOver(queue.from);

		return handed && { from: queue.from, queue: handed };
	});

	$effect(() => {
		const { from, listing } = queue;

		if (!(listing instanceof Promise)) return;

		let current = true;

		void listing.then((read) => {
			if (current) arrived = { from, queue: read };
		});

		return () => (current = false);
	});

	function routeKey(event: KeyboardEvent) {
		if (event.defaultPrevented) return;
		if (shortcuts.handle(event)) event.stopPropagation();
	}
</script>

<div
	class="issue-queue"
	hidden={expanded}
	inert={covered}
	{@attach (node) => {
		node.addEventListener("keydown", routeKey);
		return () => node.removeEventListener("keydown", routeKey);
	}}
>
	{#if !shown}
		<div class="flex flex-col gap-1.5 p-3.5" aria-busy="true" aria-label="Loading the list">
			{#each [0, 1, 2, 3, 4] as row (row)}
				<Skeleton class="h-7.5" />
			{/each}
		</div>
	{:else if !shown.queue}
		<Empty.Root variant="inline">
			<Empty.Title>Couldn’t load the list</Empty.Title>
			<Retry />
		</Empty.Root>
	{:else if shown.queue.kind === "tasks"}
		<TaskListing data={{ ...scope, ...shown.queue.listing }} {current} />
	{:else}
		<IssueListing
			data={{ ...scope, ...shown.queue.listing }}
			basePath={shown.queue.basePath}
			{current}
		/>
	{/if}
</div>
