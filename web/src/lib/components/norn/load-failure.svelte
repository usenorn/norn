<script lang="ts">
	import Notice from "./notice.svelte";
	import Retry from "./retry.svelte";

	let {
		resource,
		detail,
		retry = false,
		source,
	}: { resource: string; detail?: string; retry?: boolean; source?: string } = $props();
</script>

<Notice variant="destructive" title="Couldn’t load {resource}">
	{#if detail}
		<p class="mb-2">{detail}</p>
	{/if}
	{#if retry}
		<Retry {source} />
	{:else}
		Reload the page to try again.
	{/if}
</Notice>
