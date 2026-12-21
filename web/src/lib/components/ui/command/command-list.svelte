<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	export const commandListVariants = tv({
		base: "scroll-py-1 outline-none overflow-x-hidden overflow-y-auto",
		variants: {
			variant: {
				default: "max-h-60 p-1",
				palette: "min-h-0 flex-1 p-1.5",
			},
		},
		defaultVariants: {
			variant: "default",
		},
	});

	export type CommandListVariant = VariantProps<typeof commandListVariants>["variant"];
</script>

<script lang="ts">
	import { Command as CommandPrimitive } from "bits-ui";
	import { cn } from "#lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		variant = "default",
		...restProps
	}: CommandPrimitive.ListProps & { variant?: CommandListVariant } = $props();
</script>

<CommandPrimitive.List
	bind:ref
	data-slot="command-list"
	class={cn(commandListVariants({ variant }), className)}
	{...restProps}
/>
