<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { focusNext } from "#lib/keep-focus.js";
	import { Pending } from "#lib/api/pending.svelte.js";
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
		now,
		timezone,
		oncancel,
		onrestart,
		onretain,
	}: {
		execution: Execution;
		now: string;
		timezone: string;
		oncancel: () => Promise<string | null>;
		onrestart: () => Promise<string | null>;
		onretain: () => Promise<string | null>;
	} = $props();

	const pending = new Pending();

	let confirming = $state(false);
	let failure = $state<string | null>(null);
	let region = $state<HTMLElement | null>(null);
	let stop = $state<HTMLElement | null>(null);
	let keep = $state<HTMLElement | null>(null);

	function confirmStop(asking: boolean) {
		confirming = asking;
		void focusNext(() => (asking ? keep : stop));
	}

	async function ask(key: "stop" | "restart" | "retain", run: () => Promise<string | null>) {
		await pending.once(key, async () => {
			failure = null;
			failure = await run();
			if (key === "stop" && failure === null) confirming = false;
		});

		await focusNext(
			() => stop,
			() => region
		);
	}

	const clock = $derived(retentionClock(execution, now));

	const stopping = $derived(stopCopy(execution));

	const deadline = $derived(
		clock.kind === "holding" ? clock.until : clock.kind === "given_back" ? clock.at : now
	);
</script>

<div bind:this={region} class="flex min-w-0 flex-col gap-1.5">
	<ActionGroup>
		{#if canRestart(execution)}
			<Button size="sm" loading={pending.busy("restart")} onclick={() => ask("restart", onrestart)}>Run it again</Button>
		{/if}

		{#if canRetain(execution)}
			<Button
				variant="secondary"
				size="sm"
				loading={pending.busy("retain")}
				onclick={() => ask("retain", onretain)}
			>
				Keep it an hour longer
			</Button>
		{/if}

		{#if canCancel(execution)}
			{#if confirming}
				<Metadata>{stopping.ask}</Metadata>
				<Button
					variant="destructive"
					size="sm"
					loading={pending.busy("stop")}
					onclick={() => ask("stop", oncancel)}
				>
					{stopping.confirm}
				</Button>
				<Button
					bind:ref={keep}
					variant="ghost"
					size="sm"
					disabled={pending.busy("stop")}
					onclick={() => confirmStop(false)}
				>
					{stopping.keep}
				</Button>
			{:else}
				<Button bind:ref={stop} variant="secondary" size="sm" onclick={() => confirmStop(true)}>
					{stopping.action}
				</Button>
			{/if}
		{/if}
	</ActionGroup>

	<ControlFailure line={failure} />

	{#if shouldShowRetention(execution)}
		<SupportingText size="micro">
			{retentionLine(clock, onDateAndTime(deadline, timezone))}
		</SupportingText>
	{/if}
</div>
