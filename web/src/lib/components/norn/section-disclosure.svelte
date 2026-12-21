<script lang="ts">
	import type { Snippet } from "svelte";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";

	let { title, expanded = false, children }: {
		title: string;
		expanded?: boolean;
		children: Snippet;
	} = $props();
</script>

<details open={expanded} class="min-w-0 rounded-lg border border-line-subtle bg-card open:[&>summary>svg]:rotate-180">
	<summary class="flex min-h-11 cursor-pointer list-none items-center justify-between gap-3 rounded-lg px-4 py-2 text-md font-medium text-foreground motion-control hover:bg-accent [&::-webkit-details-marker]:hidden">
		{title}
		<ChevronDown class="size-icon-row shrink-0 text-muted-foreground motion-control" aria-hidden="true" />
	</summary>
	<div class="flex min-w-0 flex-col gap-5 border-t border-line-subtle p-4 sm:p-5">
		{@render children()}
	</div>
</details>
