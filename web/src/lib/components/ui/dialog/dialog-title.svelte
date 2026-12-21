<script lang="ts">
	import { Dialog as DialogPrimitive } from "bits-ui";
	import { cn } from "#lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		compact = false,
		...restProps
	}: DialogPrimitive.TitleProps & { compact?: boolean } = $props();
</script>

<DialogPrimitive.Title
	bind:ref
	data-slot="dialog-title"
	class={cn(compact ? "text-md font-medium text-muted-foreground" : "text-heading font-semibold tracking-title", className)}
	{...restProps}
/>
