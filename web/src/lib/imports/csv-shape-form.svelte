<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { defaults, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { csvShapeSchema, type CsvShapeInput } from "./import-schema";
	import StepFailure from "./step-failure.svelte";
	import { configure, stage } from "./steps";
	import {
		csvColumnTargetLabel,
		csvColumnTargets,
		csvDelimiters,
		csvSettings,
		confidenceNote,
		type ImportCatalogue,
		type ImportFailure,
		type ImportRun,
	} from "./imports";

	let {
		workspaceId,
		run,
		catalogue,
		rereading = false,
		onsaved,
		failure,
		onstarted,
	}: {
		workspaceId: string;
		run: ImportRun;
		catalogue: ImportCatalogue;
		rereading?: boolean;
		onsaved: () => Promise<void>;
		failure?: ImportFailure;
		onstarted: () => void;
	} = $props();

	let own = $state.raw<ImportFailure | null>(null);

	const formId = "import-shape-form";
	const defaultTeamKey = "CSV";
	const defaultTeamName = "Imported";

	let intent = $state<"reread" | "stage">("stage");

	const held = $derived(csvSettings(run));

	const form = superForm(defaults(zod4(csvShapeSchema)), {
		id: formId,
		SPA: true,
		validators: zod4Client(csvShapeSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: entered }) => {
			if (!entered.valid) return;

			own = null;

			const saved = await configure(workspaceId, run.id, {
				settings: {
					objectKey: held.objectKey,
					fileName: held.fileName,
					delimiter: entered.data.delimiter,
					header: entered.data.header,
					teamKey: entered.data.teamKey,
					teamName: entered.data.teamName,
					columns: entered.data.columns,
				},
				unknownReferences: run.unknownReferences,
			});

			if (!saved.ok) {
				own = saved.failure;

				return;
			}

			if (intent === "reread") {
				await onsaved();

				return;
			}

			const started = await stage(workspaceId, run.id);

			if (started.ok) onstarted();
			else own = started.failure;
		},
	});
	const { form: formData, enhance, submitting } = form;

	const busy = $derived($submitting || rereading);
	const read = $derived.by(() => {
		const decided = new Map(held.columns.map((column) => [column.index, column.target]));

		return JSON.stringify({
			delimiter: held.delimiter,
			header: held.header,
			teamKey: held.teamKey || defaultTeamKey,
			teamName: held.teamName || defaultTeamName,
			columns: catalogue.columns.map((column) => ({
				index: column.index,
				target: decided.get(column.index) ?? column.proposed ?? "ignore",
			})),
		} satisfies CsvShapeInput);
	});

	$effect(() => {
		const shape: CsvShapeInput = JSON.parse(read);

		formData.set(shape, { taint: false });
	});

	function retarget(index: number, target: string) {
		formData.update((entered) => ({
			...entered,
			columns: entered.columns.map((column) =>
				column.index === index ? { ...column, target } : column
			),
		}));
	}

	function targetAt(index: number): string {
		return $formData.columns.find((column) => column.index === index)?.target ?? "ignore";
	}

	function submitAs(next: "reread" | "stage") {
		intent = next;
	}

	const delimiter = $derived(
		csvDelimiters.find((option) => option.value === $formData.delimiter) ?? csvDelimiters[0]
	);
	const importable = $derived(
		$formData.columns.some((column) => column.target === "title") ||
			catalogue.columns.length === 0
	);
</script>

<form method="POST" id={formId} use:enhance class="flex flex-col gap-5">
	<div class="flex flex-col gap-1">
		<Heading>What the columns hold</Heading>
		<SupportingText>
			Norn read the head of the file and proposed a meaning for each column. Correct anything it
			got wrong. A column left as not imported is read and thrown away.
		</SupportingText>
	</div>

	{#if catalogue.notes.length > 0}
		<ul class="flex flex-col gap-1.5 rounded-md border border-line-subtle bg-paper-0 p-3">
			{#each catalogue.notes as note, index (index)}
				<li class="text-sm leading-normal text-muted-foreground text-pretty">{note}</li>
			{/each}
		</ul>
	{/if}

	<Form.Field {form} name="delimiter">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>What separates the columns</Form.Label>
				<Select.Root
					type="single"
					value={$formData.delimiter}
					disabled={busy}
					onValueChange={(value) => ($formData.delimiter = value)}
				>
					<Select.Trigger {...props}>{delimiter.label}</Select.Trigger>
					<Select.Content>
						{#each csvDelimiters as option (option.label)}
							<Select.Item value={option.value} label={option.label}>{option.label}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			{/snippet}
		</Form.Control>
		<Form.Description>
			Change this and re-read the file: with the wrong separator every row arrives as one column.
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Field {form} name="header">
		<Form.Control>
			{#snippet children({ props })}
				<div class="flex items-start gap-2">
					<Checkbox
						{...props}
						disabled={busy}
						checked={$formData.header}
						onCheckedChange={(checked) => ($formData.header = checked === true)}
					/>
					<Form.Label>The first row names the columns</Form.Label>
				</div>
			{/snippet}
		</Form.Control>
		<Form.Description>
			Leave this off and the first row is imported as an issue like any other, and the columns are
			chosen by position instead.
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Fieldset {form} name="columns">
		<Form.Legend>Columns</Form.Legend>
		<div class="flex flex-col gap-2">
			{#each catalogue.columns as column (column.index)}
				{@const note = confidenceNote(column.confidence)}
				<div
					class="flex flex-wrap items-center gap-2 rounded-md border border-line-subtle px-3 py-2"
				>
					<div class="flex min-w-40 flex-1 flex-col gap-0.5">
						<span class="text-sm text-ink-900">
							{column.header || `Column ${column.index + 1}`}
						</span>
						{#if note}
							<Metadata>{note}</Metadata>
						{/if}
					</div>
					<Select.Root
						type="single"
						value={targetAt(column.index)}
						disabled={busy}
						onValueChange={(value) => retarget(column.index, value)}
					>
						<Select.Trigger class="w-56" aria-label="What column {column.index + 1} holds">
							{csvColumnTargetLabel(targetAt(column.index))}
						</Select.Trigger>
						<Select.Content>
							{#each csvColumnTargets as target (target.value)}
								<Select.Item value={target.value} label={target.label}>
									{target.label}
								</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
			{:else}
				<SupportingText>
					Nothing readable came back from the head of this file. Check the separator above and
					re-read it.
				</SupportingText>
			{/each}
		</div>
		{#if !importable}
			<Form.Description>
				Nothing is set to be the title yet. An issue with no title is an issue that is skipped.
			</Form.Description>
		{/if}
		<Form.FieldErrors />
	</Form.Fieldset>

	<div class="flex flex-col gap-4 rounded-md border border-line-subtle p-3">
		<div class="flex flex-col gap-1">
			<Heading as="h3" size="small">The team these rows stand for</Heading>
			<SupportingText>
				A file of rows names no team of its own. One team stands in for the whole file, and you map
				it onto a real team in the next step.
			</SupportingText>
		</div>

		<Form.Field {form} name="teamKey">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>Key</Form.Label>
					<Input
						{...props}
						bind:value={$formData.teamKey}
						disabled={busy}
						autocapitalize="characters"
						autocomplete="off"
						spellcheck="false"
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>

		<Form.Field {form} name="teamName">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>Name</Form.Label>
					<Input
						{...props}
						bind:value={$formData.teamName}
						disabled={busy}
						autocomplete="off"
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</div>

	<StepFailure failure={own ?? failure} />

	<div class="flex flex-wrap gap-2">
		<Form.Button loading={$submitting && intent === "stage"} disabled={busy} onclick={() => submitAs("stage")}>
			{$submitting && intent === "stage" ? "Starting the read…" : "Read this file into Norn"}
		</Form.Button>
		<Button
			type="submit"
			form={formId}
			variant="secondary"
			loading={rereading || ($submitting && intent === "reread")}
			disabled={busy}
			onclick={() => submitAs("reread")}
		>
			{rereading || ($submitting && intent === "reread") ? "Re-reading…" : "Re-read the columns"}
		</Button>
	</div>
</form>
