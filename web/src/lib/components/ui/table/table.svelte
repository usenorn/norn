<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	const table = tv({
		base: "w-full caption-bottom border-collapse text-md text-foreground",
		variants: {
			layout: {
				preferences: [
					"table-fixed [&_th:not(:first-child)]:w-13 [&_th:not(:first-child)]:px-0 [&_th:not(:first-child)]:text-center",
					"[&_td]:h-auto [&_td]:py-3 [&_td]:whitespace-normal [&_td:not(:first-child)]:px-0",
					"[&_[data-slot=checkbox]]:mx-auto sm:[&_th:not(:first-child)]:w-18",
				],
				records: [
					"text-sm [&_td]:h-auto [&_td]:py-2.5 [&_td]:align-top [&_td]:wrap-anywhere [&_td]:whitespace-normal",
					"@max-3xl/records:block @max-3xl/records:[&_thead]:sr-only @max-3xl/records:[&_tbody]:block",
					"@max-3xl/records:[&_tbody_tr]:grid @max-3xl/records:[&_tbody_tr]:gap-y-1",
					"@max-3xl/records:[&_tbody_tr]:border-b @max-3xl/records:[&_tbody_tr]:py-3",
					"@max-3xl/records:[&_tbody_tr:last-child]:border-0 @max-3xl/records:[&_td]:min-w-0",
					"@max-3xl/records:[&_td]:border-0 @max-3xl/records:[&_td]:py-0",
				],
			},
		},
	});
</script>

<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLTableAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		layout,
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLTableAttributes> & VariantProps<typeof table> = $props();
</script>

<div
	data-slot="table-container"
	class={cn("relative w-full overflow-x-auto rounded-lg border border-line-default bg-card", layout === "records" && "@container/records")}
>
	<table
		bind:this={ref}
		data-slot="table"
		class={cn(table({ layout }), className)}
		{...restProps}
	>
		{@render children?.()}
	</table>
</div>
