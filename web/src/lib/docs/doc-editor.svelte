<script lang="ts">
	import Notice from "#lib/components/norn/notice.svelte";
	import { afterNavigate, beforeNavigate, type BeforeNavigate } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { defaults, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import { api } from "#lib/api/index.js";
	import { resumeNavigation } from "#lib/resume-navigation.js";
	import { attempt } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Autosave, type SaveOutcome, type SaveState } from "#lib/editor/autosave.svelte.js";
	import { asDocument, sameDocument, withParagraph, type Document } from "#lib/editor/document.js";
	import EditConflict from "#lib/editor/edit-conflict.svelte";
	import SaveStatus from "#lib/editor/save-status.svelte";
	import Editor from "#lib/editor/editor.svelte";
	import { docTitleFormId, docTitleFormSchema, docTitleSchema } from "./doc-schema";
	import { useRetitledDocs } from "./retitled-docs.svelte.js";
	import { docFailureMessage, readDocFailure, type Doc, type DocFailure } from "./docs";

	let {
		doc,
		workspaceId,
		workspace,
		shownSave,
		shownConflict,
	}: {
		doc: Doc;
		workspaceId: string;
		workspace: string;
		shownSave?: SaveState;
		shownConflict?: { mine: Document; theirs: Document };
	} = $props();

	const keepaliveLimit = 60_000;

	const retitledDocs = useRetitledDocs();

	type Written = { title: string; content: Document };

	// svelte-ignore state_referenced_locally
	let content = $state.raw<Document>(withParagraph(asDocument(doc.content)));
	// svelte-ignore state_referenced_locally
	let base = $state.raw<Written>({ title: doc.title, content });
	// svelte-ignore state_referenced_locally
	let version = $state(doc.version);
	let conflicted = $state.raw<Document | null>(null);
	let refusal = $state.raw<DocFailure | null>(null);

	// svelte-ignore state_referenced_locally
	const titleForm = superForm(defaults({ title: doc.title }, zod4(docTitleFormSchema)), {
		id: docTitleFormId,
		SPA: true,
		validators: zod4Client(docTitleFormSchema),
		validationMethod: "oninput",
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: entered }) => {
			if (entered.valid) await autosave.flush();
		},
	});

	const { form: titleData, enhance } = titleForm;

	const titled = $derived(docTitleSchema.safeParse($titleData.title));
	const changed = $derived(
		(titled.success && titled.data !== base.title) || !sameDocument(content, base.content)
	);

	const unsaved = $derived(
		conflicted !== null || $titleData.title.trim() !== base.title || !sameDocument(content, base.content)
	);

	const autosave = new Autosave(save);

	let hiding = false;
	let resuming = false;
	let written = false;
	let destination: BeforeNavigate | null = null;
	let abandoning = $state(false);

	const conflict = $derived(
		shownConflict ?? (conflicted ? { mine: conflicted, theirs: asDocument(doc.content) } : null)
	);

	async function save(): Promise<SaveOutcome> {
		if (conflicted) return "conflict";
		if (!titled.success) return "failed";

		const sent: Written = { title: titled.data, content };
		const retitled = sent.title !== base.title;
		const rewritten = !sameDocument(sent.content, base.content);

		if (!retitled && !rewritten) return "saved";

		refusal = null;

		const body = {
			expectedVersion: version,
			...(retitled ? { title: sent.title } : {}),
			...(rewritten ? { content: sent.content } : {}),
		};
		const outlives = hiding && new Blob([JSON.stringify(body)]).size < keepaliveLimit;

		const outcome = await attempt({
			run: () =>
				api.PATCH("/workspaces/{workspaceId}/docs/{docId}", {
					params: { path: { workspaceId, docId: doc.id } },
					body,
					keepalive: outlives,
				}),
		});

		if (outcome.kind === "done") {
			base = sent;
			version = outcome.value.version;
			written = true;
			if (retitled) retitledDocs.retitle(doc.id, sent.title);

			return "saved";
		}

		if (outcome.kind === "unknown") return "unknown";

		const failure = readDocFailure(outcome.problem);

		if (failure.kind === "stale") {
			conflicted = sent.content;
			await invalidate(keys.doc(doc.id));

			return "conflict";
		}

		refusal = failure;

		return "failed";
	}

	function keepMine() {
		base = { title: doc.title, content: withParagraph(asDocument(doc.content)) };
		version = doc.version;
		conflicted = null;
		autosave.rest();
		void autosave.flush();
	}

	function takeTheirs() {
		const theirs = withParagraph(asDocument(doc.content));

		content = theirs;
		$titleData.title = doc.title;
		base = { title: doc.title, content: theirs };
		version = doc.version;
		conflicted = null;
		autosave.rest();
	}

	const due = $derived(
		changed && !conflicted && titled.success ? { title: titled.data, content } : null
	);

	$effect(() => {
		if (due) autosave.schedule();
	});

	beforeNavigate((navigation) => {
		if (resuming || !(unsaved || written)) return;

		if (navigation.type === "leave" && !unsaved) return;

		navigation.cancel();

		if (navigation.type === "leave") {
			flushWhileHiding();

			return;
		}

		const waiting = destination !== null;

		destination = navigation;
		if (!waiting) void leave();
	});

	afterNavigate(() => {
		resuming = false;
	});

	async function leave() {
		let outcome: SaveOutcome = "saved";

		while (unsaved && outcome === "saved") outcome = await autosave.flush();

		if (unsaved) {
			abandoning = true;

			return;
		}

		await resume();
	}

	async function resume() {
		const heading = destination;

		destination = null;
		if (!heading?.to) return;

		resuming = true;
		if (written) await invalidate(keys.doc(doc.id));

		resumeNavigation(heading);
	}

	async function abandon(): Promise<null> {
		await resume();

		return null;
	}

	function flushWhileHiding() {
		if (!changed || conflicted || !titled.success) return;

		hiding = true;
		void autosave.flush().finally(() => (hiding = false));
	}

	const standing = $derived(shownSave ?? autosave.state);
</script>

<svelte:document
	onvisibilitychange={() => {
		if (document.visibilityState === "hidden") flushWhileHiding();
	}}
/>

<ConfirmDialog
	bind:open={
		() => abandoning,
		(open) => {
			abandoning = open;
			if (!open) destination = null;
		}
	}
	title="Leave without saving?"
	description="Your last changes to this doc are not saved. Leaving now throws them away."
	action="Leave without saving"
	onconfirm={abandon}
/>

<div class="flex flex-col gap-1.5">
	<div class="flex min-h-control-sm flex-wrap items-center gap-2">
		<SaveStatus {standing} onretry={() => void autosave.flush()} />
	</div>

	{#if refusal}
		<Notice variant="destructive" title="Your last change was not saved">
			{docFailureMessage(refusal)}
		</Notice>
	{/if}

	<form method="POST" use:enhance>
		<Form.Field form={titleForm} name="title">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label class="sr-only">Title</Form.Label>
					<Input
						{...props}
						bind:value={$titleData.title}
						variant="heading"
						placeholder="Untitled"
						autocomplete="off"
						disabled={standing.kind === "conflict"}
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</form>

	{#if conflict}
		<EditConflict
			mine={conflict.mine}
			theirs={conflict.theirs}
			{workspaceId}
			{workspace}
			summary="Somebody saved a different version of this doc while you were writing. Neither has been thrown away."
			mineLabel="The doc as you wrote it"
			theirsLabel="The doc as it was saved"
			busy={standing.kind === "saving"}
			onkeep={keepMine}
			ontake={takeTheirs}
		/>
	{/if}

	<Editor
		bind:document={content}
		{workspaceId}
		{workspace}
		label="Doc text"
		placeholder="Write, or type / for blocks…"
		minHeight="min-h-80"
		disabled={Boolean(conflict)}
		autofocus
	/>
</div>
