<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { untrack } from "svelte";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import { reviewBodyMaxLength } from "./review";

	type Choice = { label: string; publish: boolean };

	let {
		label,
		initial = "",
		placeholder,
		primary,
		secondary,
		onsubmit,
		oncancel,
	}: {
		label: string;
		initial?: string;
		placeholder: string;
		primary: Choice;
		secondary?: Choice;
		onsubmit: (body: string, publish: boolean) => Promise<string | null>;
		oncancel: () => void;
	} = $props();

	let body = $state(untrack(() => initial));
	let failure = $state<string | null>(null);
	let sending = $state("");
	let field = $state<HTMLTextAreaElement | null>(null);

	const pending = new Pending();

	$effect(() => {
		field?.focus();
	});

	async function send(choice: Choice) {
		const said = body.trim();

		if (said === "") return;

		await pending.once("send", async () => {
			sending = choice.label;
			failure = null;
			failure = await onsubmit(said, choice.publish);
		});
	}

	function keyed(event: KeyboardEvent) {
		if (event.key === "Escape" && !pending.any) {
			event.preventDefault();
			oncancel();
		}

		if (event.key === "Enter" && (event.metaKey || event.ctrlKey)) {
			event.preventDefault();
			void send(primary);
		}
	}
</script>

<div class="flex min-w-0 flex-col gap-2 font-sans">
	<Textarea
		bind:ref={field}
		bind:value={body}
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
		<Button variant="ghost" size="sm" disabled={pending.any} onclick={oncancel}>Cancel</Button>
		<Metadata size="micro">Markdown works. Ctrl or ⌘ with Enter sends it.</Metadata>
	</ActionGroup>
	<ControlFailure line={failure} />
</div>
