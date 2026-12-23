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
		pending = false,
		open = $bindable(false),
		closeOnPick = true,
		empty = "No matches",
		onpick,
		control,
		picker,
		glyph,
		mark,
		value,
	}: {
		label: string;
		valueText?: string;
		options?: PickerOption[];
		placeholder?: string;
		editable?: boolean;
		pending?: boolean;
		open?: boolean;
		closeOnPick?: boolean;
		empty?: string;
		onpick?: (value: string) => void;
		control?: Snippet;
		picker?: Snippet<[Snippet<[Record<string, unknown>]>]>;
		glyph?: Snippet;
		mark?: Snippet<[PickerOption]>;
		value: Snippet;
	} = $props();
</script>

{#snippet trigger(props: Record<string, unknown>)}
	<Button
		{...props}
		variant="row"
		size="field"
		aria-label="{label}: {valueText ?? 'change'}"
		data-property={label}
		loading={pending}
	>
		{@render glyph?.()}
		{@render value()}
	</Button>
{/snippet}

<div class="relative flex min-h-7 items-start gap-1.5 py-0.5">
	<span
		class="mt-1 w-19.5 flex-none caption text-muted-foreground"
	>
		{label}
	</span>
	{#if control}
		{@render control()}
	{:else if editable && picker}
		{@render picker(trigger)}
	{:else if editable && options && placeholder !== undefined && onpick}
		<PropertyPicker
			{options}
			{placeholder}
			{empty}
			{closeOnPick}
			bind:open
			{onpick}
			{mark}
			{trigger}
		/>
	{:else}
		<span class="flex min-h-6 min-w-0 flex-1 items-center gap-1.75 py-0.5 text-md text-ink-900">
			{@render glyph?.()}
			{@render value()}
		</span>
	{/if}
</div>
