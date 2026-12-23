<script lang="ts">
	import Check from "@lucide/svelte/icons/check";
	import Copy from "@lucide/svelte/icons/copy";
	import { Button } from "#lib/components/ui/button/index.js";
	import { copyRefusedLine } from "#lib/clipboard.js";
	import { showFailure } from "#lib/toast/toasts.js";

	let {
		text,
		label = "Copy",
		variant = "secondary",
	}: { text: string; label?: string; variant?: "secondary" | "ghost" } = $props();

	const saidForMs = 2000;

	let copied = $state.raw<string | null>(null);

	$effect(() => {
		if (copied === null) return;

		const timer = setTimeout(() => (copied = null), saidForMs);

		return () => clearTimeout(timer);
	});

	async function copy() {
		const asked = text;

		copied = null;

		try {
			await navigator.clipboard.writeText(asked);
			copied = asked;
		} catch {
			showFailure(copyRefusedLine, { detail: "Select the text and copy it yourself." });
		}
	}
</script>

<Button {variant} size="sm" class="w-max" onclick={copy}>
	{#if copied === text}
		<Check aria-hidden="true" />
	{:else}
		<Copy aria-hidden="true" />
	{/if}
	<span aria-live="polite">{copied === text ? "Copied" : label}</span>
</Button>
