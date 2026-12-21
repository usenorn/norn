<script lang="ts" module>
	import { fieldFrame } from "../input/input.svelte";
	import { tv, type VariantProps } from "#lib/utils.js";

	export const textareaVariants = tv({
		base: "flex min-h-18 py-1.5 leading-normal",
		variants: {
			variant: {
				default: [fieldFrame, "resize-y"],
				code: [fieldFrame, "resize-y font-mono text-xs"],
				compact: [fieldFrame, "min-h-14 resize-none"],
				seamless: "field-sizing-content w-full resize-none bg-transparent px-1 text-md text-foreground outline-none placeholder:text-muted-foreground",
			},
		},
		defaultVariants: { variant: "default" },
	});

	export type TextareaVariant = VariantProps<typeof textareaVariants>["variant"];
</script>

<script lang="ts">
	import { cn, type WithElementRef, type WithoutChildren } from "#lib/utils.js";
	import type { HTMLTextareaAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		value = $bindable(),
		variant = "default",
		class: className,
		"data-slot": dataSlot = "textarea",
		...restProps
	}: WithoutChildren<WithElementRef<HTMLTextareaAttributes>> & {
		variant?: TextareaVariant;
	} = $props();
</script>

<textarea
	bind:this={ref}
	data-slot={dataSlot}
	class={cn(textareaVariants({ variant }), className)}
	bind:value
	{...restProps}></textarea>
