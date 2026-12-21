<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	export const fieldFrame = "w-full min-w-0 rounded-md border border-input bg-popover px-2.75 text-md text-foreground motion-control placeholder:text-muted-foreground hover:border-foreground focus-visible:border-ring focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring aria-invalid:border-destructive disabled:pointer-events-none disabled:bg-disabled disabled:text-text-disabled";

	export const inputVariants = tv({
		base: "h-control-md file:inline-flex file:h-control-sm file:border-0 file:bg-transparent file:text-sm file:font-medium file:text-foreground",
		variants: {
			variant: {
				default: fieldFrame,
				access: [fieldFrame, "h-(--access-height) text-[length:var(--access-input)]"],
				choice: "size-4 shrink-0 cursor-pointer accent-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring disabled:cursor-not-allowed disabled:opacity-50",
				code: [fieldFrame, "font-mono"],
				key: [fieldFrame, "uppercase"],
				verification: [fieldFrame, "text-center font-mono text-lg tracking-[0.4em]"],
				search: [fieldFrame, "h-11 px-4 text-issue"],
				seamless: "min-w-0 w-full bg-transparent px-1 text-md text-foreground outline-none placeholder:text-muted-foreground",
				heading: "h-9 min-w-0 w-full rounded-md bg-transparent text-3xl leading-9 font-semibold tracking-title text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring",
				title: "h-control-lg w-full min-w-0 rounded-md bg-transparent px-2 text-heading font-semibold tracking-title text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring placeholder:text-muted-foreground",
			},
		},
		defaultVariants: { variant: "default" },
	});

	export type InputVariant = VariantProps<typeof inputVariants>["variant"];

	export const inputClass = inputVariants();
</script>

<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLInputAttributes, HTMLInputTypeAttribute } from "svelte/elements";

	type InputType = Exclude<HTMLInputTypeAttribute, "file">;

	type Props = WithElementRef<
		Omit<HTMLInputAttributes, "type"> &
			({ type: "file"; files?: FileList } | { type?: InputType; files?: undefined })
	>;

	let {
		ref = $bindable(null),
		value = $bindable(),
		type,
		files = $bindable(),
		variant = "default",
		class: className,
		"data-slot": dataSlot = "input",
		...restProps
	}: Props & { variant?: InputVariant } = $props();
</script>

{#if type === "file"}
	<input
		bind:this={ref}
		data-slot={dataSlot}
		class={cn(inputVariants({ variant }), className)}
		type="file"
		bind:files
		bind:value
		{...restProps}
	/>
{:else if type === "checkbox" || type === "radio"}
	<input
		bind:this={ref}
		data-slot={dataSlot}
		class={cn(inputVariants({ variant }), className)}
		{type}
		{value}
		{...restProps}
	/>
{:else}
	<input
		bind:this={ref}
		data-slot={dataSlot}
		class={cn(inputVariants({ variant }), className)}
		{type}
		bind:value
		{...restProps}
	/>
{/if}
