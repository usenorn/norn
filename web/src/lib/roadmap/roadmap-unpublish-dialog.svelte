<script lang="ts">
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import * as AlertDialog from "#lib/components/ui/alert-dialog/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Button } from "#lib/components/ui/button/index.js";

	let {
		open,
		unpublishing: shown = false,
		onconfirm,
		oncancel,
	}: { open: boolean; unpublishing?: boolean; onconfirm: () => Promise<string | null>; oncancel: () => void } = $props();

	let asking = $state(false);
	let failure = $state<string | null>(null);

	const unpublishing = $derived(shown || asking);

	async function confirm() {
		if (asking) return;

		asking = true;
		failure = null;

		try {
			failure = await (onconfirm());
			if (failure === null) oncancel();
		} finally {
			asking = false;
		}
	}

	function leave() {
		failure = null;
		oncancel();
	}
</script>

<AlertDialog.Root
	{open}
	onOpenChange={(next) => {
		if (!next && !unpublishing) leave();
	}}
>
	<AlertDialog.Content size="sm">
		<AlertDialog.Header>
			<Eyebrow tone="danger">Takes effect immediately</Eyebrow>
			<AlertDialog.Title>Take the public roadmap down</AlertDialog.Title>
			<AlertDialog.Description>
				The public page stops showing anything at once. Your draft stays as it is, so you can publish it again
				later.
			</AlertDialog.Description>
		</AlertDialog.Header>

		<SupportingText>
			Copies people already made of the public page, such as screenshots or saved pages, cannot be taken back.
		</SupportingText>

		{#if failure}
			<Notice variant="destructive" title="That did not go through">{failure}</Notice>
		{/if}

		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={unpublishing}>Cancel</AlertDialog.Cancel>
			<Button variant="destructive" loading={unpublishing} onclick={confirm}>
				{unpublishing ? "Unpublishing" : "Unpublish"}
			</Button>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
