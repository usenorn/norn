<script lang="ts">
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { projectLinkSchema, type ProjectLinkInput } from "./project-link-schema";
	import type { ProjectRefusal } from "./projects";

	let {
		onadd,
		oncancel,
	}: {
		onadd: (input: ProjectLinkInput) => Promise<ProjectRefusal | null>;
		oncancel: () => void;
	} = $props();

	const form = superForm(defaults(zod4(projectLinkSchema)), {
		id: "project-link-form",
		SPA: true,
		validators: zod4Client(projectLinkSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid) return;

			const refusal = await onadd(pending.data);

			if (!refusal) return;
			if (refusal.fields.includes("url")) setError(pending, "url", "That address was refused.");
			else if (refusal.fields.includes("label")) {
				setError(pending, "label", "That label was refused.");
			} else setError(pending, "", refusal.line);
		},
	});

	const { form: formData, enhance, errors, submitting } = form;
</script>

<form method="POST" use:enhance class="flex flex-col gap-1.5">
	<Form.Field {form} name="label">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label class="sr-only">What it is</Form.Label>
				<Input
					{...props}
					bind:value={$formData.label}
					placeholder="What it is"
					disabled={$submitting}
					autocomplete="off"
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="url">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label class="sr-only">Address</Form.Label>
				<Input
					{...props}
					bind:value={$formData.url}
					type="url"
					placeholder="https://"
					disabled={$submitting}
					autocomplete="off"
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	{#if $errors._errors}
		<p role="alert" class="text-sm text-destructive">{$errors._errors.join(" ")}</p>
	{/if}
	<div class="flex gap-1.5">
		<Form.Button size="sm" loading={$submitting}>Pin it</Form.Button>
		<Button type="button" variant="ghost" size="sm" disabled={$submitting} onclick={oncancel}>
			Cancel
		</Button>
	</div>
</form>
