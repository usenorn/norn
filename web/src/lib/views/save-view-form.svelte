<script lang="ts">
	import { defaults, setMessage, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import { invalidate } from "#lib/api/invalidate.js";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import Notice from "#lib/components/norn/notice.svelte";
	import type { IssueQueryBody } from "#lib/issues/filter.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import { personalViewSchema } from "./view-schema.js";

	let {
		workspaceId,
		query,
		hrefOf,
		onclose,
	}: {
		workspaceId: string;
		query: IssueQueryBody;
		hrefOf: (viewId: string) => string;
		onclose: () => void;
	} = $props();

	const form = superForm(defaults(zod4(personalViewSchema)), {
		id: "save-view",
		SPA: true,
		resetForm: false,
		validators: zod4Client(personalViewSchema),
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid) return;

			const outcome = await attempt({
				run: () =>
					api.POST("/workspaces/{workspaceId}/saved-views", {
						params: { path: { workspaceId } },
						body: {
							name: pending.data.name,
							sharing: "personal",
							filter: query.filter,
							sort: query.sort,
							groupBy: query.groupBy,
						},
					}),
			});

			if (outcome.kind !== "done") {
				setMessage(pending, outcomeLine(outcome, "Nothing changed — try again."));

				return;
			}

			showSuccess(`Saved ${outcome.value.name}`, { href: hrefOf(outcome.value.id) });
			void invalidate(keys.views(workspaceId));
			onclose();
		},
	});
	const { form: formData, enhance, submitting, message } = form;
</script>

<form method="POST" use:enhance class="flex flex-col gap-3">
	{#if $message}
		<Notice variant="destructive" title="We could not save that view">{$message}</Notice>
	{/if}
	<div class="flex flex-wrap items-end gap-2">
		<Form.Field {form} name="name" class="min-w-0 flex-[1_1_200px]">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>Save what you are looking at, for yourself</Form.Label>
					<Input
						{...props}
						bind:value={$formData.name}
						disabled={$submitting}
						placeholder="Urgent and unassigned"
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Button size="sm" loading={$submitting}>Save view</Form.Button>
		<Button type="button" variant="secondary" size="sm" disabled={$submitting} onclick={onclose}>
			Cancel
		</Button>
	</div>
</form>
