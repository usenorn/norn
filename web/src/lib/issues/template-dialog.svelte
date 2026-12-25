<script lang="ts">
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { asDocument, emptyDocument, type Document } from "#lib/editor/document.js";
	import Editor from "#lib/editor/deferred-editor.svelte";
	import { templateSchema, type TemplateInput } from "./template-schema";
	import { templateFields, type IssueTemplate, type TemplateField } from "./templates";

	export type TemplateRefusal = { field: "name" | ""; line: string };

	let {
		workspaceId,
		workspace,
		onsave,
	}: {
		workspaceId: string;
		workspace: string;
		onsave: (input: TemplateInput, stored: IssueTemplate | null) => Promise<TemplateRefusal | null>;
	} = $props();

	const formId = "issue-template-form";

	let opened = $state(false);
	let stored = $state.raw<IssueTemplate | null>(null);
	let unfinished = false;

	const form = superForm(defaults({ body: emptyDocument }, zod4(templateSchema)), {
		id: formId,
		SPA: true,
		dataType: "json",
		validators: zod4Client(templateSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid) return;

			const refusal = await onsave(pending.data, stored);

			if (refusal) setError(pending, refusal.field, refusal.line);
			else close();
		},
	});
	const { form: formData, enhance, errors, submitting, reset } = form;

	export function open(template: IssueTemplate | null) {
		if (!unfinished || stored?.id !== template?.id) {
			stored = template;
			reset({
				data: {
					name: template?.name ?? "",
					description: template?.description ?? "",
					title: template?.title ?? "",
					body: asDocument(template?.bodyDoc ?? emptyDocument),
					requiredFields: template?.requiredFields ?? [],
				},
			});
		}

		unfinished = true;
		opened = true;
	}

	function close() {
		unfinished = false;
		opened = false;
	}

	function insist(field: TemplateField, on: boolean) {
		$formData.requiredFields = on
			? [...$formData.requiredFields, field]
			: $formData.requiredFields.filter((held) => held !== field);
	}
</script>

<Dialog.Root
	bind:open={
		() => opened,
		(open) => {
			if (open || !$submitting) opened = open;
		}
	}
>
	<Dialog.Content showCloseButton={!$submitting} class="max-h-[calc(100dvh-6rem)] overflow-y-auto sm:max-w-2xl">
		<Dialog.Header>
			<Dialog.Title>{stored ? "Change this template" : "A new template"}</Dialog.Title>
			<Dialog.Description>
				What an issue raised from this starts with. Anything the person raising it chooses wins
				over what the template offers.
			</Dialog.Description>
		</Dialog.Header>

		<form id={formId} method="POST" use:enhance class="flex flex-col gap-3.5">
			<Form.Field {form} name="name">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Name</Form.Label>
						<Input
							{...props}
							bind:value={$formData.name}
							placeholder="Bug report"
							disabled={$submitting}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Field {form} name="description">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>What it is for</Form.Label>
						<Input
							{...props}
							bind:value={$formData.description}
							placeholder="Shown beside the name when choosing one"
							disabled={$submitting}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Field {form} name="title">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>The title it starts with</Form.Label>
						<Input
							{...props}
							bind:value={$formData.title}
							placeholder="Left empty, the person writes their own"
							disabled={$submitting}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>

			<div class="flex flex-col gap-1.5">
				<span class="text-sm font-medium text-ink-900">The description it starts with</span>
				<div
					class="rounded-md border border-line-default px-2.5 pb-1 motion-control focus-within:border-ring"
				>
					<Editor
						bind:document={
							() => $formData.body as Document,
							(document) => ($formData.body = document)
						}
						{workspaceId}
						{workspace}
						disabled={$submitting}
						placeholder="The headings and prompts an issue of this kind starts with"
						label="The description this template starts with"
					/>
				</div>
			</div>

			<Form.Fieldset {form} name="requiredFields">
				<Form.Legend>What it insists on</Form.Legend>
				<Form.Description>
					An issue raised from this template is refused until these are chosen.
				</Form.Description>
				<div class="flex flex-wrap gap-x-4 gap-y-1.5 pt-1">
					{#each templateFields as choice (choice.field)}
						<div class="flex items-center gap-1.5">
							<Form.Control>
								{#snippet children({ props })}
									<Checkbox
										{...props}
										value={choice.field}
										checked={$formData.requiredFields.includes(choice.field)}
										disabled={$submitting}
										onCheckedChange={(on) => insist(choice.field, on === true)}
									/>
									<Form.Label class="font-normal">{choice.label}</Form.Label>
								{/snippet}
							</Form.Control>
						</div>
					{/each}
				</div>
				<Form.FieldErrors />
			</Form.Fieldset>
		</form>

		<ControlFailure line={$errors._errors?.join(" ")} />

		<Dialog.Footer>
			<Button variant="ghost" disabled={$submitting} onclick={close}>Cancel</Button>
			<Button type="submit" form={formId} loading={$submitting}>Save template</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
