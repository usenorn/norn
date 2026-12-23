<script lang="ts">
	import { tick } from "svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import { superForm, type Infer, type SuperValidated } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import {
		capabilityFailureMessage,
		type AgentCapabilityFailure,
		type McpConnectOutcome,
	} from "./agent-capabilities";
	import { mcpConnectFormId, mcpConnectSchema } from "./agent-capability-schemas";

	let {
		data,
		outcome,
		submitting = $bindable(false),
	}: {
		data: SuperValidated<Infer<typeof mcpConnectSchema>, AgentCapabilityFailure>;
		outcome: McpConnectOutcome;
		submitting?: boolean;
	} = $props();

	let element = $state<HTMLFormElement | null>(null);
	let started = $state<string | null>(null);

	// svelte-ignore state_referenced_locally
	const form = superForm(data, {
		id: mcpConnectFormId,
		validators: zod4Client(mcpConnectSchema),
		invalidateAll: false,
		onError: () => {
			message.set({ kind: "unavailable" });
		},
	});
	const { form: formData, enhance, message, submitting: sending } = form;

	$effect(() => {
		submitting = $sending;
	});

	export function choose(serverId: string) {
		$formData.serverId = serverId;
	}

	export async function start(serverId: string) {
		choose(serverId);
		started = serverId;
		await tick();
		element?.requestSubmit();
		started = null;
	}
</script>

<form bind:this={element} method="POST" action="?/connect" id={mcpConnectFormId} use:enhance hidden>
	<input type="hidden" name="workspaceId" value={$formData.workspaceId} />
	<input type="hidden" name="returnTo" value={$formData.returnTo} />
	{#if started}<input type="hidden" name="serverId" value={started} />{/if}
</form>

<div aria-live="polite">
	{#if $message}
		<Notice variant="destructive" title="The sign-in could not start">
			{capabilityFailureMessage($message)}
		</Notice>
	{:else if outcome.kind === "connected"}
		<Notice variant="success" title="Signed in">
			Runs now reach this server with the account you signed in with.
		</Notice>
	{:else if outcome.kind === "refused"}
		<Notice variant="warning" title="The sign-in was cancelled">
			The provider did not grant access. Sign in again when you are ready.
		</Notice>
	{:else if outcome.kind === "expired"}
		<Notice variant="warning" title="That sign-in took too long">
			It was already used, or it expired. Start it again.
		</Notice>
	{:else if outcome.kind === "removed"}
		<Notice variant="muted" title="The server was removed">
			It was deleted while the sign-in was open, so nothing was saved.
		</Notice>
	{:else if outcome.kind === "failed"}
		<Notice variant="destructive" title="The sign-in did not finish">
			The provider did not hand back a token Norn could use.
			{#if outcome.reference}
				Reference <code class="font-mono text-2xs">{outcome.reference}</code>.
			{/if}
		</Notice>
	{/if}
</div>
