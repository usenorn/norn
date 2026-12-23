<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { tick } from "svelte";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import { Button } from "#lib/components/ui/button/index.js";
	import MemoriesHeader from "#lib/memories/memories-header.svelte";
	import MemoryContentFields from "#lib/memories/memory-content-fields.svelte";
	import MemoryDraftStatus from "#lib/memories/memory-draft-status.svelte";
	import MemoryFormFailure from "#lib/memories/memory-form-failure.svelte";
	import { memoryEditPath, memoryPath } from "#lib/memories/memories.js";
	import { correctMemoryFormId, correctMemorySchema } from "#lib/memories/memory-schema.js";
	import { correctMemoryPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const slug = $derived(data.workspace.slug);
	const preview = $derived(
		import.meta.env.DEV ? correctMemoryPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);
	const draft = $derived(preview?.draft ?? data.draft);

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		id: correctMemoryFormId,
		validators: zod4Client(correctMemorySchema),
		resetForm: false,
		invalidateAll: false,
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

<svelte:head>
	<title>Correct a memory · {data.workspace.name} · Norn</title>
</svelte:head>

<MemoriesHeader workspace={slug} title="Correct" />

<div class="flex-1 overflow-y-auto">
	<div class={indexBody({ layout: "editor" })}>
		{#if draft.kind !== "ready"}
			<MemoryDraftStatus {draft} workspace={slug} workspaceName={data.workspace.name} />
		{:else}
			<div class="flex flex-col gap-1">
				<Heading>Correct this memory</Heading>
				<SupportingText>
					A correction fixes what the memory says and keeps its history. When a new fact replaces it,
					supersede it instead.
				</SupportingText>
			</div>

			{#if failure}
				<MemoryFormFailure
					{failure}
					title="The correction was not saved"
					retry={memoryEditPath(slug, draft.memory.id)}
					workspace={slug}
					memoryId={draft.memory.id}
					overwrite="Save mine over it"
					{busy}
					onoverwrite={overwrite}
				/>
			{/if}

			<form method="POST" use:enhance class="flex flex-col gap-4">
				<input type="hidden" name="workspaceId" value={data.workspace.id} />
				<input type="hidden" name="expectedVersion" value={$formData.expectedVersion} />

				<MemoryContentFields {form} projects={data.projects} disabled={busy} />

				<ActionGroup>
					<Button type="submit" disabled={busy}>{busy ? "Saving" : "Save the correction"}</Button>
					<Button variant="ghost" href={memoryPath(slug, draft.memory.id)} aria-disabled={busy}>Cancel</Button>
				</ActionGroup>
			</form>
		{/if}
	</div>
</div>
