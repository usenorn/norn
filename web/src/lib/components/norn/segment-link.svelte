<script lang="ts" module>
	import { tv } from "#lib/utils.js";

	export const segmentLinkVariants = tv({
		base: "inline-flex h-control-md flex-none cursor-pointer items-center gap-2 rounded-option px-3 caption motion-control sm:h-control-sm",
		variants: {
			current: {
				true: "bg-surface-active text-foreground font-semibold",
				false: "text-ink-600 hover:bg-accent",
			},
		},
		defaultVariants: {
			current: false,
		},
	});
</script>

<script lang="ts">
	import type { Snippet } from "svelte";
	import { cn } from "#lib/utils.js";

	let {
		href,
		current = false,
		class: className,
		children,
	}: { href: string; current?: boolean; class?: string; children: Snippet } = $props();
</script>

<a {href} aria-current={current ? "page" : undefined} class={cn(segmentLinkVariants({ current }), className)}>
	{@render children()}
</a>
