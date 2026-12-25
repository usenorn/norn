<script lang="ts">
	import ProjectScreen from "./project-screen.svelte";
	import type { PageProps } from "./$types";

	let { data, params }: PageProps = $props();
</script>

{#key params.slug}
	<ProjectScreen {data} />
{/key}
