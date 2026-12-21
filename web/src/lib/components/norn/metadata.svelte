<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	const metadata = tv({
		base: "text-muted-foreground",
		variants: {
			size: {
				micro: "text-2xs",
				caption: "text-xs",
				label: "text-sm",
				body: "text-md",
			},
			format: {
				number: "tabular-nums",
				code: "font-mono",
			},
		},
	});
</script>

<script lang="ts">
	import { cn } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		size = "caption",
		format,
		class: className,
		children,
		...restProps
	}: HTMLAttributes<HTMLSpanElement> & VariantProps<typeof metadata> = $props();
</script>

<span class={cn(metadata({ size, format }), className)} {...restProps}>
	{@render children?.()}
</span>
