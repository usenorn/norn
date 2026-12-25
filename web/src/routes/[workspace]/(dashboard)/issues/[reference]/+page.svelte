<script lang="ts">
	import { afterNavigate } from "$app/navigation";
	import { page } from "$app/state";
	import IssueQueue from "#lib/issues/issue-queue.svelte";
	import { issuesPath } from "#lib/issues/listing.js";
	import { listReturn } from "#lib/issues/return-to-list.js";
	import IssueView from "./issue-view.svelte";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const splitWidth = 615;

	let workspaceWidth = $state(0);
	let expanded = $state(false);
	let showingDetails = $state(false);
	let shown = $state<"all" | "comments">("all");

	const reference = $derived(page.params.reference ?? "");
	const opened = $derived(data.opened.kind === "ready" ? data.opened.issue.id : reference);
	const docked = $derived(Boolean(data.queue) && !expanded);
	const backToList = $derived(
		listReturn(page.url, data.workspace.slug, issuesPath(data.workspace.slug))
	);

	afterNavigate(({ from }) => {
		if (!from?.params?.reference || !data.queue) expanded = false;
	});
</script>

<div class="issue-workspace" data-docked={docked} bind:clientWidth={workspaceWidth}>
	{#if data.queue}
		<IssueQueue
			scope={data}
			queue={data.queue}
			covered={workspaceWidth > 0 && workspaceWidth < splitWidth}
			current={reference}
			{expanded}
		/>
		{#if docked}
			<a href={backToList} tabindex="-1" class="issue-shade" aria-label="Return to queue"></a>
		{/if}
	{/if}
	{#key opened}
		<IssueView {data} {backToList} {docked} bind:expanded bind:showingDetails bind:shown />
	{/key}
</div>
