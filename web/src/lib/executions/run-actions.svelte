<script lang="ts">
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { onDateAndTime } from "#lib/time.js";
	import {
		canCancel,
		canRestart,
		canRetain,
		retentionClock,
		retentionLine,
		shouldShowRetention,
		stopCopy,
		type Execution,
	} from "./executions";

	let {
		execution,
		working,
		now,
		timezone,
		oncancel,
		onrestart,
		onretain,
	}: {
		execution: Execution;
		working: boolean;
		now: string;
		timezone: string;
		oncancel: () => void;
		onrestart: () => void;
		onretain: () => void;
	} = $props();

	let confirming = $state(false);

	const clock = $derived(retentionClock(execution, now));

	const stopping = $derived(stopCopy(execution));

	const deadline = $derived(
		clock.kind === "holding" ? clock.until : clock.kind === "given_back" ? clock.at : now
	);
</script>

<div class="flex min-w-0 flex-col gap-1.5">
	<ActionGroup>
		{#if canRestart(execution)}
			<Button size="sm" disabled={working} onclick={onrestart}>Run it again</Button>
		{/if}

		{#if canRetain(execution)}
			<Button variant="secondary" size="sm" disabled={working} onclick={onretain}>
				Keep it an hour longer
			</Button>
		{/if}

		{#if canCancel(execution)}
			{#if confirming}
				<Metadata>{stopping.ask}</Metadata>
				<Button
					variant="destructive"
					size="sm"
					disabled={working}
					onclick={() => {
						confirming = false;
						oncancel();
					}}
				>
					{stopping.confirm}
				</Button>
				<Button variant="ghost" size="sm" disabled={working} onclick={() => (confirming = false)}>
					{stopping.keep}
				</Button>
			{:else}
				<Button variant="secondary" size="sm" disabled={working} onclick={() => (confirming = true)}>
					{stopping.action}
				</Button>
			{/if}
		{/if}
	</ActionGroup>

	{#if shouldShowRetention(execution)}
		<SupportingText size="micro">
			{retentionLine(clock, onDateAndTime(deadline, timezone))}
		</SupportingText>
	{/if}
</div>
