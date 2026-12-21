<script lang="ts">
	import { page } from "$app/state";
	import Beacon from "#lib/auth/beacon.svelte";
	import { authPath } from "#lib/auth/return-to.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Wordmark from "#lib/components/norn/wordmark.svelte";
	import type { LayoutProps } from "./$types";

	let { data, children }: LayoutProps = $props();
</script>

{#snippet signature()}
	<header>
		<a href={authPath(page.url, "/sign-in")} class="inline-flex" aria-label="Norn">
			<Wordmark />
		</a>
		{#if data.auth.selfHosted}
			<Eyebrow>Self-hosted</Eyebrow>
		{/if}
	</header>
{/snippet}

<Beacon {signature} {children} wide={page.route.id === "/(auth)/invite-teammates"} />

<style>
	header {
		display: flex;
		align-items: center;
		gap: 12px;
	}
</style>
