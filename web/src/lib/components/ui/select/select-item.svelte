<script lang="ts">
	import { Select as SelectPrimitive } from "bits-ui";
	import CheckIcon from '@lucide/svelte/icons/check';
	import { cn, type WithoutChild } from "#lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		value,
		label,
		children: childrenProp,
		...restProps
	}: WithoutChild<SelectPrimitive.ItemProps> = $props();
</script>

<SelectPrimitive.Item
	bind:ref
	{value}
	data-slot="select-item"
	class={cn(
		"relative flex h-8.5 pointer-coarse:h-11 w-full cursor-default items-center gap-2 rounded-option pr-9 pl-3 text-md text-foreground outline-hidden transition-none select-none focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus:bg-surface-cursor focus:text-ink-900 data-highlighted:bg-surface-cursor data-highlighted:text-ink-900 data-[disabled]:pointer-events-none data-[disabled]:text-ink-300 *:[span]:last:flex *:[span]:last:items-center *:[span]:last:gap-2 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-icon-row",
		className
	)}
	{...restProps}
>
	{#snippet children({ selected, highlighted })}
		<span class="absolute end-3 flex size-3.5 items-center justify-center">
			{#if selected}
				<CheckIcon class="size-3.5 text-ink-600" aria-hidden="true" />
			{/if}
		</span>
		<span class="flex min-w-0 flex-1 gap-2 overflow-hidden whitespace-nowrap">
			{#if childrenProp}
				{@render childrenProp({ selected, highlighted })}
			{:else}
				{label || value}
			{/if}
		</span>
	{/snippet}
</SelectPrimitive.Item>
