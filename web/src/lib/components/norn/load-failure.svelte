<script lang="ts">
	import Notice from "./notice.svelte";
	import Retry from "./retry.svelte";

	let { resource, retry = false }: { resource: string; retry?: boolean } = $props();
</script>

<Notice variant="destructive" title="Couldn’t load {resource}">
	{#if retry}
		<Retry />
	{:else}
		Reload the page to try again.
	{/if}
</Notice>
