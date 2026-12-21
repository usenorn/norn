<script lang="ts">
	import { DropdownMenu as DropdownMenuPrimitive } from "bits-ui";
	import { cn } from "#lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		inset,
		variant = "default",
		...restProps
	}: DropdownMenuPrimitive.ItemProps & {
		inset?: boolean;
		variant?: "default" | "destructive";
	} = $props();
</script>

<DropdownMenuPrimitive.Item
	bind:ref
	data-slot="dropdown-menu-item"
	data-inset={inset}
	data-variant={variant}
	class={cn(
		"group/dropdown-menu-item relative flex cursor-default items-center gap-2 h-8.5 rounded-option px-3 pointer-coarse:h-11 text-md text-foreground outline-hidden transition-none select-none focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus:bg-surface-cursor focus:text-ink-900 data-inset:pl-8 data-[variant=destructive]:text-destructive data-[variant=destructive]:focus:bg-danger-quiet data-[variant=destructive]:focus:text-destructive data-[variant=destructive]:focus-visible:outline-destructive data-[variant=destructive]:*:[svg]:text-destructive data-disabled:pointer-events-none data-disabled:text-ink-300 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-icon-row",
		className
	)}
	{...restProps}
/>
