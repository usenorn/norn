<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	export const pillVariants = tv({
		base: "inline-flex shrink-0 items-center h-5 gap-1 rounded-sm border border-transparent px-1.5 whitespace-nowrap text-xs font-medium [&_svg]:size-3 [&_svg]:shrink-0",
		variants: {
			tone: {
				success: "bg-success-quiet text-success",
				warning: "bg-warning-quiet text-warning",
				danger: "bg-danger-quiet text-destructive",
				active: "bg-warning-quiet text-status-active",
				muted: "bg-surface-hover text-muted-foreground",
			},
		},
		defaultVariants: {
			tone: "muted",
		},
	});

	export type PillTone = VariantProps<typeof pillVariants>["tone"];
</script>

<script lang="ts">
	import type { Snippet } from "svelte";
	import { cn } from "#lib/utils.js";

	let {
		tone = "muted",
		class: className,
		children,
	}: { tone?: PillTone; class?: string; children: Snippet } = $props();
</script>

<span class={cn(pillVariants({ tone }), className)}>
	{@render children()}
</span>
