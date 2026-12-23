<script lang="ts">
	import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
	import { selectCaret, selectFrame } from "#lib/components/ui/select/select-trigger.svelte";
	import type { Snippet } from "svelte";
	import PropertyPicker, { type PickerOption } from "#lib/issues/property-picker.svelte";
	import { cn } from "#lib/utils.js";

	let {
		options,
		label,
		placeholder,
		disabled = false,
		empty,
		search = $bindable(""),
		filter = true,
		mark,
		onpick,
		...field
	}: {
		options: PickerOption[];
		label: string;
		placeholder: string;
		disabled?: boolean;
		empty?: string;
		search?: string;
		filter?: boolean;
		mark?: Snippet<[PickerOption]>;
		onpick: (value: string) => void;
		[attribute: string]: unknown;
	} = $props();

	let open = $state(false);

	function openOnArrow(event: KeyboardEvent) {
		if (open || (event.key !== "ArrowDown" && event.key !== "ArrowUp")) return;

		event.preventDefault();
		open = true;
	}
</script>

<PropertyPicker {options} {placeholder} {empty} {filter} {mark} {onpick} align="end" bind:open bind:search>
	{#snippet trigger(props)}
		<button
			{...field}
			{...props}
			id={(field.id ?? props.id) as string}
			type="button"
			data-size="default"
			{disabled}
			class={cn(selectFrame, "relative flex items-center")}
			onkeydown={(event) => {
				openOnArrow(event);
				(props.onkeydown as ((event: KeyboardEvent) => void) | undefined)?.(event);
			}}
		>
			<span class="block min-w-0 truncate">{label}</span>
			<ChevronDownIcon class={selectCaret} aria-hidden="true" />
		</button>
	{/snippet}
</PropertyPicker>
