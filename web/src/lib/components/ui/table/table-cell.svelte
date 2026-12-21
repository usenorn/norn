<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLTdAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		field,
		children,
		...restProps
	}: WithElementRef<HTMLTdAttributes> & { field?: string } = $props();
</script>

<td bind:this={ref} data-slot="table-cell" class={cn("h-row border-b border-line-subtle px-row-x align-middle tracking-snug whitespace-nowrap data-[align=right]:text-right", className)} {...restProps}>
	{#if field}
		<div class="@max-3xl/records:grid @max-3xl/records:grid-cols-[5rem_minmax(0,1fr)] @max-3xl/records:items-baseline @max-3xl/records:gap-2">
			<span class="hidden text-xs font-medium text-muted-foreground @max-3xl/records:inline" aria-hidden="true">{field}</span>
			<div class="min-w-0">{@render children?.()}</div>
		</div>
	{:else}
		{@render children?.()}
	{/if}
</td>
