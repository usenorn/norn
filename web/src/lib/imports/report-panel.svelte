<script lang="ts">
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import * as Table from "#lib/components/ui/table/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { onDateAndTime } from "#lib/time.js";
	import { revert } from "./steps";
	import {
		counted,
		failureMessage,
		outcomeLabel,
		phaseLabel,
		resourceLabel,
		revertible,
		type ImportReport,
		type ImportResource,
		type ImportRun,
	} from "./imports";

	let {
		workspaceId,
		run,
		report,
		timezone,
		onstarted,
	}: {
		workspaceId: string;
		run: ImportRun;
		report: ImportReport;
		timezone: string;
		onstarted: () => void;
	} = $props();

	let confirming = $state(false);

	const madeByResource = $derived(
		report.created.reduce<Map<ImportResource, number>>((counts, entry) => {
			counts.set(entry.resource, (counts.get(entry.resource) ?? 0) + 1);

			return counts;
		}, new Map())
	);
	const stillHere = $derived(report.created.filter((entry) => !entry.revertedAt).length);
	const takenBack = $derived(report.created.filter((entry) => entry.revertedAt).length);
	const kept = $derived(
		report.created.filter(
			(entry) =>
				entry.revertOutcome === "retained" ||
				entry.revertOutcome === "skipped_modified" ||
				entry.revertOutcome === "skipped_in_use"
		).length
	);

	async function takeBack(): Promise<string | null> {
		const started = await revert(workspaceId, run.id);

		if (!started.ok) return failureMessage(started.failure);

		onstarted();

		return null;
	}
</script>

<div class="flex flex-col gap-6">
	<section class="flex flex-col gap-3">
		<div class="flex flex-col gap-1">
			<Heading>What this import made</Heading>
			<SupportingText>
				Every record below was created by this run and is held against it, which is what makes
				taking the run back possible at all.
			</SupportingText>
		</div>

		{#if report.created.length === 0}
			<SupportingText>Nothing was created.</SupportingText>
		{:else}
			<ul class="flex flex-wrap gap-x-4 gap-y-1 rounded-md border border-line-subtle bg-paper-0 p-3">
				{#each [...madeByResource] as [resource, made] (resource)}
					<li class="text-sm text-ink-900">
						<Metadata format="number">{resourceLabel(resource)}</Metadata>
						{made.toLocaleString("en-GB")}
					</li>
				{/each}
			</ul>

			{#if run.status === "reverted" || run.status === "reverting"}
				<SupportingText>
					{counted(takenBack, "record has been removed", "records have been removed")}.
					{#if kept > 0}
						{counted(kept, "was kept", "were kept")} because somebody has touched
						{kept === 1 ? "it" : "them"} since the import.
					{/if}
					{#if stillHere > 0}
						{counted(stillHere, "is still here", "are still here")}.
					{/if}
				</SupportingText>
			{/if}

			{#if report.nextCreatedCursor}
				<SupportingText size="caption">
					This page shows the most recent {report.created.length}. The rest are still recorded
					against the run.
				</SupportingText>
			{/if}
		{/if}
	</section>

	<section class="flex flex-col gap-3">
		<div class="flex flex-col gap-1">
			<Heading>Line by line</Heading>
			<SupportingText>
				What the run did with each record it handled, including what it could not carry across.
			</SupportingText>
		</div>

		{#if report.lines.length === 0}
			<SupportingText>Nothing recorded yet.</SupportingText>
		{:else}
			<Table.Root layout="records">
				<Table.Header>
					<Table.Row>
						<Table.Head scope="col">Phase</Table.Head>
						<Table.Head scope="col">What</Table.Head>
						<Table.Head scope="col">Subject</Table.Head>
						<Table.Head scope="col">Outcome</Table.Head>
						<Table.Head scope="col">Why</Table.Head>
						<Table.Head scope="col">When</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each report.lines as line (line.id)}
						<Table.Row>
							<Table.Cell field="Phase" class="text-muted-foreground">{phaseLabel(line.phase)}</Table.Cell>
							<Table.Cell field="What" class="text-muted-foreground">{resourceLabel(line.resource)}</Table.Cell>
							<Table.Cell field="Subject" class="text-ink-900">
								{line.subject ?? line.externalId ?? "—"}
							</Table.Cell>
							<Table.Cell field="Outcome" class="text-muted-foreground">{outcomeLabel(line.outcome)}</Table.Cell>
							<Table.Cell field="Why" class="text-muted-foreground">
								{Object.values(line.detail ?? {}).join(" · ") || "—"}
							</Table.Cell>
							<Table.Cell field="When" class="text-muted-foreground">
								{onDateAndTime(line.recordedAt, timezone)}
							</Table.Cell>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>

			{#if report.nextLineCursor}
				<SupportingText size="caption">
					More lines were recorded than are shown here.
				</SupportingText>
			{/if}
		{/if}
	</section>

	{#if revertible(run.status)}
		<SectionPanel tone="danger">
			<div class="flex flex-col gap-1">
				<Heading>Take this import back</Heading>
				<SupportingText>
					This removes what the import created, in the reverse of the order it created it. Anything
					a person has commented on, edited or moved since is kept and listed rather than removed.
					Nothing that was here before the import is touched. It cannot be undone: importing again
					means reading the source again.
				</SupportingText>
			</div>

			<div>
				<Button variant="secondary" size="sm" onclick={() => (confirming = true)}>
					Take this import back
				</Button>
			</div>
		</SectionPanel>

		<ConfirmDialog
			bind:open={confirming}
			title="Take this import back?"
			description="This removes the {counted(stillHere, 'record', 'records')} listed here and everything else the import created, apart from anything a person has touched since. It cannot be undone."
			action="Take it back"
			onconfirm={takeBack}
		/>
	{/if}
</div>
