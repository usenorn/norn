<script lang="ts">
	import { navigating } from "$app/state";
	import { Progress } from "#lib/components/ui/progress/index.js";
</script>

{#if navigating.to && !navigating.shallow}
	<Progress
		indeterminate
		surface="page"
		aria-label="Loading page"
		class="pointer-events-none fixed inset-x-0 top-0 z-50"
	/>
{/if}
