<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();
</script>

<div
	bind:this={ref}
	data-slot="input-otp-group"
	aria-hidden="true"
	class={cn("flex min-w-0 flex-1 items-center gap-[7px] max-sm:gap-[5px]", className)}
	{...restProps}
>
	{@render children?.()}
</div>
