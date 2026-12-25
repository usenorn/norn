<script lang="ts" module>
	export type PriorityPickerPlace = "field" | "dialog";
</script>

<script lang="ts">
	import { Button } from "#lib/components/ui/button/index.js";
	import PriorityIcon from "#lib/components/norn/priority-icon.svelte";
	import PropertyPicker, { type PickerOption } from "#lib/issues/property-picker.svelte";
	import { priorities, priorityLabel, type IssuePriority } from "./issues";

	let {
		chosen,
		place = "field",
		disabled = false,
		anchor,
		open = $bindable(false),
		onchange,
	}: {
		chosen: IssuePriority;
		place?: PriorityPickerPlace;
		disabled?: boolean;
		anchor?: HTMLElement;
		open?: boolean;
		onchange: (priority: IssuePriority) => void;
	} = $props();

	const options = $derived<PickerOption[]>(
		priorities.map((entry) => ({
			value: entry.value,
			label: entry.label,
			checked: entry.value === chosen,
		}))
	);
</script>

{#snippet trigger(props: Record<string, unknown>)}
	{#if place === "dialog"}
		<Button {...props} variant="property" size="property" {disabled}>
			<PriorityIcon priority={chosen} />
			{chosen === "none" ? "Priority" : priorityLabel(chosen)}
		</Button>
	{:else}
		<Button
			{...props}
			variant="row"
			size="field"
			aria-label="Priority: {priorityLabel(chosen)}"
			data-property="Priority"
			{disabled}
		>
			<PriorityIcon priority={chosen} />
			<span class="min-w-0 flex-1 truncate">{priorityLabel(chosen)}</span>
		</Button>
	{/if}
{/snippet}

<PropertyPicker
	{options}
	placeholder="Set priority…"
	class="w-49"
	{anchor}
	trigger={anchor ? undefined : trigger}
	bind:open
	onpick={(value) => onchange(value as IssuePriority)}
>
	{#snippet mark(option)}
		<PriorityIcon priority={option.value as IssuePriority} />
	{/snippet}
</PropertyPicker>
