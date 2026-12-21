<script lang="ts">
	import type { Snippet } from "svelte";
	import Wordmark from "#lib/components/norn/wordmark.svelte";

	let { banner, children }: { banner?: Snippet; children: Snippet } = $props();
</script>

<div class="flex min-h-dvh flex-col bg-background">
	{@render banner?.()}

	<main class="mx-auto my-2 flex w-[calc(100%-1rem)] max-w-210 flex-1 flex-col rounded-xl bg-card px-5 py-8 sm:my-8 sm:px-12 sm:py-12">
		{@render children()}
	</main>

	<footer
		class="flex flex-none items-center justify-center gap-2 px-4 pt-3 pb-[calc(--spacing(6)+env(safe-area-inset-bottom))] text-xs text-muted-foreground"
	>
		<span>Published with</span>
		<Wordmark />
	</footer>
</div>
