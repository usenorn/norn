<script lang="ts" module>
	export type PriorityPickerPlace = "field" | "row" | "dialog";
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
		subject,
		open = $bindable(false),
		onchange,
	}: {
		chosen: IssuePriority;
		place?: PriorityPickerPlace;
		disabled?: boolean;
		subject?: string;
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
	const triggerLabel = $derived(
		place === "row" && subject ? `Change priority on ${subject}` : `Priority: ${priorityLabel(chosen)}`
	);
</script>

<PropertyPicker
	{options}
	placeholder="Set priority…"
	class="w-49"
	bind:open
	onpick={(value) => onchange(value as IssuePriority)}
>
	{#snippet trigger(props)}
		{#if place === "dialog"}
			<Button {...props} variant="property" size="property" {disabled}>
				<PriorityIcon priority={chosen} />
				{chosen === "none" ? "Priority" : priorityLabel(chosen)}
			</Button>
		{:else}
			<Button
				{...props}
				variant="row"
				size={place}
				aria-label={triggerLabel}
				data-property={place === "field" ? "Priority" : undefined}
				{disabled}
			>
				<PriorityIcon priority={chosen} class={place === "row" ? "size-icon-row" : undefined} />
				{#if place === "field"}
					<span class="min-w-0 flex-1 truncate">{priorityLabel(chosen)}</span>
				{/if}
			</Button>
		{/if}
	{/snippet}
	{#snippet mark(option)}
		<PriorityIcon priority={option.value as IssuePriority} />
	{/snippet}
</PropertyPicker>
