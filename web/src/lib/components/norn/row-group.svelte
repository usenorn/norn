<script lang="ts">
	import type { HTMLAttributes } from "svelte/elements";
	import { cn } from "#lib/utils.js";

	let {
		as = "div",
		flat = false,
		class: className,
		children,
		...restProps
	}: HTMLAttributes<HTMLElement> & { as?: "div" | "ul"; flat?: boolean } = $props();
</script>

<svelte:element
	this={as}
	class={cn("flex min-w-0 flex-col divide-y divide-line-subtle [&>li]:min-w-0 [&>li:first-child]:rounded-t-lg [&>li:last-child]:rounded-b-lg", flat ? "border-t border-line-subtle" : "rounded-lg border border-line-default bg-card", className)}
	{...restProps}
>
	{@render children?.()}
</svelte:element>
