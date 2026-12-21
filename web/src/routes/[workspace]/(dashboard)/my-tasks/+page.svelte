<script lang="ts">
	import { page } from "$app/state";
	import TaskListing from "#lib/tasks/task-listing.svelte";
	import { myTasksPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? myTasksPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);
</script>

<svelte:head><title>My tasks · Norn</title></svelte:head>

<div class="issue-workspace">
	<TaskListing {data} {preview} />
</div>
