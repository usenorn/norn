<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { refreshAll } from "$app/navigation";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";

	let trying = $state(false);

	async function tryAgain() {
		trying = true;

		try {
			await refreshAll();
		} finally {
			trying = false;
		}
	}

	const title = $derived(page.status === 404 ? "Not found" : "Couldn’t open this page");
</script>

<svelte:head><title>{title} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col overflow-auto">
	<div class="my-auto flex flex-col items-center gap-4 px-6 py-12 text-center">
		<Illustration subject="offline" />

		<div class="flex max-w-form flex-col items-center gap-1.5">
			<Eyebrow>Error {page.status}</Eyebrow>
			<Heading as="h1">{title}</Heading>
			<SupportingText>
				{page.error?.message}
			</SupportingText>
		</div>

		<Button variant="outline" size="sm" loading={trying} onclick={tryAgain}>Try again</Button>

		{#if page.error?.reference}
			<p class="font-mono text-xs break-all text-muted-foreground">
				Reference {page.error.reference}
			</p>
		{/if}
	</div>
</div>
