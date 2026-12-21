<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	export const kbdVariants = tv({
		base: "inline-flex h-5 min-w-5 items-center justify-center gap-1 rounded-xs border px-1 font-mono text-2xs font-medium",
		variants: {
			tone: {
				default: "border-line-default bg-card text-ink-600",
				inverse:
					"border-line-inverse bg-transparent text-primary-foreground group-disabled/button:text-inherit group-disabled/button:border-line-strong",
			},
		},
		defaultVariants: { tone: "default" },
	});

	export type KbdTone = VariantProps<typeof kbdVariants>["tone"];
</script>

<script lang="ts">
	import { cn } from "#lib/utils.js";

	let {
		keys,
		tone = "default",
		class: className,
	}: { keys: string; tone?: KbdTone; class?: string } = $props();
</script>

<kbd class={cn(kbdVariants({ tone }), className)}>
	{keys}
</kbd>
