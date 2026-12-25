<script lang="ts">
	import { SvelteSet } from "svelte/reactivity";
	import SidebarBranch from "#lib/components/norn/sidebar-branch.svelte";
	import SidebarItem from "#lib/components/norn/sidebar-item.svelte";
	import SidebarSection from "#lib/components/norn/sidebar-section.svelte";
	import { admitted } from "#lib/layout/first-rows.js";
	import { RowBudget } from "#lib/layout/row-budget.svelte.js";
	import DocIcon from "./doc-icon.svelte";
	import { useRetitledDocs } from "./retitled-docs.svelte.js";
	import { ancestry, docPath, type DocNode, type DocSection, type DocOutlineItem } from "./docs";

	let {
		workspace,
		sections,
		docs,
		currentId,
		size = "row",
		scope,
	}: {
		workspace: string;
		sections: DocSection[];
		docs: DocOutlineItem[];
		currentId?: string;
		size?: "row" | "touch";
		scope: string;
	} = $props();

	const rowSkipping = {
		row: "*:[content-visibility:auto] *:[contain-intrinsic-block-size:auto_var(--spacing-control-md)]",
		touch: "*:[content-visibility:auto] *:[contain-intrinsic-block-size:auto_--spacing(11)]",
	};

	const retitled = useRetitledDocs();
	const toggled = new SvelteSet<string>();
	const opened = $derived(new Set(currentId ? ancestry(docs, currentId).map((doc) => doc.id) : []));

	let width = $state(0);

	const budget = new RowBudget({
		first: 100,
		step: 200,
		total: () => docs.length,
		visible: () => width > 0,
	});

	const shownSections = $derived.by(() => {
		if (budget.whole) return sections;

		const admits = admitted(
			sections.map((section) => section.nodes.length),
			budget.rows
		);

		return sections.map((section, at) => ({ ...section, nodes: section.nodes.slice(0, admits[at]) }));
	});

	function expanded(docId: string): boolean {
		return opened.has(docId) !== toggled.has(docId);
	}

	function toggle(docId: string) {
		if (toggled.has(docId)) toggled.delete(docId);
		else toggled.add(docId);
	}
</script>

{#snippet branch(nodes: DocNode[])}
	<ul class="flex flex-col {rowSkipping[size]}">
		{#each budget.whole ? nodes : nodes.slice(0, budget.rows) as node (node.doc.id)}
			<li>
				{#if node.children.length > 0}
					<SidebarBranch
						id="doc-tree-{scope}-{node.doc.id}"
						href={docPath(workspace, node.doc.id)}
						label={retitled.titleOf(node.doc)}
						icon={DocIcon}
						active={node.doc.id === currentId}
						expanded={expanded(node.doc.id)}
						ontoggle={() => toggle(node.doc.id)}
						{size}
					>
						<div class="pl-3">
							{@render branch(node.children)}
						</div>
					</SidebarBranch>
				{:else}
					<SidebarItem
						href={docPath(workspace, node.doc.id)}
						label={retitled.titleOf(node.doc)}
						icon={DocIcon}
						active={node.doc.id === currentId}
						{size}
					/>
				{/if}
			</li>
		{/each}
	</ul>
{/snippet}

<nav aria-label="Docs" bind:clientWidth={width} class="flex min-w-0 flex-col">
	{#each shownSections as section (section.key)}
		<SidebarSection label={section.title} class="first:mt-0" />
		{@render branch(section.nodes)}
	{/each}
</nav>
