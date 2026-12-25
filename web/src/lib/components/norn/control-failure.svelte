<script lang="ts">
	let { line }: { line: string | null | undefined } = $props();
</script>

{#if line}
	<p role="alert" class="text-xs text-destructive">{line}</p>
{/if}
