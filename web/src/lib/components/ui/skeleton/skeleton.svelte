<script lang="ts">
	import { cn, type WithoutChildren } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		as = "div",
		ref = $bindable(null),
		class: className,
		...restProps
	}: WithoutChildren<HTMLAttributes<HTMLElement>> & { as?: "div" | "span" | "li"; ref?: HTMLElement | null } = $props();
</script>

<svelte:element
	this={as}
	bind:this={ref}
	data-slot="skeleton"
	class={cn("rounded-skeleton bg-paper-4 animate-breathe", className)}
	{...restProps}
/>
