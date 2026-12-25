<script lang="ts">
	import { untrack } from "svelte";
	import { superForm, type SuperValidated } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { sectionPanel } from "#lib/components/norn/section-panel.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { slugFromName } from "#lib/workspace/create-workspace-schema.js";
	import { startProjectSchema } from "./start-project-schema";

	let {
		initial,
		team,
		workspace,
		closed,
	}: {
		initial: SuperValidated<{ name: string; slug: string }, string>;
		team: { name: string } | null;
		workspace: string;
		closed: string;
	} = $props();

	const dropped = new Dropped();

	const form = superForm(
		untrack(() => initial),
		{
			validators: zod4Client(startProjectSchema),
			resetForm: false,
			applyAction: "never",
			...dropped.events,
		}
	);

	const { form: formData, enhance, message, submitting } = form;

	let addressEdited = $state(untrack(() => initial.data.slug !== ""));

	function name(value: string) {
		$formData.name = value;

		if (!addressEdited) $formData.slug = slugFromName(value);
	}
</script>

<form method="POST" use:enhance class={sectionPanel()}>
	<div class="flex flex-col gap-1">
		<Heading size="label">Start a project</Heading>
		<SupportingText>
			Group related issues under one goal.
			{#if team}
				This project belongs to {team.name}. You can add issues from other teams you can see.
			{:else}
				It can draw issues from any team you can see.
			{/if}
		</SupportingText>
	</div>

	{#if $message}
		<Notice variant="destructive" title="Couldn’t create the project">{$message}</Notice>
	{/if}

	<DroppedSubmission {dropped} />

	<Form.Field {form} name="name">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>Name</Form.Label>
				<Input
					{...props}
					placeholder="Checkout rebuild"
					readonly={$submitting}
					value={$formData.name}
					oninput={(event) => name(event.currentTarget.value)}
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Field {form} name="slug">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>Address</Form.Label>
				<Input
					{...props}
					readonly={$submitting}
					bind:value={$formData.slug}
					oninput={() => (addressEdited = true)}
				/>
			{/snippet}
		</Form.Control>
		<Form.Description>
			The project will live at /{workspace}/projects/{$formData.slug || "…"}. It does not change when
			the project is renamed.
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<div class="flex gap-2">
		<Form.Button loading={$submitting}>Start project</Form.Button>
		<Button href={closed} variant="secondary" disabled={$submitting}>Cancel</Button>
	</div>
</form>
