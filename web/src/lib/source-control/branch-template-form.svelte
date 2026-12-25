<script lang="ts">
	import { untrack } from "svelte";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import LeaveGuard from "#lib/components/norn/leave-guard.svelte";
	import { branchTemplateSchema } from "./source-control-schema";

	let {
		stored,
		locked,
		onsave,
	}: {
		stored: string;
		locked: boolean;
		onsave: (branchTemplate: string) => Promise<string | null>;
	} = $props();

	const form = superForm(
		defaults(untrack(() => ({ branchTemplate: stored })), zod4(branchTemplateSchema)),
		{
			id: "branch-template-form",
			SPA: true,
			validators: zod4Client(branchTemplateSchema),
			resetForm: false,
			invalidateAll: false,
			onUpdate: async ({ form: pending }) => {
				if (!pending.valid) return;

				const line = await onsave(pending.data.branchTemplate);

				if (line) setError(pending, "branchTemplate", line);
			},
		}
	);
	const { form: formData, enhance, submitting } = form;

	$effect(() => {
		const template = stored;

		untrack(() => {
			if (!form.isTainted()) formData.set({ branchTemplate: template }, { taint: false });
		});
	});
</script>

<LeaveGuard unsaved={$formData.branchTemplate !== stored} />

<form method="POST" use:enhance>
	<Form.Field {form} name="branchTemplate">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>Branch name</Form.Label>
				<div class="flex flex-wrap items-start gap-2">
					<Input
						{...props}
						bind:value={$formData.branchTemplate}
						disabled={locked || $submitting}
						autocapitalize="none"
						spellcheck="false"
						class="max-w-sm"
					/>
					<Button
						type="submit"
						variant="secondary"
						loading={$submitting}
						disabled={locked || $formData.branchTemplate === stored}
						data-settings-save
					>
						Save
					</Button>
				</div>
			{/snippet}
		</Form.Control>
		<Form.Description>
			What Norn offers on an issue for somebody to copy before starting work. Use
			<code>{"{handle}"}</code>, <code>{"{reference}"}</code> and <code>{"{title}"}</code>.
			The reference is what creates the link, so a template without it is refused.
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>
</form>
