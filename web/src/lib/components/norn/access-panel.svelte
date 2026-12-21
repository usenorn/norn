<script lang="ts">
	import { cn } from "#lib/utils.js";
	import type { Snippet } from "svelte";

	let { children, class: className }: { children: Snippet; class?: string } = $props();
</script>

<div class={cn("w-full max-w-form", className)}>
	<div class="flex min-w-0 flex-col gap-[var(--access-section-gap,1.5rem)]">
		{@render children()}
	</div>
</div>
