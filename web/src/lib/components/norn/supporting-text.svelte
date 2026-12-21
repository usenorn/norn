<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	const supportingText = tv({
		base: "text-pretty text-muted-foreground",
		variants: {
			size: {
				body: "text-md leading-5",
				description: "text-sm leading-5",
				caption: "text-xs leading-4",
				micro: "text-2xs leading-4",
			},
			align: {
				center: "text-center",
				start: "text-start",
			},
		},
	});
</script>

<script lang="ts">
	import { cn } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		size = "description",
		align,
		class: className,
		children,
		...restProps
	}: HTMLAttributes<HTMLParagraphElement> & VariantProps<typeof supportingText> = $props();
</script>

<p class={cn(supportingText({ size, align }), className)} {...restProps}>
	{@render children?.()}
</p>
