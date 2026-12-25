<script lang="ts">
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import { tick } from "svelte";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import { Button } from "#lib/components/ui/button/index.js";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import MemoryContentFields from "#lib/memories/memory-content-fields.svelte";
	import MemoryFormFailure from "#lib/memories/memory-form-failure.svelte";
	import { memoryEditPath, memoryPath, type Memory } from "#lib/memories/memories.js";
	import { correctMemoryFormId, correctMemorySchema } from "#lib/memories/memory-schema.js";
	import { correctMemoryPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data, memory }: Pick<PageProps, "data"> & { memory: Memory } = $props();

	const slug = $derived(data.workspace.slug);
	const preview = $derived(
		import.meta.env.DEV ? correctMemoryPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const dropped = new Dropped();

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		id: correctMemoryFormId,
		validators: zod4Client(correctMemorySchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: "never",
		...dropped.events,
	});

	const { form: formData, enhance, message, submitting } = form;

	const failure = $derived(preview?.failure ?? $message);
	const busy = $derived(preview?.submitting ?? $submitting);

	async function overwrite(version: number) {
		$formData.expectedVersion = version;
		await tick();
		form.submit();
	}
</script>

{#if failure}
	<MemoryFormFailure
		{failure}
		title="The correction was not saved"
		retry={memoryEditPath(slug, memory.id)}
		workspace={slug}
		memoryId={memory.id}
		overwrite="Save mine over it"
		{busy}
		onoverwrite={overwrite}
	/>
{/if}

<DroppedSubmission {dropped} />

<form method="POST" use:enhance class="flex flex-col gap-4">
	<input type="hidden" name="workspaceId" value={data.workspace.id} />
	<input type="hidden" name="expectedVersion" value={$formData.expectedVersion} />

	<MemoryContentFields {form} projects={data.projects} disabled={busy} />

	<ActionGroup>
		<Button type="submit" loading={busy}>{busy ? "Saving" : "Save the correction"}</Button>
		<Button variant="ghost" href={memoryPath(slug, memory.id)} aria-disabled={busy}>Cancel</Button>
	</ActionGroup>
</form>
