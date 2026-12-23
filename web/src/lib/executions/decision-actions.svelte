<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";

	let {
		blocked,
		approveLabel,
		confirmPrompt,
		confirmLabel,
		requestLabel,
		feedbackLabel,
		feedbackPlaceholder,
		sendLabel,
		sendHint,
		feedbackMaxLength,
		onapprove,
		onrequest,
	}: {
		blocked?: string;
		approveLabel: string;
		confirmPrompt: string;
		confirmLabel: string;
		requestLabel: string;
		feedbackLabel: string;
		feedbackPlaceholder: string;
		sendLabel: string;
		sendHint: string;
		feedbackMaxLength: number;
		onapprove: () => Promise<string | null>;
		onrequest: (feedback: string) => Promise<string | null>;
	} = $props();

	const blockedId = $props.id();

	let confirming = $state(false);
	let asking = $state(false);
	let feedback = $state("");
	let failure = $state<string | null>(null);

	const pending = new Pending();
	const working = $derived(pending.any);

	async function approve() {
		await pending.once("approve", async () => {
			failure = null;
			failure = await onapprove();
			if (failure === null) confirming = false;
		});
	}

	async function send() {
		const said = feedback.trim();

		if (said === "") return;

		await pending.once("request", async () => {
			failure = null;
			failure = await onrequest(said);

			if (failure !== null) return;

			asking = false;
			feedback = "";
		});
	}
</script>

<div class="flex min-w-0 flex-col gap-2">
	<ActionGroup>
		{#if confirming}
			<Metadata>{confirmPrompt}</Metadata>
			<Button
				size="sm"
				loading={pending.busy("approve")}
				onclick={approve}
			>
				{confirmLabel}
			</Button>
			<Button variant="ghost" size="sm" disabled={working} onclick={() => (confirming = false)}>
				Not yet
			</Button>
		{:else if !asking}
			<Button
				size="sm"
				disabled={working || blocked !== undefined}
				aria-describedby={blocked ? blockedId : undefined}
				onclick={() => (confirming = true)}
			>
				{approveLabel}
			</Button>
			<Button variant="secondary" size="sm" disabled={working} onclick={() => (asking = true)}>
				{requestLabel}
			</Button>
		{/if}
	</ActionGroup>

	<ControlFailure line={failure} />

	{#if blocked && !asking}
		<p id={blockedId} class="text-2xs text-muted-foreground">{blocked}</p>
	{/if}

	{#if asking}
		<div class="flex min-w-0 flex-col gap-2">
			<Textarea
				bind:value={feedback}
				rows={3}
				maxlength={feedbackMaxLength}
				disabled={working}
				aria-label={feedbackLabel}
				placeholder={feedbackPlaceholder}
			/>
			<ActionGroup>
				<Button size="sm" loading={pending.busy("request")} disabled={feedback.trim() === ""} onclick={send}>
					{sendLabel}
				</Button>
				<Button
					variant="ghost"
					size="sm"
					disabled={working}
					onclick={() => {
						asking = false;
						feedback = "";
					}}
				>
					Cancel
				</Button>
				<Metadata size="micro">{sendHint}</Metadata>
			</ActionGroup>
		</div>
	{/if}
</div>
