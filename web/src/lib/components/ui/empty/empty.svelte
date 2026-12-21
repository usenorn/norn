<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	const emptyVariants = tv({
		base: "flex w-full min-w-0 flex-col items-center text-center text-balance",
		variants: {
			variant: {
				default: "my-auto flex-none gap-3 px-5 py-10 sm:px-8 sm:py-14",
				inline: "my-auto gap-3 px-6 py-10",
			},
		},
	});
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
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> & VariantProps<typeof emptyVariants> = $props();
</script>

<div
	bind:this={ref}
	data-slot="empty"
	class={cn(emptyVariants({ variant }), className)}
	{...restProps}
>
	{@render children?.()}
</div>
