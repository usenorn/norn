<script lang="ts">
	import Notice from "#lib/components/norn/notice.svelte";
	import * as AlertDialog from "#lib/components/ui/alert-dialog/index.js";
	import { Button } from "#lib/components/ui/button/index.js";

	let {
		open = $bindable(false),
		title,
		description,
		action,
		destructive = true,
		onconfirm,
		landing,
	}: {
		open?: boolean;
		title: string;
		description: string;
		action: string;
		destructive?: boolean;
		onconfirm: () => Promise<string | null>;
		landing?: () => HTMLElement | null;
	} = $props();

	let confirming = $state(false);
	let failure = $state<string | null>(null);

	async function confirm() {
		if (confirming) return;

		confirming = true;
		failure = null;

		try {
			failure = await onconfirm();
			if (failure === null) open = false;
		} finally {
			confirming = false;
		}
	}

	function land(event: Event) {
		const target = landing?.();

		if (!target) return;

		event.preventDefault();
		target.scrollIntoView({ block: "center" });
		target.focus({ preventScroll: true });
	}
</script>

<AlertDialog.Root
	{open}
	onOpenChange={(next) => {
		if (confirming) return;

		open = next;
		if (!next) failure = null;
	}}
>
	<AlertDialog.Content size="sm" onCloseAutoFocus={land}>
		<AlertDialog.Header>
			<AlertDialog.Title>{title}</AlertDialog.Title>
			<AlertDialog.Description>{description}</AlertDialog.Description>
		</AlertDialog.Header>

		{#if failure}
			<Notice variant="destructive" title="That did not go through">{failure}</Notice>
		{/if}

		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={confirming}>Cancel</AlertDialog.Cancel>
			<Button variant={destructive ? "destructive" : "default"} loading={confirming} onclick={confirm}>{action}</Button>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
