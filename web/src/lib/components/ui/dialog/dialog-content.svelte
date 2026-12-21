<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	export const dialogContentVariants = tv({
		base: "grid max-w-[calc(100%-2rem)] text-md text-popover-foreground sm:max-w-md data-closed:animate-dismiss fixed top-[12vh] left-1/2 z-50 w-full -translate-x-1/2 outline-none",
		variants: {
			variant: {
				default: "rounded-2xl border border-line-default bg-card shadow-lg gap-6 p-6 max-h-[76dvh] overflow-y-auto data-open:animate-lift",
				scrollable:
					"rounded-2xl border border-line-default bg-card shadow-lg gap-6 px-4 pt-6 sm:px-6 data-open:animate-lift top-[max(1rem,env(safe-area-inset-top))] grid-rows-[minmax(0,1fr)] max-h-[calc(100dvh-2rem-env(safe-area-inset-top)-env(safe-area-inset-bottom))] pb-[calc(1.5rem+env(safe-area-inset-bottom))] sm:top-[12vh] sm:max-h-[76dvh] sm:pb-6",
				composer:
					"top-[clamp(1rem,10dvh,5rem)] h-[min(512px,80dvh)] sm:h-[min(488px,80dvh)] grid-rows-[minmax(0,1fr)] overflow-hidden rounded-2xl border border-line-default bg-card shadow-lg sm:max-w-176 data-open:animate-lift",
				palette:
					"command-surface top-[clamp(1rem,12dvh,8rem)] h-[min(480px,76dvh)] overflow-hidden p-1 sm:max-w-144",
			},
		},
		defaultVariants: {
			variant: "default",
		},
	});

	export type DialogContentVariant = VariantProps<typeof dialogContentVariants>["variant"];
</script>

<script lang="ts">
	import { Dialog as DialogPrimitive } from "bits-ui";
	import XIcon from "@lucide/svelte/icons/x";
	import { Button } from "#lib/components/ui/button/index.js";
	import { cn, type WithoutChildrenOrChild } from "#lib/utils.js";
	import * as Dialog from "./index.js";
	import DialogPortal from "./dialog-portal.svelte";
	import type { Snippet } from "svelte";
	import type { ComponentProps } from "svelte";

	let {
		ref = $bindable(null),
		class: className,
		portalProps,
		children,
		showCloseButton = true,
		variant = "default",
		...restProps
	}: WithoutChildrenOrChild<DialogPrimitive.ContentProps> & {
		portalProps?: WithoutChildrenOrChild<ComponentProps<typeof DialogPortal>>;
		children: Snippet;
		showCloseButton?: boolean;
		variant?: DialogContentVariant;
	} = $props();
</script>

<DialogPortal {...portalProps}>
	<Dialog.Overlay blur={variant === "scrollable"} />
	<DialogPrimitive.Content
		bind:ref
		data-slot="dialog-content"
		class={cn(
			dialogContentVariants({ variant }),
			className
		)}
		{...restProps}
	>
		{#if variant === "scrollable"}
			<div class="-m-1.5 grid min-h-0 gap-6 overflow-y-auto overscroll-contain p-1.5">
				{@render children?.()}
			</div>
		{:else if variant === "palette"}
			<div class="command-face min-h-0 overflow-hidden rounded-xl">
				{@render children?.()}
			</div>
		{:else}
			{@render children?.()}
		{/if}
		{#if showCloseButton}
			<DialogPrimitive.Close data-slot="dialog-close">
				{#snippet child({ props })}
					<Button variant="ghost" class="absolute top-4 right-4" size="icon-sm" {...props}>
						<XIcon />
						<span class="sr-only">Close</span>
					</Button>
				{/snippet}
			</DialogPrimitive.Close>
		{/if}
	</DialogPrimitive.Content>
</DialogPortal>
