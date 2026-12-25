<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Check from "@lucide/svelte/icons/check";
	import ExternalLink from "@lucide/svelte/icons/external-link";
	import X from "@lucide/svelte/icons/x";
	import { Button } from "#lib/components/ui/button/index.js";
	import EvidenceForm from "#lib/issues/evidence-form.svelte";
	import type { EvidenceInput } from "#lib/issues/evidence-schema.js";
	import {
		evidenceLabels,
		provenLine,
		type CriteriaPanel,
		type CriterionEvidence,
		type EvidenceRefusal,
	} from "#lib/issues/criteria.js";

	let {
		panel,
		canEdit = false,
		when,
		onfile,
		onforget,
	}: {
		panel: CriteriaPanel;
		canEdit?: boolean;
		when: (instant: string) => string;
		onfile: (criterionId: string, input: EvidenceInput) => Promise<EvidenceRefusal | null>;
		onforget: (evidence: CriterionEvidence) => void;
	} = $props();

	let filing = $state("");

	const criteria = $derived(panel.kind === "ready" ? panel.criteria : []);
	const counted = $derived(provenLine(criteria));
</script>

{#if panel.kind !== "empty"}
	<section class="flex flex-col gap-1.5">
		<div class="flex items-center gap-2.5">
			<Heading size="caption" class="min-w-0 flex-1">Acceptance criteria</Heading>
			{#if counted}
				<Metadata size="micro" format="number">{counted}</Metadata>
			{/if}
		</div>

		{#if panel.kind === "unavailable"}
			<LoadFailure resource="the acceptance criteria" retry />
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
												aria-label="Take back {evidence.label}"
												onclick={() => onforget(evidence)}
											>
												<X aria-hidden="true" />
											</Button>
										{/if}
									</li>
								{/each}
							</ul>
						{/if}

						{#if canEdit && filing === criterion.id}
							<EvidenceForm
								onfile={(input) => onfile(criterion.id, input)}
								onclose={() => (filing = "")}
							/>
						{:else if canEdit}
							<div>
								<Button
									variant="ghost"
									size="sm"
									onclick={() => (filing = criterion.id)}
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
