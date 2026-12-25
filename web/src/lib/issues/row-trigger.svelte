<script lang="ts">
	import type { Snippet } from "svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import type { RowEdit, RowEditable } from "./row-editing.js";

	let {
		property,
		reference,
		disabled = false,
		onedit,
		children,
	}: {
		property: RowEditable;
		reference: string;
		disabled?: boolean;
		onedit: RowEdit;
		children: Snippet;
	} = $props();

	const names: Record<RowEditable, string> = {
		priority: "priority",
		state: "status",
		labels: "labels",
		assignee: "assignee",
	};
</script>

<Button
	variant="row"
	size={property === "labels" ? "labels" : "row"}
	aria-label="Change {names[property]} on {reference}"
	aria-haspopup="dialog"
	aria-expanded="false"
	{disabled}
	onclick={(event: MouseEvent & { currentTarget: HTMLElement }) =>
		onedit(property, event.currentTarget)}
>
	{@render children()}
</Button>
