<script lang="ts" module>
	import { cn, type WithElementRef, tv, type VariantProps } from "#lib/utils.js";
	import type { HTMLAnchorAttributes, HTMLButtonAttributes } from "svelte/elements";

	export const buttonVariants = tv({
		base: "group/button relative inline-flex shrink-0 cursor-pointer items-center justify-center gap-2 rounded-md border border-transparent font-medium whitespace-nowrap motion-control touch-manipulation select-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring disabled:pointer-events-none disabled:opacity-50 aria-disabled:pointer-events-none aria-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-icon-row pointer-coarse:after:absolute pointer-coarse:after:inset-x-0 pointer-coarse:after:top-1/2 pointer-coarse:after:min-h-11 pointer-coarse:after:-translate-y-1/2",
		variants: {
			variant: {
				default: "bg-primary text-primary-foreground hover:bg-primary-hover active:bg-primary-active aria-disabled:aria-busy:bg-primary aria-disabled:aria-busy:text-primary-foreground",
				outline: "border-input bg-card text-foreground hover:border-primary hover:bg-accent active:bg-surface-active aria-pressed:bg-accent",
				secondary: "border-line-default bg-card text-foreground hover:bg-accent active:bg-surface-active",
				subtle: "bg-surface-hover text-foreground hover:bg-surface-active active:bg-surface-selected",
				ghost: "text-ink-600 hover:bg-accent hover:text-ink-900 active:bg-surface-active aria-expanded:bg-accent aria-expanded:text-ink-900",
				console: "bg-transparent font-semibold text-primary-foreground hover:bg-primary-foreground/10 active:bg-primary-foreground/20 aria-expanded:bg-primary-foreground aria-expanded:text-primary focus-visible:outline-primary-foreground",
				inverse: "border-line-inverse bg-transparent text-primary-foreground hover:bg-primary-foreground/10 active:bg-primary-foreground/20 focus-visible:outline-primary-foreground",
				segment: "text-muted-foreground hover:text-foreground aria-[current=true]:border-line-default aria-[current=true]:bg-popover aria-[current=true]:text-foreground aria-[current=true]:shadow-sm",
				board: "border-dashed border-line-strong text-muted-foreground opacity-0 group-hover/column:opacity-100 focus-visible:opacity-100 hover:bg-accent hover:text-foreground pointer-coarse:opacity-100",
				row: "hover:bg-surface-hover aria-expanded:bg-surface-active aria-pressed:bg-surface-selected aria-selected:bg-accent aria-[current=true]:bg-accent",
				filter: "text-ink-600 hover:bg-accent aria-pressed:bg-primary aria-pressed:text-primary-foreground aria-[current=page]:bg-primary aria-[current=page]:text-primary-foreground",
				editable: "enabled:cursor-text enabled:hover:bg-accent disabled:opacity-100 disabled:pointer-events-auto select-text",
				reference: "font-mono text-xs text-muted-foreground hover:text-foreground",
				destructive: "bg-destructive text-destructive-foreground hover:bg-danger-hover active:bg-danger-active",
				link: "text-link underline underline-offset-2 hover:text-link-hover",
				property: "border-line-default bg-card text-foreground hover:border-input hover:bg-accent data-[state=open]:border-ring",
				chip: "border-line-default bg-card text-ink-600 hover:bg-accent hover:text-ink-900 aria-[current=page]:border-line-strong aria-[current=page]:bg-surface-selected aria-[current=page]:text-foreground",
			},
			size: {
				default: "h-control-md px-3 text-md",
				chip: "h-5 gap-1 rounded-sm px-1.5 text-xs",
				xs: "h-control-xs gap-1 rounded-sm px-1.5 text-2xs [&_svg:not([class*='size-'])]:size-3",
				toolbar: "size-11 text-sm aria-[current=true]:bg-surface-selected aria-[current=true]:text-foreground sm:h-control-sm sm:w-auto sm:px-2",
				sm: "h-control-sm gap-1.5 px-2 text-sm",
				property: "h-control-md min-w-0 gap-2 overflow-hidden px-3 text-sm max-sm:justify-start sm:h-control-sm sm:px-2",
				lg: "h-control-lg px-4 text-base",
				access: "h-(--access-height) px-4 text-base",
				create: "h-control-md min-w-30 justify-start gap-2 border-0 py-1 pr-3 pl-1 text-md font-semibold",
				row: "size-6 rounded-sm",
				inline: "inline h-auto rounded-xs border-0 text-center align-baseline text-sm font-normal whitespace-normal pointer-coarse:after:hidden",
				filter: "h-control-md gap-1.5 rounded-xs border-0 px-2 text-sm sm:h-control-xs",
				field: "-ml-1.75 flex min-h-6 min-w-0 flex-1 justify-start gap-1.75 rounded-sm border-0 px-1.75 py-0.5 text-left text-md font-normal whitespace-normal",
				labels: "h-6 min-w-5 justify-start gap-1.5 rounded-sm border-0 px-1 font-normal",
				annotation: "size-4 rounded-xs border-0 opacity-0 group-hover/line:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100 [&_svg:not([class*='size-'])]:size-3",
				item: "h-control-sm w-full min-w-0 justify-start rounded-sm border-0 px-2 text-left text-md font-normal",
				directory: "grid min-h-15 w-full min-w-0 grid-cols-[auto_minmax(0,1fr)_auto_auto] justify-start gap-2.5 rounded-none border-0 [div>&:not(:last-child)]:border-b [div>&:not(:last-child)]:border-line-default px-3 py-3 text-left text-md font-normal first:rounded-t-lg last:rounded-b-lg focus-visible:-outline-offset-2 sm:gap-3.5 sm:px-4 sm:py-3.75",
				identity: "min-h-18 w-full min-w-0 justify-start gap-3.5 rounded-lg border-line-default bg-paper-3/50 p-3.5 text-left sm:p-5",
				entry: "cursor-row flex w-full min-w-0 flex-wrap justify-start gap-x-3 gap-y-1 rounded-row border-0 px-4 py-3 text-left focus-visible:-outline-offset-2 font-normal whitespace-normal",
				content: "block -mx-2.25 -my-1.75 min-w-0 shrink border-0 px-2.25 py-1.75 text-left font-normal whitespace-normal in-[h1]:font-semibold in-[h1]:wrap-anywhere",
				reference: "min-w-0 flex-1 justify-start gap-1.5 rounded-xs border-0 font-normal",
				option: "min-h-11 w-full justify-start gap-2 rounded-option px-3 py-2 text-md",
				icon: "size-control-md",
				"icon-xs": "size-control-xs rounded-sm [&_svg:not([class*='size-'])]:size-3",
				"icon-sm": "size-control-sm rounded-sm",
				"icon-touch": "size-11 sm:size-control-sm",
				"icon-lg": "size-control-lg",
				touch: "size-11 rounded-md [&_svg:not([class*='size-'])]:size-5",
			},
		},
		compoundVariants: [
			{
				variant: ["default", "destructive", "outline", "secondary", "subtle"],
				class: "disabled:border-transparent disabled:bg-disabled disabled:text-text-disabled disabled:opacity-100 aria-disabled:border-transparent aria-disabled:bg-disabled aria-disabled:text-text-disabled aria-disabled:opacity-100",
			},
			{ size: "access", variant: "default", class: "disabled:border-line-strong" },
		],
		defaultVariants: {
			variant: "default",
			size: "default",
		},
	});

	export type ButtonVariant = VariantProps<typeof buttonVariants>["variant"];
	export type ButtonSize = VariantProps<typeof buttonVariants>["size"];

	export type ButtonProps = WithElementRef<HTMLButtonAttributes> &
		WithElementRef<HTMLAnchorAttributes> & {
			variant?: ButtonVariant;
			size?: ButtonSize;
			loading?: boolean;
		};
</script>

<script lang="ts">
	import { Spinner } from "#lib/components/ui/spinner/index.js";

	let {
		class: className,
		variant = "default",
		size = "default",
		ref = $bindable(null),
		href = undefined,
		type = "button",
		disabled,
		loading = false,
		onclick,
		children,
		...restProps
	}: ButtonProps = $props();

	const inactive = $derived(loading || disabled);

	function press(event: MouseEvent) {
		if (loading) {
			event.preventDefault();
			event.stopImmediatePropagation();

			return;
		}

		(onclick as ((event: MouseEvent) => void) | null | undefined)?.(event);
	}
</script>

{#snippet content()}
	{#if loading}
		<Spinner size={size === "access" ? 19 : 16} aria-hidden="true" />
	{/if}
	{@render children?.()}
{/snippet}

{#if href}
	<a
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		href={inactive ? undefined : href}
		aria-disabled={inactive}
		aria-busy={loading || undefined}
		role={inactive ? "link" : undefined}
		tabindex={inactive ? -1 : undefined}
		{onclick}
		{...restProps}
	>
		{@render content()}
	</a>
{:else}
	<button
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		{type}
		disabled={disabled && !loading}
		aria-disabled={loading || undefined}
		onclick={press}
		aria-busy={loading || undefined}
		{...restProps}
	>
		{@render content()}
	</button>
{/if}
