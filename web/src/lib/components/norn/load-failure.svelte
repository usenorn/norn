<script lang="ts">
	import Notice from "./notice.svelte";
	import Retry from "./retry.svelte";

	let { resource, retry = false, source }: { resource: string; retry?: boolean; source?: string } = $props();
</script>

<Notice variant="destructive" title="Couldn’t load {resource}">
	{#if retry}
		<Retry {source} />
	{:else}
		Reload the page to try again.
	{/if}
</Notice>
