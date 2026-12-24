<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import { sectionPanel } from "#lib/components/norn/section-panel.svelte";
	import AgentScopePicker from "./agent-scope-picker.svelte";
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import type { ProjectSummary } from "#lib/projects/projects.js";
	import { agentScopes, type AgentScope } from "./agents";
	import { agentScopeSchema } from "./agent-scope-schema";
	import type { AgentSaveRefusal } from "./agent-record";

	let {
		scope,
		projectId,
		projects,
		mayOpenToWorkspace,
		onsave,
	}: {
		scope: AgentScope;
		projectId: string;
		projects: ProjectSummary[];
		mayOpenToWorkspace: boolean;
		onsave: (input: { scope: AgentScope; projectId: string }) => Promise<AgentSaveRefusal | null>;
	} = $props();

	// svelte-ignore state_referenced_locally
	const opened = { scope, projectId };

	let held = $state(opened);

	let failure = $state<string | null>(null);

	const form = superForm(defaults(opened, zod4(agentScopeSchema)), {
		id: "agent-scope-form",
		SPA: true,
		validators: zod4Client(agentScopeSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid) return;

			failure = null;

			const refused = await onsave(pending.data);

			if (!refused) held = { ...pending.data };
			else if (refused.onField) setError(pending, "projectId", refused.line);
			else failure = refused.line;
		},
	});

	const { form: formData, enhance, submitting } = form;

	const offered = $derived(
		agentScopes.filter(
			(offer) =>
				(offer !== "workspace" || mayOpenToWorkspace || scope === "workspace") &&
				(offer !== "project" || projects.length > 0 || scope === "project")
		)
	);

	const dirty = $derived(
		$formData.scope !== held.scope || $formData.projectId !== held.projectId
	);
</script>

<form
	id="agent-scope-form"
	method="POST"
	use:enhance
	class={sectionPanel({ tone: "emphasis" })}
>
	<Form.Fieldset {form} name="scope">
		<Form.Legend>Who can assign issues</Form.Legend>
		<AgentScopePicker
			options={offered}
			bind:scope={$formData.scope}
			bind:projectId={$formData.projectId}
			disabled={$submitting}
		/>
		<Form.FieldErrors />
	</Form.Fieldset>

	{#if $formData.scope === "project"}
		<Form.Field {form} name="projectId">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>Project</Form.Label>
					<NativeSelect.Root
						{...props}
						bind:value={$formData.projectId}
						disabled={$submitting}
						class="max-w-sm"
					>
						<NativeSelect.Option value="">Choose a project</NativeSelect.Option>
						{#each projects as project (project.id)}
							<NativeSelect.Option value={project.id}>{project.name}</NativeSelect.Option>
						{/each}
					</NativeSelect.Root>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	{/if}

	<ControlFailure line={failure} />

	<div class="flex justify-end">
		<Button type="submit" size="sm" loading={$submitting} disabled={!dirty}>
			Save scope
		</Button>
	</div>
</form>
