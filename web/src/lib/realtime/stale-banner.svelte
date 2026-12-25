<script lang="ts">
	import { refreshAll } from "$app/navigation";
	import RefreshNotice from "#lib/components/norn/refresh-notice.svelte";

	let { shown, off = false }: { shown: boolean; off?: boolean } = $props();
</script>

{#if shown}
	<RefreshNotice
		title={off ? "Live updates are off" : "Not receiving updates"}
		onrefresh={() => refreshAll()}
	>
		What you are looking at may be out of date. Everything still works &mdash; changes you make
		are saved as normal.
	</RefreshNotice>
{/if}
