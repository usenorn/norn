<script lang="ts">
	import { scrollFocus } from "#lib/shortcuts/scroll-focus.js";
	import type { Snippet } from "svelte";

	let {
		header,
		reserveActions = false,
		children,
	}: { header: Snippet; reserveActions?: boolean; children: Snippet } = $props();
</script>

<div {@attach scrollFocus} role="group" aria-label="Settings content" class={["settings-scroll min-h-0 flex-1 overflow-y-auto focus-visible:-outline-offset-2", reserveActions && "scroll-pb-28 sm:scroll-pb-20"]}>
	<div class="settings-column">
		<header class="settings-heading bg-card">
			{@render header()}
		</header>
		<div
			class={[
				"settings-content motion-reveal flex min-w-0 flex-col gap-6 pt-4 @min-[34rem]/settings:pt-5 @min-[54rem]/settings:pt-6",
				reserveActions
					? "pb-[calc(--spacing(28)+env(safe-area-inset-bottom))] sm:pb-[calc(--spacing(20)+env(safe-area-inset-bottom))]"
					: "pb-[calc(--spacing(10)+env(safe-area-inset-bottom))]",
			]}
		>
			{@render children()}
		</div>
	</div>
</div>

<style>
	.settings-scroll {
		scrollbar-gutter: stable both-edges;
	}

	@media (width >= 60rem) and (height >= 40rem) {
		.settings-scroll {
			scroll-padding-top: 144px;
		}

		.settings-heading {
			position: sticky;
			top: 0;
			z-index: 5;
		}
	}
</style>
