<script lang="ts">
	import { Button } from "#lib/components/ui/button/index.js";
	import type { Snippet } from "svelte";
	import PropertyPicker, { type PickerOption } from "#lib/issues/property-picker.svelte";

	let {
		label,
		valueText,
		options,
		placeholder,
		editable = true,
		open = $bindable(false),
		closeOnPick = true,
		empty = "No matches",
		onpick,
		control,
		glyph,
		mark,
		value,
	}: {
		label: string;
		valueText?: string;
		options?: PickerOption[];
		placeholder?: string;
		editable?: boolean;
		open?: boolean;
		closeOnPick?: boolean;
		empty?: string;
		onpick?: (value: string) => void;
		control?: Snippet;
		glyph?: Snippet;
		mark?: Snippet<[PickerOption]>;
		value: Snippet;
	} = $props();
</script>

<div class="relative flex min-h-7 items-start gap-1.5 py-0.5">
	<span
		class="mt-1 w-19.5 flex-none caption text-muted-foreground"
	>
		{label}
	</span>
	{#if control}
		{@render control()}
	{:else if editable && options && placeholder !== undefined && onpick}
		<PropertyPicker
			{options}
			{placeholder}
			{empty}
			{closeOnPick}
			bind:open
			{onpick}
			{mark}
		>
			{#snippet trigger(props)}
				<Button
					{...props}
					variant="row"
					size="field"
					aria-label="{label}: {valueText ?? 'change'}"
					data-property={label}
				>
					{@render glyph?.()}
					{@render value()}
				</Button>
			{/snippet}
		</PropertyPicker>
	{:else}
		<span class="flex min-h-6 min-w-0 flex-1 items-center gap-1.75 py-0.5 text-md text-ink-900">
			{@render glyph?.()}
			{@render value()}
		</span>
	{/if}
</div>
