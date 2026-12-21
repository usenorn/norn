<script lang="ts">
	import { invalidate } from "$app/navigation";
	import { keys } from "#lib/api/keys.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Check from "@lucide/svelte/icons/check";
	import ExternalLink from "@lucide/svelte/icons/external-link";
	import X from "@lucide/svelte/icons/x";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import PropertyPicker, { type PickerOption } from "#lib/issues/property-picker.svelte";
	import {
		dropEvidence,
		evidenceKinds,
		evidenceLabels,
		fileEvidence,
		needsAddress,
		provenLine,
		type AcceptanceCriterion,
		type CriteriaPanel,
		type CriterionEvidence,
		type EvidenceKind,
	} from "#lib/issues/criteria.js";

	let {
		workspaceId,
		issueId,
		panel,
		canEdit = false,
		when,
	}: {
		workspaceId: string;
		issueId: string;
		panel: CriteriaPanel;
		canEdit?: boolean;
		when: (instant: string) => string;
	} = $props();

	const id = $props.id();

	let failure = $state("");
	let working = $state(false);
	let filing = $state("");
	let kind = $state<EvidenceKind>("test");
	let label = $state("");
	let address = $state("");

	const criteria = $derived(panel.kind === "ready" ? panel.criteria : []);
	const counted = $derived(provenLine(criteria));

	const kindOptions = $derived<PickerOption[]>(
		evidenceKinds.map((choice) => ({
			value: choice.kind,
			label: choice.label,
			checked: choice.kind === kind,
		}))
	);

	const chosenKind = $derived(evidenceKinds.find((choice) => choice.kind === kind));

	function start(criterion: AcceptanceCriterion) {
		filing = criterion.id;
		kind = "test";
		label = "";
		address = "";
		failure = "";
	}

	async function file(criterion: AcceptanceCriterion) {
		if (label.trim() === "") return;

		if (needsAddress(kind) && address.trim() === "") {
			failure = "Enter a link to the evidence.";

			return;
		}

		working = true;
		failure = "";

		try {
			const filed = await fileEvidence(workspaceId, issueId, {
				criterionId: criterion.id,
				kind,
				label: label.trim(),
				url: address.trim() || undefined,
			});

			if (!filed) {
				failure = "Couldn’t save the evidence. Try again.";

				return;
			}

			filing = "";
			await invalidate(keys.issue(issueId));
		} finally {
			working = false;
		}
	}

	async function forget(evidence: CriterionEvidence) {
		working = true;
		failure = "";

		try {
			if (!(await dropEvidence(workspaceId, issueId, evidence.id))) {
				failure = "Couldn’t remove the evidence. Try again.";
			}

			await invalidate(keys.issue(issueId));
		} finally {
			working = false;
		}
	}
</script>

{#if panel.kind !== "empty"}
	<section class="flex flex-col gap-1.5">
		<div class="flex items-center gap-2.5">
			<Heading size="caption" class="min-w-0 flex-1">Acceptance criteria</Heading>
			{#if counted}
				<Metadata size="micro" format="number">{counted}</Metadata>
			{/if}
		</div>

		{#if failure}
			<Notice variant="destructive" title="Couldn’t update the criteria">
				{failure}
			</Notice>
		{/if}

		{#if panel.kind === "unavailable"}
			<SupportingText size="body">
				Couldn’t load the acceptance criteria.
			</SupportingText>
		{:else}
			<ul class="flex flex-col gap-1.5">
				{#each criteria as criterion (criterion.id)}
					<li class="flex flex-col gap-1.5 rounded-md border border-line-subtle p-2.5">
						<div class="flex items-start gap-2">
							<span class="min-w-0 flex-1 text-md text-ink-900">{criterion.text}</span>
							{#if criterion.proven}
								<span
									class="inline-flex shrink-0 items-center gap-1 tabular-nums text-2xs text-muted-foreground"
								>
									<Check class="size-3" aria-hidden="true" />
									Proven
								</span>
							{/if}
						</div>

						{#if criterion.evidence.length > 0}
							<ul class="flex flex-col gap-1">
								{#each criterion.evidence as evidence (evidence.id)}
									<li class="flex items-center gap-2">
										<Metadata size="micro" format="number">
											{evidenceLabels[evidence.kind]}
										</Metadata>
										{#if evidence.url}
											<Button
												href={evidence.url}
												target="_blank"
												rel="noreferrer"
												variant="link"
												size="inline"
												class="inline-flex min-w-0 items-center gap-1 truncate whitespace-nowrap"
											>
												{evidence.label}
												<ExternalLink class="size-3 shrink-0" aria-hidden="true" />
											</Button>
										{:else}
											<span class="min-w-0 truncate text-sm text-ink-900">{evidence.label}</span>
										{/if}
										<Metadata size="micro">
											{evidence.recordedByName ?? "Somebody"} ·
											<time datetime={evidence.recordedAt}>{when(evidence.recordedAt)}</time>
										</Metadata>
										{#if evidence.stale}
											<span
												class="shrink-0 rounded-sm border border-warning/40 px-1 py-0.5 tabular-nums text-2xs text-warning"
												title="This was filed against “{evidence.criterionText}”"
											>
												Answers older wording
											</span>
										{/if}
										<span class="flex-1"></span>
										{#if canEdit}
											<Button
												variant="ghost"
												size="icon-xs"
												disabled={working}
												aria-label="Take back {evidence.label}"
												onclick={() => forget(evidence)}
											>
												<X aria-hidden="true" />
											</Button>
										{/if}
									</li>
								{/each}
							</ul>
						{/if}

						{#if canEdit && filing === criterion.id}
							<div class="flex flex-col gap-2 rounded-md bg-paper-2 p-2">
								<PropertyPicker
									options={kindOptions}
									placeholder="What kind of proof…"
									onpick={(chosen) => (kind = chosen as EvidenceKind)}
									class="w-51.5"
								>
									{#snippet trigger(props)}
										<Button {...props} variant="secondary" size="sm" disabled={working}>
											{chosenKind?.label ?? "A test"}
										</Button>
									{/snippet}
								</PropertyPicker>

								<div class="flex flex-col gap-1">
									<Label for="{id}-label">What it is</Label>
									<Input
										id="{id}-label"
										bind:value={label}
										placeholder={chosenKind?.kind === "person"
											? "Rae opened the export and the file was valid"
											: "TestExportWritesAFile"}
										disabled={working}
									/>
								</div>

								{#if needsAddress(kind)}
									<div class="flex flex-col gap-1">
										<Label for="{id}-url">{chosenKind?.hint}</Label>
										<Input
											id="{id}-url"
											bind:value={address}
											placeholder="https://"
											disabled={working}
										/>
									</div>
								{/if}

								<ActionGroup>
									<Button
										size="sm"
										disabled={working || label.trim() === ""}
										onclick={() => file(criterion)}
									>
										{working ? "Filing" : "File it"}
									</Button>
									<Button
										variant="ghost"
										size="sm"
										disabled={working}
										onclick={() => (filing = "")}
									>
										Cancel
									</Button>
								</ActionGroup>
							</div>
						{:else if canEdit}
							<div>
								<Button
									variant="ghost"
									size="sm"
									disabled={working}
									onclick={() => start(criterion)}
								>
									<Chisel name="add" />
									Add evidence
								</Button>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}
