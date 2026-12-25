<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { evidenceKinds, needsAddress, type EvidenceKind, type EvidenceRefusal } from "./criteria";
	import { evidenceSchema, type EvidenceInput } from "./evidence-schema";
	import PropertyPicker, { type PickerOption } from "./property-picker.svelte";

	let {
		onfile,
		onclose,
	}: {
		onfile: (input: EvidenceInput) => Promise<EvidenceRefusal | null>;
		onclose: () => void;
	} = $props();

	const form = superForm(defaults(zod4(evidenceSchema)), {
		id: "evidence-form",
		SPA: true,
		validators: zod4Client(evidenceSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid) return;

			const refusal = await onfile({
				...pending.data,
				url: needsAddress(pending.data.kind) ? pending.data.url : "",
			});

			if (!refusal) onclose();
			else if (refusal.field) setError(pending, refusal.field, refusal.line);
			else setError(pending, "", refusal.line);
		},
	});

	const { form: formData, enhance, errors, submitting } = form;

	const chosen = $derived(evidenceKinds.find((choice) => choice.kind === $formData.kind));
	const options = $derived<PickerOption[]>(
		evidenceKinds.map((choice) => ({
			value: choice.kind,
			label: choice.label,
			checked: choice.kind === $formData.kind,
		}))
	);
</script>

<form method="POST" use:enhance class="flex flex-col gap-2 rounded-md bg-paper-2 p-2">
	<Form.Field {form} name="kind">
		<Form.Control>
			{#snippet children({ props: control })}
				<PropertyPicker
					{options}
					placeholder="What kind of proof…"
					onpick={(kind) => ($formData.kind = kind as EvidenceKind)}
					class="w-51.5"
				>
					{#snippet trigger(props)}
						<Button
							{...props}
							id={control.id}
							type="button"
							variant="secondary"
							size="sm"
							aria-label="Kind of evidence: {chosen?.label}"
							disabled={$submitting}
						>
							{chosen?.label}
						</Button>
					{/snippet}
				</PropertyPicker>
			{/snippet}
		</Form.Control>
	</Form.Field>

	<Form.Field {form} name="label">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>What it is</Form.Label>
				<Input
					{...props}
					bind:value={$formData.label}
					placeholder={chosen?.kind === "person"
						? "Rae opened the export and the file was valid"
						: "TestExportWritesAFile"}
					disabled={$submitting}
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>

	{#if needsAddress($formData.kind)}
		<Form.Field {form} name="url">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{chosen?.hint}</Form.Label>
					<Input
						{...props}
						bind:value={$formData.url}
						type="url"
						placeholder="https://"
						disabled={$submitting}
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	{/if}

	{#if $errors._errors}
		<ControlFailure line={$errors._errors.join(" ")} />
	{/if}

	<ActionGroup>
		<Form.Button size="sm" loading={$submitting}>File it</Form.Button>
		<Button type="button" variant="ghost" size="sm" disabled={$submitting} onclick={onclose}>
			Cancel
		</Button>
	</ActionGroup>
</form>
