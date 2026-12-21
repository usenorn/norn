<script lang="ts">
	import { cn } from "#lib/utils.js";
	import type { Snippet } from "svelte";

	let {
		label,
		children,
		class: className,
	}: { label: string; children: Snippet; class?: string } = $props();
</script>

<div role="status" aria-busy="true" class={cn("flex min-w-0 flex-col gap-3", className)}>
	<span class="sr-only">{label}</span>
	{@render children()}
</div>
