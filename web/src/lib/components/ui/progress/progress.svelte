<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	export const progressIndicatorVariants = tv({
		base: "size-full flex-1 rounded-track motion-fill",
		variants: {
			tone: {
				default: "bg-primary",
				warning: "bg-warning",
				destructive: "bg-destructive",
			},
		},
		defaultVariants: {
			tone: "default",
		},
	});

	export const progressTrackVariants = tv({
		base: "relative flex w-full items-center overflow-x-hidden",
		variants: {
			surface: {
				inline: "h-1 rounded-track bg-paper-3",
				page: "h-0.5 bg-transparent animate-arrive",
			},
		},
		defaultVariants: {
			surface: "inline",
		},
	});

	export type ProgressSurface = VariantProps<typeof progressTrackVariants>["surface"];
	export type ProgressTone = VariantProps<typeof progressIndicatorVariants>["tone"];
</script>

<script lang="ts">
	import { Progress as ProgressPrimitive } from "bits-ui";
	import { cn, type WithoutChildrenOrChild } from "#lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		max = 100,
		value,
		tone = "default",
		surface = "inline",
		indeterminate = false,
		...restProps
	}: WithoutChildrenOrChild<ProgressPrimitive.RootProps> & {
		tone?: ProgressTone;
		surface?: ProgressSurface;
		indeterminate?: boolean;
	} = $props();
</script>

<ProgressPrimitive.Root
	bind:ref
	data-slot="progress"
	class={cn(progressTrackVariants({ surface }), className)}
	value={indeterminate ? null : value}
	{max}
	{...restProps}
>
	{#if indeterminate}
		<div
			data-slot="progress-indicator"
			class="h-full w-1/3 rounded-track bg-primary animate-sweep"
		></div>
	{:else}
		<div
			data-slot="progress-indicator"
			class={progressIndicatorVariants({ tone })}
			style="transform: translateX(-{100 - (100 * (value ?? 0)) / (max ?? 1)}%)"
		></div>
	{/if}
</ProgressPrimitive.Root>
