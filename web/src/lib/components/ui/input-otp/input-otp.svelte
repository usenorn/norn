<script lang="ts">
	import { PinInput as InputOTPPrimitive } from "bits-ui";
	import { cn } from "#lib/utils.js";

	let {
		ref = $bindable(null),
		inputRef = $bindable(null),
		class: className,
		value = $bindable(""),
		...restProps
	}: InputOTPPrimitive.RootProps = $props();
</script>

<InputOTPPrimitive.Root
	bind:ref
	bind:inputRef
	bind:value
	data-slot="input-otp"
	spellcheck={false}
	class={cn(
		"group/otp flex w-full min-w-0 items-center gap-[7px] has-disabled:opacity-55 max-sm:gap-[5px] [&_input]:p-0",
		className
	)}
	{...restProps}
/>

<style>
	@media (scripting: none) {
		:global([data-pin-input-root] [data-slot="input-otp-group"]),
		:global([data-pin-input-root] [data-slot="input-otp-separator"]) {
			visibility: hidden;
		}

		:global(input[data-slot="input-otp"]) {
			color: var(--foreground) !important;
			caret-color: currentColor !important;
			background: var(--popover) !important;
			border: 1px solid var(--input) !important;
			border-radius: var(--radius-md);
			font-size: var(--text-lg) !important;
			letter-spacing: 0.4em !important;
			text-align: center !important;
		}

		:global(input[data-slot="input-otp"]:focus) {
			outline: 2px solid var(--ring) !important;
			outline-offset: 2px;
		}
	}
</style>
