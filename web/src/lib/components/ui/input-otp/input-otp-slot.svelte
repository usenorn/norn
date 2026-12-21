<script lang="ts">
	import { PinInput as InputOTPPrimitive } from "bits-ui";
	import { cn } from "#lib/utils.js";

	let {
		ref = $bindable(null),
		cell,
		class: className,
		...restProps
	}: InputOTPPrimitive.CellProps = $props();
</script>

<InputOTPPrimitive.Cell
	{cell}
	bind:ref
	data-slot="input-otp-slot"
	class={cn(
		"motion-control relative grid h-otp-slot min-w-0 flex-1 place-items-center rounded-md border border-foreground/35 bg-surface-otp font-mono text-otp leading-none font-otp tabular-nums shadow-xs group-hover/otp:border-ink-400 group-has-aria-invalid/otp:border-destructive data-[active=true]:z-10 data-[active=true]:border-ring data-[active=true]:outline-2 data-[active=true]:outline-offset-2 data-[active=true]:outline-ring max-sm:h-otp-slot-sm max-sm:text-2xl max-sm:data-[active=true]:outline-offset-1",
		cell.isActive && cell.char && "bg-surface-cursor text-ring",
		className
	)}
	{...restProps}
>
	{#snippet child({ props })}
		<div {...props} data-active={cell.isActive}>
			{#if cell.char}
				<span class="animate-lift">{cell.char}</span>
			{:else if cell.hasFakeCaret}
				<span class="h-otp-caret w-0.5 animate-caret-blink bg-ring"></span>
			{:else}
				<span class="size-1.5 rounded-full bg-foreground/35"></span>
			{/if}
		</div>
	{/snippet}
</InputOTPPrimitive.Cell>
