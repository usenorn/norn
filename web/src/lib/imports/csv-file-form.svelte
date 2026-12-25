<script lang="ts">
	import { defaults, fileProxy, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Progress } from "#lib/components/ui/progress/index.js";
	import { csvFileSchema } from "./import-schema";
	import StepFailure from "./step-failure.svelte";
	import { configure, uploadFile } from "./steps";
	import {
		tooLargeLine,
		unknownPolicies,
		type ImportFailure,
		type ImportRun,
	} from "./imports";

	let {
		workspaceId,
		run,
		maxFileBytes,
		failure,
		onsaved,
	}: {
		workspaceId: string;
		run: ImportRun;
		maxFileBytes?: number;
		failure?: ImportFailure;
		onsaved: () => Promise<void>;
	} = $props();

	let own = $state.raw<ImportFailure | null>(null);
	let sending = $state.raw<{ asked: AbortController; share: number } | null>(null);

	$effect(() => () => sending?.asked.abort());

	const formId = "import-file-form";

	const form = superForm(defaults(zod4(csvFileSchema)), {
		id: formId,
		SPA: true,
		validators: zod4Client(csvFileSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: entered }) => {
			const file = entered.data.file;

			if (!entered.valid || !file) return;

			own = null;

			if (maxFileBytes !== undefined && file.size > maxFileBytes) {
				setError(entered, "file", tooLargeLine(file.size, maxFileBytes));

				return;
			}

			const asked = new AbortController();

			sending = { asked, share: 0 };

			const sent = await uploadFile(workspaceId, run.id, file, asked.signal, (share) => {
				sending = { asked, share };
			});

			sending = null;

			if (asked.signal.aborted) return;

			const saved = sent.ok
				? await configure(workspaceId, run.id, {
						settings: { objectKey: sent.value.objectKey, fileName: sent.value.fileName },
						unknownReferences: entered.data.unknownReferences,
					})
				: sent;

			if (saved.ok) await onsaved();
			else own = saved.failure;
		},
	});
	const { form: formData, enhance, submitting } = form;
	const chosenFile = fileProxy(form, "file");

	$effect(() => {
		const policy = run.unknownReferences;

		formData.update((entered) => ({ ...entered, unknownReferences: policy }), { taint: false });
	});

	const chosen = $derived(
		unknownPolicies.find((policy) => policy.value === $formData.unknownReferences)
	);
</script>

<form
	method="POST"
	id={formId}
	enctype="multipart/form-data"
	use:enhance
	class="flex flex-col gap-5"
>
	<Form.Field {form} name="file">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>The file to read</Form.Label>
				<Input
					{...props}
					type="file"
					accept=".csv,.tsv,text/csv,text/tab-separated-values,text/plain"
					disabled={$submitting}
					bind:files={$chosenFile}
				/>
			{/snippet}
		</Form.Control>
		<Form.Description>
			One row per issue, with the columns named on the first line if the file has them. The file is
			held only for this run and is read as the rows are staged.
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Field {form} name="unknownReferences">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>When a row names something that never arrived</Form.Label>
				<Select.Root
					type="single"
					value={$formData.unknownReferences}
					disabled={$submitting}
					onValueChange={(value) =>
						($formData.unknownReferences = value as typeof $formData.unknownReferences)}
				>
					<Select.Trigger {...props}>{chosen?.label ?? "Choose what happens"}</Select.Trigger>
					<Select.Content>
						{#each unknownPolicies as policy (policy.value)}
							<Select.Item value={policy.value} label={policy.label}>{policy.label}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			{/snippet}
		</Form.Control>
		{#if chosen}
			<Form.Description>{chosen.note}</Form.Description>
		{/if}
		<Form.FieldErrors />
	</Form.Field>

	<StepFailure failure={own ?? failure} />

	{#if sending}
		<Progress value={Math.round(sending.share * 100)} aria-label="Uploading the file" />
	{/if}

	<div class="flex flex-wrap gap-2">
		<Form.Button loading={$submitting}>
			{#if sending}
				Uploading… {Math.round(sending.share * 100)}%
			{:else if $submitting}
				Reading the columns…
			{:else}
				Upload and read the columns
			{/if}
		</Form.Button>
		{#if sending}
			<Button type="button" variant="ghost" onclick={() => sending?.asked.abort()}>Stop</Button>
		{/if}
	</div>
</form>
