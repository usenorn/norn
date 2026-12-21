<script lang="ts">
	import type { WithElementRef } from "#lib/utils.js";
	import { cn } from "#lib/utils.js";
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
	data-slot="input-otp-separator"
	aria-hidden="true"
	class={cn("flex w-3.5 items-center justify-center max-sm:w-[9px]", className)}
	{...restProps}
>
	{#if children}
		{@render children()}
	{:else}
		<span class="h-0.5 w-2.5 bg-foreground/35"></span>
	{/if}
</div>
