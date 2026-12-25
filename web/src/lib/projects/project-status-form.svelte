<script lang="ts">
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import { projectStatusSchema, type ProjectStatusInput } from "./project-status-schema";
	import { healthLabel, healths, type ProjectHealth, type ProjectRefusal } from "./projects";

	let {
		onpost,
		oncancel,
		ondirty,
	}: {
		onpost: (input: ProjectStatusInput) => Promise<ProjectRefusal | null>;
		oncancel: () => void;
		ondirty: (dirty: boolean) => void;
	} = $props();

	const blank = defaults(zod4(projectStatusSchema));
	const { health: startingHealth } = blank.data;

	const form = superForm(blank, {
		id: "project-status-form",
		SPA: true,
		validators: zod4Client(projectStatusSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid) return;

			const refusal = await onpost(pending.data);

			if (refusal) setError(pending, "", refusal.line);
		},
	});

	const { form: formData, enhance, errors, submitting } = form;

	$effect(() => {
		ondirty($formData.body.trim() !== "" || $formData.health !== startingHealth);
	});
</script>

<form
	method="POST"
	use:enhance
	class="flex flex-col gap-3 rounded-lg border border-line-strong bg-paper-1 p-3"
>
	<Form.Field {form} name="health">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>How is it going</Form.Label>
				<Select.Root
					type="single"
					name={props.name}
					value={$formData.health}
					onValueChange={(value) => ($formData.health = value as ProjectHealth)}
					disabled={$submitting}
				>
					<Select.Trigger {...props}>{healthLabel($formData.health)}</Select.Trigger>
					<Select.Content>
						{#each healths as option (option)}
							<Select.Item value={option}>{healthLabel(option)}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Field {form} name="body">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>What changed</Form.Label>
				<Textarea
					{...props}
					rows={4}
					disabled={$submitting}
					placeholder="Auth migration slipped a week; the rest is on track."
					bind:value={$formData.body}
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>

	{#if $errors._errors}
		<p role="alert" class="text-sm text-destructive">{$errors._errors.join(" ")}</p>
	{/if}

	<div class="flex gap-2">
		<Form.Button loading={$submitting} disabled={!$formData.body.trim()}>Post update</Form.Button>
		<Button type="button" variant="secondary" disabled={$submitting} onclick={oncancel}>
			Cancel
		</Button>
	</div>
</form>
