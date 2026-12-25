<script lang="ts">
	import Notice from "#lib/components/norn/notice.svelte";
	import Retry from "#lib/components/norn/retry.svelte";
</script>

<Notice variant="muted" title="This page may be out of date">
	Norn could not be reached just now. It keeps trying.
	{#snippet actions()}
		<Retry />
	{/snippet}
</Notice>
