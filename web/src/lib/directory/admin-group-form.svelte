<script lang="ts">
	import { defaults, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { adminGroupSchema } from "./admin-group-schema";

	let {
		adminGroup,
		onsave,
	}: { adminGroup: string; onsave: (adminGroup: string) => Promise<string | null> } = $props();

	let failure = $state<string | null>(null);

	// svelte-ignore state_referenced_locally
	const form = superForm(defaults({ adminGroup }, zod4(adminGroupSchema)), {
		id: "directory-admin-group",
		SPA: true,
		validators: zod4Client(adminGroupSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending }) => {
			if (pending.valid) failure = await onsave(pending.data.adminGroup);
		},
	});
	const { form: formData, enhance, submitting } = form;
	const dirty = $derived($formData.adminGroup.trim() !== adminGroup);
</script>

<form method="POST" use:enhance class="flex flex-col gap-1.5">
	<Form.Field {form} name="adminGroup">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>Group whose members administer this workspace</Form.Label>
				<div class="flex gap-2">
					<Input
						{...props}
						class="flex-1"
						placeholder="norn-admins"
						autocapitalize="none"
						spellcheck="false"
						disabled={$submitting}
						bind:value={$formData.adminGroup}
					/>
					<Button type="submit" variant="secondary" loading={$submitting} disabled={!dirty}>Save</Button>
				</div>
			{/snippet}
		</Form.Control>
		<Form.Description>
			Everybody else the directory sends is an ordinary member. Leave this empty and the directory
			grants nobody administration. Sync will never remove the last administrator.
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>
	<ControlFailure line={failure} />
</form>
