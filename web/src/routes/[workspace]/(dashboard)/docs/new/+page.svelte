<script lang="ts">
	import { page } from "$app/state";
	import NewDocScreen from "./new-doc-screen.svelte";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();
</script>

{#key page.url.searchParams.get("parent")}
	<NewDocScreen {data} />
{/key}
