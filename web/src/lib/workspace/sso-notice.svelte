<script lang="ts">
	import ShieldCheck from "@lucide/svelte/icons/shield-check";
	import Notice from "#lib/components/norn/notice.svelte";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { failureMessage, failureTitle, stageAdvice, type SsoOutcome } from "./sso";

	let { outcome, workspaceName }: { outcome: SsoOutcome; workspaceName: string } = $props();
</script>

<div aria-live="polite" class="empty:hidden">
	{#if outcome.kind === "verified"}
		<Alert.Root variant="success">
			<ShieldCheck aria-hidden="true" />
			<Alert.Title>The connection works</Alert.Title>
			<Alert.Description>
				Norn completed a full round trip to your provider and read a valid identity back.
			</Alert.Description>
		</Alert.Root>
	{:else if outcome.kind === "saved"}
		<Notice variant="success" title="Provider saved">
			Test the connection to confirm it works end to end. Saving always clears the last test,
			because a changed setting can break a connection that worked a moment ago.
		</Notice>
	{:else if outcome.kind === "removed"}
		<Alert.Root>
			<Stitch />
			<Alert.Title>Provider removed</Alert.Title>
			<Alert.Description>
				Nobody can sign into {workspaceName} through single sign-on any more. Existing sessions are
				untouched.
			</Alert.Description>
		</Alert.Root>
	{:else if outcome.kind === "failed"}
		{@const failure = outcome.failure}
		<Notice variant="destructive" title={failureTitle(failure)}>
			<span class="block">{failureMessage(failure)}</span>
			{#if failure.kind === "stage"}
				{#if failure.message !== stageAdvice[failure.stage]}
					<span class="mt-1 block">{stageAdvice[failure.stage]}</span>
				{/if}
				{#if failure.providerMessage}
					<span class="mt-2 block font-mono text-xs break-all">{failure.providerMessage}</span>
				{/if}
			{/if}
		</Notice>
	{/if}
</div>
