<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import { Spinner } from "#lib/components/ui/spinner/index.js";
	import X from "@lucide/svelte/icons/x";
	import CircleX from "@lucide/svelte/icons/circle-x";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import ProgressBar from "#lib/components/norn/progress-bar.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { failures, outcomeLabel, settled, summary, type BulkActionResult } from "#lib/issues/bulk.js";

	let {
		result,
		unreadable = false,
		working = false,
		onretry,
		onretryfailed,
		ondismiss,
	}: {
		result: BulkActionResult;
		unreadable?: boolean;
		working?: boolean;
		onretry?: () => void;
		onretryfailed?: () => void;
		ondismiss?: () => void;
	} = $props();

	const running = $derived(!settled(result.status) && !unreadable);
	const notApplied = $derived(failures(result));
	const failed = $derived(result.status === "failed" || notApplied.length > 0);
	const progress = $derived({
		notStarted: Math.max((result.expected ?? result.processed) - result.processed, 0),
		active: 0,
		complete: result.processed,
		abandoned: 0,
	});
</script>

<Alert.Root
	variant={(failed || unreadable) && !running ? "destructive" : "default"}
	role={running ? "status" : "alert"}
	aria-live={running ? "polite" : undefined}
>
	{#if running}
		<Spinner aria-hidden="true" />
		<Alert.Title>Working through the selection</Alert.Title>
	{:else if unreadable}
		<CircleX aria-hidden="true" />
		<Alert.Title>We lost sight of this change</Alert.Title>
	{:else if failed}
		<CircleX aria-hidden="true" />
		<Alert.Title>{notApplied.length > 0 ? "Some issues did not change" : "The bulk change failed"}</Alert.Title>
	{:else}
		<Stitch />
		<Alert.Title>Done</Alert.Title>
	{/if}

	<Alert.Description>
		<span class="block">
			{unreadable
				? "It may still be running. Nothing was undone, and asking again is safe."
				: summary(result)}
		</span>

		{#if running}
			<span class="mt-2 block">
				<ProgressBar progress={progress} label={false} />
				{#if result.expected == null}
					<Metadata format="number">
						This set is still being worked out, so there is no finish line to show yet.
					</Metadata>
				{/if}
			</span>
		{/if}

		{#if notApplied.length > 0}
			<ul class="mt-2 flex flex-col gap-0.5">
				{#each notApplied as outcome (outcome.issueId)}
					<li class="flex items-baseline gap-2 text-sm">
						<span class="font-mono text-xs">{outcome.reference || "an issue"}</span>
						<Metadata>{outcomeLabel(outcome.outcome)}</Metadata>
					</li>
				{/each}
			</ul>
		{/if}

		{#if unreadable && onretry}
			<span class="mt-2 block">
				<Button variant="secondary" size="sm" disabled={working} onclick={onretry}>
					Check again
				</Button>
			</span>
		{:else if !running && notApplied.length > 0 && onretryfailed}
			<span class="mt-2 block">
				<Button variant="secondary" size="sm" disabled={working} onclick={onretryfailed}>
					Try the {notApplied.length === 1 ? "one" : `${notApplied.length}`} that did not change
				</Button>
			</span>
		{/if}
	</Alert.Description>

	{#if !running && ondismiss}
		<Alert.Action>
			<Button variant="ghost" size="icon-xs" aria-label="Dismiss this result" onclick={ondismiss}>
				<X aria-hidden="true" />
			</Button>
		</Alert.Action>
	{/if}
</Alert.Root>
