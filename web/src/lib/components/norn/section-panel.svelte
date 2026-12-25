<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	export const sectionPanel = tv({
		base: "flex min-w-0 flex-col gap-3.5 rounded-lg border p-4 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring sm:p-5",
		variants: {
			tone: {
				default: "border-line-subtle bg-card",
				inset: "border-line-subtle bg-paper-0/50",
				emphasis: "gap-4 border-line-strong",
				success: "border-success/40 bg-success-quiet",
				danger: "border-destructive/25 bg-card",
			},
		},
	});
</script>

<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		tone = "default",
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLElement>> & VariantProps<typeof sectionPanel> = $props();
</script>

<section bind:this={ref} class={cn(sectionPanel({ tone }), className)} {...restProps}>
	{@render children?.()}
</section>
