<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	const heading = tv({
		base: "text-foreground wrap-anywhere",
		variants: {
			size: {
				access: "text-[length:var(--access-title)] leading-[1.15] font-[650] tracking-[-0.026em] [font-variation-settings:'FLAR'_68,'VOLM'_45]",
				page: "text-3xl leading-9 font-semibold tracking-title",
				title: "text-heading leading-7 font-semibold tracking-title",
				subtitle: "text-xl leading-6 font-semibold tracking-title",
				section: "text-lg leading-6 font-semibold",
				label: "text-md font-semibold leading-5",
				small: "text-sm font-semibold leading-5",
				caption: "caption text-muted-foreground",
			},
			tone: {
				danger: "text-destructive",
			},
		},
	});
</script>

<script lang="ts">
	import { cn } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		as = "h2",
		size = "section",
		tone,
		class: className,
		children,
		...restProps
	}: HTMLAttributes<HTMLHeadingElement> & {
		as?: "h1" | "h2" | "h3" | "h4";
		size?: VariantProps<typeof heading>["size"];
		tone?: VariantProps<typeof heading>["tone"];
	} = $props();
</script>

<svelte:element this={as} class={cn(heading({ size, tone }), className)} {...restProps}>
	{@render children?.()}
</svelte:element>
