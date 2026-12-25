<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";
	import {
		avatarVariants,
		type AvatarShape,
		type AvatarSize,
		type AvatarToneVariant,
		type AvatarVariant,
	} from "./avatar.svelte";

	let {
		ref = $bindable(null),
		size = "default",
		variant = "default",
		shape = "circle",
		tone = "neutral",
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLSpanElement>> & {
		size?: AvatarSize;
		variant?: AvatarVariant;
		shape?: AvatarShape;
		tone?: AvatarToneVariant;
	} = $props();
</script>

<span
	bind:this={ref}
	data-slot="avatar"
	data-size={size}
	class={cn(avatarVariants({ size, variant, shape, tone }), "uppercase", className)}
	{...restProps}
>
	{@render children?.()}
</span>
