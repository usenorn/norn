<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import AudienceFields from "#lib/docs/audience-fields.svelte";
	import DocsHeader from "#lib/docs/docs-header.svelte";
	import { newDocFormId, newDocSchema } from "#lib/docs/doc-schema.js";
	import { ancestry, docFailureMessage, docPath, docsPath } from "#lib/docs/docs.js";
	import { newDocPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: Pick<PageProps, "data"> = $props();

	const slug = $derived(data.workspace.slug);
	const known = $derived(data.tree.kind === "ready" ? data.tree.docs : []);
	const trail = $derived(data.parentDoc ? [...ancestry(known, data.parentDoc.id), data.parentDoc] : []);

	const dropped = new Dropped();

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		id: newDocFormId,
		validators: zod4Client(newDocSchema),
		resetForm: false,
		applyAction: "never",
		...dropped.events,
	});

	const { form: formData, enhance, message, submitting } = form;

	const preview = $derived(
		import.meta.env.DEV ? newDocPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);
	const failure = $derived(preview?.failure ?? $message);
	const busy = $derived(preview?.submitting ?? $submitting);
</script>

<svelte:head>
	<title>New doc · {data.workspace.name} · Norn</title>
</svelte:head>

<DocsHeader workspace={slug} {trail} title="New doc" />

<div class="flex-1 overflow-y-auto">
	<div class={indexBody({ layout: "editor" })}>
		<div class="flex flex-col gap-1">
			<Heading>Name your document</Heading>
			<SupportingText>
				{#if data.parentDoc}
					It is filed under “{data.parentDoc.title}”. You write the rest once it exists.
				{:else}
					Choose who can read it. You can start writing after you create it.
				{/if}
			</SupportingText>
		</div>

		{#if failure}
			<Notice variant="destructive" title="The doc was not created">
				{docFailureMessage(failure)}
			</Notice>
		{/if}

		<DroppedSubmission {dropped} />

		<form method="POST" use:enhance class="flex flex-col gap-4">
			<input type="hidden" name="workspaceId" value={data.workspace.id} />
			<input type="hidden" name="parentId" value={$formData.parentId} />

			<Form.Field {form} name="title">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Title</Form.Label>
						<Input {...props} {@attach (node: HTMLInputElement) => node.focus({ preventScroll: true })} bind:value={$formData.title} disabled={busy} autocomplete="off" />
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>

			<AudienceFields {form} projects={data.reachable} disabled={busy} />

			<ActionGroup>
				<Button type="submit" loading={busy}>
					{busy ? "Creating" : "Create doc"}
				</Button>
				<Button
					variant="ghost"
					href={data.parentDoc ? docPath(slug, data.parentDoc.id) : docsPath(slug)}
					aria-disabled={busy}
				>
					Cancel
				</Button>
			</ActionGroup>
		</form>
	</div>
</div>
