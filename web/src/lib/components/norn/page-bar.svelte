<script lang="ts">
	import { cn } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		children,
		divided = false,
		class: className,
		...restProps
	}: HTMLAttributes<HTMLDivElement> & { divided?: boolean } = $props();
</script>

<div
	data-slot="page-bar"
	class={cn(
		"scrollbar-none flex h-13 min-w-0 flex-none items-center gap-2 overflow-x-auto px-4",
		divided && "border-b border-line-default",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
