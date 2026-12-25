<script lang="ts">
	let { id, class: className }: { id: string; class?: string } = $props();
</script>

<svg class={className} aria-hidden="true"><use href="#{id}" /></svg>
