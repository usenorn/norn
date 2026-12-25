<script lang="ts">
	import TeamScreen from "./team-screen.svelte";
	import type { PageProps } from "./$types";

	let { data, params }: PageProps = $props();
</script>

{#key params.teamKey}
	<TeamScreen {data} />
{/key}
