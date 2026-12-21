<script lang="ts" module>
	import { cn } from "#lib/utils.js";
	import { fieldFrame } from "../input/input.svelte";

	export const selectFrame = cn(fieldFrame, "cursor-pointer pr-9 text-left whitespace-nowrap select-none data-[size=default]:h-control-md data-[size=sm]:h-control-sm");
	export const selectCaret = "pointer-events-none absolute top-1/2 right-2.75 size-icon-row -translate-y-1/2 text-muted-foreground";
</script>

<script lang="ts">
	import { Select as SelectPrimitive } from "bits-ui";
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import type { WithoutChild } from "#lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		children,
		size = "default",
		"aria-required": required,
		...restProps
	}: WithoutChild<SelectPrimitive.TriggerProps> & {
		size?: "sm" | "default";
	} = $props();
</script>

<SelectPrimitive.Trigger
	bind:ref
	data-slot="select-trigger"
	data-size={size}
	class={cn(
		selectFrame,
		"relative flex items-center gap-2 data-placeholder:text-muted-foreground data-open:border-ring pointer-coarse:after:absolute pointer-coarse:after:inset-x-0 pointer-coarse:after:min-h-11",
		className
	)}
	{...restProps}
>
	<span data-slot="select-value" class="block min-w-0 truncate">
		{@render children?.()}
	</span>
	{#if required === true || required === "true"}
		<span class="sr-only">Required</span>
	{/if}
	<ChevronDownIcon class={selectCaret} aria-hidden="true" />
</SelectPrimitive.Trigger>
