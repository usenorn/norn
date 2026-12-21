<script lang="ts" generics="T extends Record<string, unknown>, U extends FormPath<T>">
	import * as FormPrimitive from "formsnap";
	import { cn, type WithoutChild } from "#lib/utils.js";
	import type { FormPath } from "sveltekit-superforms";

	let {
		ref = $bindable(null),
		class: className,
		form,
		name,
		...restProps
	}: WithoutChild<FormPrimitive.FieldsetProps<T, U>> = $props();
</script>

<FormPrimitive.Fieldset bind:ref {form} {name} data-slot="form-fieldset" class={cn("flex min-w-0 flex-col gap-2", className)} {...restProps} />
