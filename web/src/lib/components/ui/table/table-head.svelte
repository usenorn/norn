<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLThAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLThAttributes> = $props();
</script>

<th bind:this={ref} data-slot="table-head" class={cn("h-control-md border-b border-line-default bg-background px-row-x text-left align-middle caption whitespace-nowrap text-ink-600 data-[align=right]:text-right", className)} {...restProps}>
	{@render children?.()}
</th>
