<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import type { Drafts } from "#lib/drafts.svelte.js";
	import { reviewBodyMaxLength } from "./review";

	type Choice = { label: string; publish: boolean };

	let {
		drafts,
		draft,
		label,
		placeholder,
		primary,
		secondary,
		onsubmit,
	}: {
		drafts: Drafts;
		draft: string;
		label: string;
		placeholder: string;
		primary: Choice;
		secondary?: Choice;
		onsubmit: (body: string, publish: boolean) => Promise<string | null>;
	} = $props();

	const body = $derived(drafts.of(draft));

	let failure = $state<string | null>(null);
	let sending = $state("");

	const pending = new Pending();

	async function send(choice: Choice) {
		const said = body.trim();
		const sent = draft;

		if (said === "") return;

		await pending.once("send", async () => {
			sending = choice.label;
			failure = null;
			failure = await onsubmit(said, choice.publish);
			if (failure === null) drafts.close(sent);
		});
	}

	function keyed(event: KeyboardEvent) {
		if (event.key === "Escape" && !pending.any) {
			event.preventDefault();
			drafts.close(draft);
		}

		if (event.key === "Enter" && (event.metaKey || event.ctrlKey)) {
			event.preventDefault();
			void send(primary);
		}
	}
</script>

<div class="flex min-w-0 flex-col gap-2 font-sans">
	<Textarea
		bind:value={() => body, (text) => drafts.write(draft, text)}
		{@attach drafts.focusOnce(draft)}
		rows={3}
		maxlength={reviewBodyMaxLength}
		readonly={pending.any}
		aria-label={label}
		{placeholder}
		onkeydown={keyed}
	/>
	<ActionGroup>
		<Button
			size="sm"
			loading={pending.any && sending === primary.label}
			disabled={pending.any || body.trim() === ""}
			onclick={() => send(primary)}
		>
			{primary.label}
		</Button>
		{#if secondary}
			<Button
				variant="secondary"
				size="sm"
				loading={pending.any && sending === secondary.label}
				disabled={pending.any || body.trim() === ""}
				onclick={() => send(secondary)}
			>
				{secondary.label}
			</Button>
		{/if}
		<Button variant="ghost" size="sm" disabled={pending.any} onclick={() => drafts.close(draft)}>Cancel</Button>
		<Metadata size="micro">Markdown works. Ctrl or ⌘ with Enter sends it.</Metadata>
	</ActionGroup>
	<ControlFailure line={failure} />
</div>
