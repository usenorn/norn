<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import DocTree from "./doc-tree.svelte";
	import { newDocPath, type DocTree as Tree } from "./docs";

	let {
		workspace,
		tree,
		currentId,
		size = "row",
		placement = "page",
	}: {
		workspace: string;
		tree: Tree;
		currentId?: string;
		size?: "row" | "touch";
		placement?: "page" | "sidebar";
	} = $props();
</script>

{#if tree.kind === "loading"}
	<LoadingStack label="Loading docs" class="gap-1.5">
		{#each [0, 1, 2, 3] as row (row)}
			<Skeleton class="h-6.75" />
		{/each}
	</LoadingStack>
{:else if tree.kind === "unavailable"}
	<LoadFailure resource="docs" retry source={keys.docs(page.data.workspace.id)} />
{:else if tree.kind === "empty" && placement === "sidebar"}
	<p class="px-2 text-xs text-muted-foreground">No docs yet.</p>
{:else if tree.kind === "empty"}
	<Empty.Root>
		<Illustration subject="spool" />
		<Empty.Header>
			<Empty.Title>No docs yet</Empty.Title>
			<Empty.Description>
				Write down what the team keeps having to explain — runbooks, decisions, how things work.
			</Empty.Description>
		</Empty.Header>
		<Empty.Content>
			<Button href={newDocPath(workspace)}>
				<Chisel name="add" />
				New doc
			</Button>
		</Empty.Content>
	</Empty.Root>
{:else}
	<DocTree {workspace} sections={tree.sections} docs={tree.docs} {currentId} {size} scope={placement} />
	{#if tree.partial}
		<p class="mt-3 px-2 text-xs text-muted-foreground">
			Only the most recently changed docs are listed here. Search to find the rest.
		</p>
	{/if}
{/if}
