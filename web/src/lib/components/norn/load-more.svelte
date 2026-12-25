<script lang="ts">
	import { Button } from "#lib/components/ui/button/index.js";
	import { moreFailedLine } from "#lib/api/listed.js";

	let { loading, failed, onmore }: { loading: boolean; failed: boolean; onmore: () => void } =
		$props();
</script>

<div class="flex flex-col items-center gap-2 px-4 py-3">
	<Button variant="secondary" size="sm" {loading} onclick={onmore}>Load more</Button>
	{#if failed}
		<p role="alert" class="text-center text-sm text-destructive">{moreFailedLine}</p>
	{/if}
</div>
