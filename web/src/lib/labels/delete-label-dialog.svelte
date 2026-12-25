<script lang="ts">
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import * as AlertDialog from "#lib/components/ui/alert-dialog/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { issueCount, labelFailureMessage, mergeTargets, type Label, type UsageRead } from "./labels";

	let {
		open = $bindable(false),
		label,
		labels,
		usage,
		onconfirm,
		onretry,
		onmergeinstead,
	}: {
		open?: boolean;
		label: Label | null;
		labels: Label[];
		usage: UsageRead;
		onconfirm: () => Promise<string | null>;
		onretry: () => void;
		onmergeinstead: () => void;
	} = $props();

	let removing = $state(false);
	let failure = $state<string | null>(null);

	$effect(() => {
		if (!open) failure = null;
	});

	async function remove() {
		if (removing) return;

		removing = true;
		failure = null;

		try {
			failure = await onconfirm();
			if (failure === null) open = false;
		} finally {
			removing = false;
		}
	}

	const canMerge = $derived(label ? mergeTargets(label, labels).length > 0 : false);
	const inUse = $derived(usage.kind === "counted" && usage.issues > 0);
	const refused = $derived(usage.kind === "refused");
</script>

<AlertDialog.Root
	{open}
	onOpenChange={(next) => {
		if (!next && !removing) open = false;
	}}
>
	<AlertDialog.Content size="sm">
		<AlertDialog.Header>
			<Eyebrow tone={inUse || refused ? "danger" : "muted"}>
				{#if refused}
					Cannot check
				{:else if usage.kind === "counting"}
					Checking
				{:else if inUse}
					In use
				{:else}
					Not in use
				{/if}
			</Eyebrow>
			<AlertDialog.Title class="flex flex-wrap items-center gap-2">
				<span>Delete</span>
				{#if label}
					<Tag name={label.name} color={label.color} />
				{/if}
			</AlertDialog.Title>
			<AlertDialog.Description>
				{#if usage.kind === "counting"}
					Counting the issues it is on…
				{:else if usage.kind === "refused"}
					{labelFailureMessage(usage.failure)} Until the count comes back, deleting stays unavailable,
					because the number has to be sent with the deletion.
				{:else if usage.issues === 0}
					It is on no issues, so nothing else changes.
				{:else}
					It comes off {issueCount(usage.issues)}. Nothing else about those issues changes.
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>

		{#if canMerge && !refused}
			<SupportingText>
				Merging into another label keeps the history. Deleting does not.
			</SupportingText>
		{/if}

		{#if failure}
			<Notice variant="destructive" title="That did not go through">{failure}</Notice>
		{/if}

		<AlertDialog.Footer>
			{#if canMerge}
				<Button variant="ghost" class="sm:mr-auto" disabled={removing} onclick={onmergeinstead}>
					Merge instead
				</Button>
			{/if}
			<AlertDialog.Cancel disabled={removing}>Cancel</AlertDialog.Cancel>
			{#if refused}
				<Button disabled={removing} onclick={onretry}>Try again</Button>
			{:else}
				<Button
					variant="destructive"
					loading={removing}
					disabled={usage.kind !== "counted"}
					onclick={remove}
				>
					{removing ? "Deleting" : usage.kind === "counted" ? "Delete anyway" : "Checking"}
				</Button>
			{/if}
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
