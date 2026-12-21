<script lang="ts">
	import { provideShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import TaskListing from "#lib/tasks/task-listing.svelte";
	import type { MyTasksPageData } from "#lib/tasks/listing.server.js";
	import type { Team } from "#lib/team/teams.js";
	import type { WorkflowState } from "#lib/team/states.js";
	import IssueListing from "./issue-listing.svelte";
	import type { IssuesListingData, IssuesListingScope } from "./listing.js";

	let {
		scope,
		queue,
		current,
		covered,
		expanded,
	}: {
		scope: IssuesListingScope & { teams: Team[] | null; states: WorkflowState[] };
		queue:
			| { kind: "tasks"; listing: MyTasksPageData }
			| { kind: "issues"; listing: IssuesListingData; basePath: string };
		current: string;
		covered: boolean;
		expanded: boolean;
	} = $props();

	const shortcuts = provideShortcuts();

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
	{#if queue.kind === "tasks"}
		<TaskListing data={{ ...scope, ...queue.listing }} {current} />
	{:else}
		<IssueListing data={{ ...scope, ...queue.listing }} basePath={queue.basePath} {current} />
	{/if}
</div>
