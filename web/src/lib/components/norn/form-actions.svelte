<script lang="ts">
	import type { Snippet } from "svelte";

	let { children }: { children: Snippet } = $props();
</script>

<div class="sticky bottom-0 z-10 flex min-h-14 flex-wrap items-center justify-end gap-2 border-t border-line-subtle bg-card py-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
	{@render children()}
</div>
