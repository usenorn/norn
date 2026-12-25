<script lang="ts">
	import SignInPanel from "#lib/auth/sign-in-panel.svelte";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import { authPath } from "#lib/auth/return-to.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import InstanceLine from "#lib/components/norn/instance-line.svelte";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import { workspaceEntrySchema } from "#lib/auth/workspace-entry-schema.js";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const dropped = new Dropped();

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		id: "workspace-entry",
		validators: zod4Client(workspaceEntrySchema),
		resetForm: false,
		...dropped.events,
	});

	const { form: formData, enhance, submitting } = form;
</script>

<svelte:head><title>Single sign-on · Norn</title></svelte:head>

<SignInPanel
	title="Single sign-on"
	description="Enter your workspace address to continue with your sign-in provider."
>
	{#snippet content()}
		<DroppedSubmission {dropped} />

		<form method="POST" use:enhance class="flex flex-col gap-1">
			<Form.Field {form} name="workspace" class="gap-1.5">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Workspace address</Form.Label>
						<Input
							{...props}
							variant="access"
							autocapitalize="none"
							autocomplete="organization"
							spellcheck="false"
							placeholder="northwind"
							disabled={$submitting}
							bind:value={$formData.workspace}
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					The last part of the link your team signs in at, like {data.auth.host}/northwind.
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Button size="access" class="w-full" loading={$submitting}>
				{$submitting ? "Looking" : "Continue"}
			</Form.Button>
		</form>
	{/snippet}

	{#snippet footer()}
		<Button href={authPath(page.url, "/sign-in")} variant="link" size="inline">
			Sign in with a password instead
		</Button>
		<InstanceLine instance={data.auth} />
	{/snippet}
</SignInPanel>
