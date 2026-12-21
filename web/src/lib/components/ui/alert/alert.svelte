<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	export const alertVariants = tv({
		base: "group/alert animate-mark relative grid w-full min-w-0 gap-0.5 wrap-anywhere rounded-md border border-line-default px-3 py-2.5 text-left text-md has-data-[placement=corner]:relative sm:has-data-[placement=corner]:pr-18 has-[>svg]:grid-cols-[auto_minmax(0,1fr)] has-[>svg]:gap-x-2.5 *:[svg]:row-span-2 *:[svg]:mt-px *:[svg:not([class*='size-'])]:size-icon-row",
		variants: {
			variant: {
				default: "bg-info-quiet *:[svg]:text-info",
				muted: "bg-card *:[svg]:text-muted-foreground",
				destructive: "bg-danger-quiet border-destructive/30 *:[svg]:text-destructive",
				warning: "bg-warning-quiet border-warning/30 *:[svg]:text-warning",
				success: "bg-success-quiet border-success/30 *:[svg]:text-success",
			},
		},
		defaultVariants: {
			variant: "default",
		},
	});

	export type AlertVariant = VariantProps<typeof alertVariants>["variant"];
</script>

<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		variant = "default",
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> & {
		variant?: AlertVariant;
	} = $props();
</script>

<div
	bind:this={ref}
	data-slot="alert"
	role="alert"
	class={cn(alertVariants({ variant }), className)}
	{...restProps}
>
	{@render children?.()}
</div>
