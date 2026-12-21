<script lang="ts">
	import { scrollFocus } from "#lib/shortcuts/scroll-focus.js";
	import * as FormPrimitive from "formsnap";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import { cn, type WithoutChild } from "#lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		lines = 1,
		errorClasses,
		message,
		children: childrenProp,
		...restProps
	}: WithoutChild<FormPrimitive.FieldErrorsProps> & {
		lines?: 1 | 2;
		errorClasses?: string | undefined | null;
		message?: string;
	} = $props();
</script>

<FormPrimitive.FieldErrors
	bind:ref
	{@attach scrollFocus}
	class={cn(
		"flex min-w-0 shrink-0 flex-col overflow-y-auto text-sm leading-5 wrap-anywhere text-destructive focus-visible:-outline-offset-2",
		lines === 2 ? "h-10" : "h-5",
		className
	)}
	{...restProps}
>
	{#snippet children({ errors, errorProps })}
		<div class="flex shrink-0 flex-col gap-1">
			{#if message}
				<div {...errorProps} role="alert" class={cn("flex items-start gap-1.5", errorClasses)}>
					<CircleAlert class="mt-0.5 size-icon-row shrink-0" aria-hidden="true" />
					{message}
				</div>
			{:else if childrenProp}
				{@render childrenProp({ errors, errorProps })}
			{:else}
				{#each errors as error (error)}
					<div {...errorProps} class={cn("flex items-start gap-1.5", errorClasses)}>
						<CircleAlert class="mt-0.5 size-icon-row shrink-0" aria-hidden="true" />
						{error}
					</div>
				{/each}
			{/if}
		</div>
	{/snippet}
</FormPrimitive.FieldErrors>
