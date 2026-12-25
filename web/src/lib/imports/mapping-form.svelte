<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { defaults, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { api } from "#lib/api/index.js";
	import LeaveGuard from "#lib/components/norn/leave-guard.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import MappingRow from "./mapping-row.svelte";
	import StepFailure from "./step-failure.svelte";
	import { step } from "./steps";
	import { mappingSchema, type MappingInput } from "./import-schema";
	import {
		counted,
		decisionsFor,
		grouped,
		mappingKindHeading,
		mappingKindNote,
		targetsFor,
		undecided,
		type ImportDecision,
		type ImportFailure,
		type ImportMappingKind,
		type ImportMappingPlan,
		type ImportRun,
		type ImportTargets,
	} from "./imports";

	type Row = MappingInput["decisions"][number];

	let {
		workspaceId,
		run,
		plan,
		targets,
		failure,
		onplan,
		onsaved,
	}: {
		workspaceId: string;
		run: ImportRun;
		plan: ImportMappingPlan;
		targets: ImportTargets;
		failure?: ImportFailure;
		onplan: (plan: ImportMappingPlan) => void;
		onsaved: () => Promise<void>;
	} = $props();

	const shownAtOnce = 50;

	let own = $state.raw<ImportFailure | null>(null);
	let savedWith = $state<number | null>(null);
	let opened = $state<Partial<Record<ImportMappingKind, number>>>({});

	const formId = "import-mapping-form";

	const form = superForm(defaults(zod4(mappingSchema)), {
		id: formId,
		SPA: true,
		validators: zod4Client(mappingSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: entered }) => {
			if (!entered.valid) return;

			own = null;
			savedWith = null;

			const decisions = entered.data.decisions.flatMap((row) =>
				row.decision === ""
					? []
					: [
							{
								kind: row.kind,
								sourceKey: row.sourceKey,
								decision: row.decision as ImportDecision,
								targetId: row.targetId || undefined,
								targetValue: row.targetValue || undefined,
							},
						]
			);
			const decided = await step(() =>
				api.PUT("/workspaces/{workspaceId}/imports/{importRunId}/mappings", {
					params: { path: { workspaceId, importRunId: run.id } },
					body: { decisions },
				})
			);

			if (!decided.ok) {
				own = decided.failure;
			} else if (decided.value.complete) {
				await onsaved();
			} else {
				savedWith = undecided(decided.value).length;
				onplan(decided.value);
			}
		},
	});
	const { form: formData, enhance, submitting } = form;

	const planned = $derived(
		plan.mappings.map(
			(mapping): Row => ({
				kind: mapping.kind,
				sourceKey: mapping.sourceKey,
				decision: mapping.decision ?? "",
				targetId: mapping.targetId ?? "",
				targetValue: mapping.targetValue ?? "",
			})
		)
	);
	const answered = $derived(JSON.stringify(planned));
	const unsaved = $derived(
		$formData.decisions.some((row, index) => {
			const held = planned[index];

			return (
				row.decision !== held?.decision ||
				row.targetId !== held.targetId ||
				row.targetValue !== held.targetValue
			);
		})
	);

	$effect(() => {
		const rows: Row[] = JSON.parse(answered);

		formData.update((entered) => ({ ...entered, decisions: rows }), { taint: false });
	});

	const groups = $derived(grouped(plan));
	const rowsByKey = $derived(
		new Map($formData.decisions.map((row) => [`${row.kind}:${row.sourceKey}`, row]))
	);
	const suggestedKeys = $derived(
		new Set(
			plan.mappings
				.filter((mapping) => mapping.suggestedTargetId)
				.map((mapping) => `${mapping.kind}:${mapping.sourceKey}`)
		)
	);
	const tallies = $derived.by(() => {
		const counts = new Map<ImportMappingKind, { left: number; suggested: number }>();

		for (const row of $formData.decisions) {
			if (row.decision !== "") continue;

			const count = counts.get(row.kind) ?? { left: 0, suggested: 0 };

			count.left += 1;
			if (suggestedKeys.has(`${row.kind}:${row.sourceKey}`)) count.suggested += 1;
			counts.set(row.kind, count);
		}

		return counts;
	});
	const outstanding = $derived([...tallies.values()].reduce((sum, { left }) => sum + left, 0));

	function rowAt(kind: ImportMappingKind, sourceKey: string): Row | undefined {
		return rowsByKey.get(`${kind}:${sourceKey}`);
	}

	function change(kind: ImportMappingKind, sourceKey: string, patch: Partial<Row>) {
		savedWith = null;
		formData.update((entered) => ({
			...entered,
			decisions: entered.decisions.map((row) =>
				row.kind === kind && row.sourceKey === sourceKey ? { ...row, ...patch } : row
			),
		}));
	}

	function fillRemaining(kind: ImportMappingKind, decision: Row["decision"]) {
		formData.update((entered) => ({
			...entered,
			decisions: entered.decisions.map((row) =>
				row.kind === kind && row.decision === ""
					? { ...row, decision, targetId: "", targetValue: "" }
					: row
			),
		}));
	}

	function acceptSuggestions(kind: ImportMappingKind) {
		const suggested = new Map(
			plan.mappings
				.filter((mapping) => mapping.kind === kind && mapping.suggestedTargetId)
				.map((mapping) => [mapping.sourceKey, mapping.suggestedTargetId as string])
		);

		formData.update((entered) => ({
			...entered,
			decisions: entered.decisions.map((row) =>
				row.kind === kind && row.decision === "" && suggested.has(row.sourceKey)
					? { ...row, decision: "map" as const, targetId: suggested.get(row.sourceKey) ?? "" }
					: row
			),
		}));
	}

</script>

<LeaveGuard
	unsaved={unsaved}
	description="The decisions you made here are not saved. Leaving now throws them away."
/>

<form method="POST" id={formId} use:enhance class="flex flex-col gap-6">
	<div class="flex flex-col gap-1">
		<Heading>What becomes what</Heading>
		<SupportingText>
			Everything the source named is listed here. Nothing is imported until each one has an answer,
			and a decision applies to every issue that names it. Where Norn found something already
			carrying the same name or address it says so, but it never chooses for you.
		</SupportingText>
	</div>

	<Form.Fieldset {form} name="decisions">
		<Form.Legend>Import mapping</Form.Legend>
		<div class="flex flex-col gap-6">
			{#each groups as group (group.kind)}
				{@const left = tallies.get(group.kind)?.left ?? 0}
				{@const suggestions = tallies.get(group.kind)?.suggested ?? 0}
				{@const shown = opened[group.kind] ?? shownAtOnce}
				{@const hidden = group.mappings.length - shown}
				<section class="flex flex-col gap-3">
					<div class="flex flex-col gap-1">
						<div class="flex flex-wrap items-baseline gap-2">
							<Heading as="h3" size="small">
								{mappingKindHeading(group.kind)}
							</Heading>
							<Metadata>
								{left === 0 ? "all decided" : `${left} still to decide`}
							</Metadata>
						</div>
						<SupportingText>
							{mappingKindNote(group.kind)}
						</SupportingText>
					</div>

					{#if targetsFor(group.kind, targets) === null}
						<LoadFailure resource="what these could become" retry />
					{/if}

					{#if left > 0}
						<div class="flex flex-wrap gap-2">
							{#if suggestions > 0}
								<Button
									type="button"
									variant="secondary"
									size="sm"
									disabled={$submitting}
									onclick={() => acceptSuggestions(group.kind)}
								>
									Use the {suggestions} suggestion{suggestions === 1 ? "" : "s"}
								</Button>
							{/if}
							{#if decisionsFor(group.kind).includes("create")}
								<Button
									type="button"
									variant="secondary"
									size="sm"
									disabled={$submitting}
									onclick={() => fillRemaining(group.kind, "create")}
								>
									Create all remaining
								</Button>
							{/if}
							{#if decisionsFor(group.kind).includes("unattributed")}
								<Button
									type="button"
									variant="secondary"
									size="sm"
									disabled={$submitting}
									onclick={() => fillRemaining(group.kind, "unattributed")}
								>
									Leave all remaining unattributed
								</Button>
							{/if}
							<Button
								type="button"
								variant="ghost"
								size="sm"
								disabled={$submitting}
								onclick={() => fillRemaining(group.kind, "skip")}
							>
								Skip all remaining
							</Button>
						</div>
					{/if}

					<ul class="flex flex-col gap-2">
						{#each group.mappings.slice(0, shown) as mapping (mapping.sourceKey)}
							{@const row = rowAt(group.kind, mapping.sourceKey)}
							{#if row}
								<MappingRow
									{workspaceId}
									{mapping}
									{row}
									{targets}
									disabled={$submitting}
									onchange={(patch) => change(group.kind, mapping.sourceKey, patch)}
								/>
							{/if}
						{/each}
					</ul>

					{#if hidden > 0}
						<div>
							<Button
								type="button"
								variant="link"
								size="inline"
								onclick={() => (opened[group.kind] = shown + shownAtOnce)}
							>
								Show {Math.min(hidden, shownAtOnce)} more of {hidden}
							</Button>
						</div>
					{/if}
				</section>
			{:else}
				<SupportingText>
					No mapping changes are needed. Save to continue.
				</SupportingText>
			{/each}
		</div>
		<Form.FieldErrors />
	</Form.Fieldset>

	<StepFailure failure={own ?? failure} />

	<div class="flex flex-wrap items-center gap-3">
		<Form.Button loading={$submitting}>
			{#if $submitting}
				Saving…
			{:else if outstanding === 0}
				Save and see what this would do
			{:else}
				Save what is decided
			{/if}
		</Form.Button>
		<Metadata size="label" role="status">
			{#if savedWith !== null}
				Saved. {counted(savedWith, "concept still has no answer", "concepts still have no answer")}
			{:else if outstanding > 0}
				{counted(outstanding, "concept has no answer yet", "concepts have no answer yet")}
			{/if}
		</Metadata>
	</div>
</form>
