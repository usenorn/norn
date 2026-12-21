<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import StepList from "#lib/components/norn/step-list.svelte";
	import RunState from "./run-state.svelte";
	import { lifecycleSteps } from "./plans";
	import { elapsed } from "#lib/time.js";
	import {
		elapsedLabel,
		slotLine,
		standingLine,
		type Execution,
		type ExecutionRunner,
	} from "./executions";

	let {
		execution,
		runner,
		now,
	}: {
		execution: Execution;
		runner?: ExecutionRunner;
		now: string;
	} = $props();

	const from = $derived(execution.startedAt ?? execution.queuedAt);
	const to = $derived(execution.finishedAt ?? now);
	const ran = $derived(elapsed(from, to));
	const slots = $derived(slotLine(runner));

	const facts = $derived(
		[
			{ label: "Coding agent", value: execution.params.tool || "The machine's own" },
			{ label: "Model", value: execution.params.model || "The machine's own" },
			{ label: "Machine", value: execution.runnerName || "None yet" },
			{ label: "Folder", value: execution.codebaseName || "None yet" },
			{ label: "Slots", value: slots ?? "No machine yet" },
		].filter((fact) => fact.value !== "")
	);
</script>

<header class="flex min-w-0 flex-col gap-3">
	<div class="flex min-w-0 flex-wrap items-baseline gap-x-3 gap-y-1">
		<Heading as="h1" size="title">{execution.issueTitle || execution.reference}</Heading>
		<RunState state={execution.state} />
		<Metadata format="number">
			{elapsedLabel(execution.state)}
			{ran}
		</Metadata>
		{#if execution.attempt > 1}
			<Metadata size="micro" format="number">attempt {execution.attempt}</Metadata>
		{/if}
	</div>

	{#if execution.issueTitle && execution.reference !== execution.issueReference}
		<p class="text-xs text-muted-foreground">
			{execution.reference}
		</p>
	{/if}

	<p class="max-w-prose text-sm leading-normal break-words text-muted-foreground text-pretty">
		{standingLine(execution)}
	</p>

	<nav aria-label="Where this run is" class="max-sm:[&_li:not([aria-current])]:hidden">
		<StepList steps={lifecycleSteps(execution)} orientation="horizontal" />
	</nav>

	{#if execution.requirementsMoved}
		<p
			class="max-w-prose rounded-md border border-line-strong px-2.5 py-1.75 text-sm leading-normal text-ink-900 text-pretty"
		>
			The description has been written since this run was given it. What it built answers the
			text it was handed, not the text the issue reads now.
		</p>
	{/if}

	<dl class="grid grid-cols-2 gap-x-4 gap-y-3 border-t border-line-subtle pt-3 sm:grid-cols-3 xl:grid-cols-5">
		{#each facts as fact (fact.label)}
			<div class="flex min-w-0 flex-col gap-0.5">
				<dt><Eyebrow>{fact.label}</Eyebrow></dt>
				<dd class="truncate text-sm text-ink-700" title={fact.value}>{fact.value}</dd>
			</div>
		{/each}
	</dl>
</header>
