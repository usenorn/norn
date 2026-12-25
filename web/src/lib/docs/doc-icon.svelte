<script lang="ts" module>
	import FileText from "@lucide/svelte/icons/file-text";

	export const docIcon = { id: "doc-icon", icon: FileText };
</script>

<script lang="ts">
	import RepeatedIcon from "#lib/components/norn/repeated-icon.svelte";

	let { class: className }: { class?: string } = $props();
</script>

<RepeatedIcon id={docIcon.id} class={className} />
