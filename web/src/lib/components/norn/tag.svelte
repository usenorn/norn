<script lang="ts">
	import LabelDot from "#lib/labels/label-dot.svelte";
	import { cn } from "#lib/utils.js";
	import type { LabelColor } from "#lib/labels/labels.js";

	let {
		name,
		color = "neutral",
		class: className,
	}: { name: string; color?: LabelColor; class?: string } = $props();
</script>

<span
	title={name}
	class={cn(
		"tag",
		className
	)}
>
	<LabelDot {color} class="size-1.75 flex-none" />
	<span class="truncate">{name}</span>
</span>
