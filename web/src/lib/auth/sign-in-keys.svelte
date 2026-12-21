<script lang="ts">
	import { REGEXP_ONLY_DIGITS } from "bits-ui";
	import type { ComponentProps } from "svelte";
	import * as InputOTP from "#lib/components/ui/input-otp/index.js";
	import { signInCodeLength } from "./sign-in-code-schema.js";

	let {
		id,
		value = $bindable(""),
		inputRef = $bindable(null),
		...restProps
	}: Omit<ComponentProps<typeof InputOTP.Root>, "children" | "maxlength"> = $props();

	function paste(text: string) {
		const digits = text.trim().replace(/[\s-]/g, "");
		if (!/^\d+$/.test(digits) || digits.length > signInCodeLength) {
			return value.slice(inputRef?.selectionStart ?? 0, inputRef?.selectionEnd ?? 0);
		}
		if (digits.length === signInCodeLength) inputRef?.select();
		return digits;
	}
</script>

<InputOTP.Root
	{...restProps}
	inputId={id}
	bind:value
	bind:inputRef
	autocomplete="one-time-code"
	pushPasswordManagerStrategy="none"
	pattern={REGEXP_ONLY_DIGITS}
	maxlength={signInCodeLength}
	pasteTransformer={paste}
>
	{#snippet children({ cells })}
		<InputOTP.Group>
			{#each cells.slice(0, signInCodeLength / 2) as cell, i}
				<InputOTP.Slot {cell} style="--index: {i}" />
			{/each}
		</InputOTP.Group>
		<InputOTP.Separator />
		<InputOTP.Group>
			{#each cells.slice(signInCodeLength / 2) as cell, i}
				<InputOTP.Slot {cell} style="--index: {i + signInCodeLength / 2}" />
			{/each}
		</InputOTP.Group>
	{/snippet}
</InputOTP.Root>
