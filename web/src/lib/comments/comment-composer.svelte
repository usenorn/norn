<script lang="ts">
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import AttachmentPicker from "#lib/attachments/attachment-picker.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import UploadList from "#lib/attachments/upload-list.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { attachmentNode } from "#lib/attachments/attachments.js";
	import { settled, type UploadTask } from "#lib/attachments/upload.js";
	import type { CommentDrafts } from "#lib/comments/comment-drafts.svelte.js";
	import Editor from "#lib/editor/deferred-editor.svelte";
	import {
		documentEmpty,
		emptyDocument,
		type Document,
		type DocumentNode,
	} from "#lib/editor/document.js";

	let {
		workspaceId,
		workspace,
		drafts,
		slot,
		failure = null,
		working = false,
		body = emptyDocument,
		placeholder = "Leave a comment",
		label = placeholder,
		submitLabel = "Comment",
		onsubmit,
		oncancel,
		uploads,
		onfiles,
		oncancelupload,
		onretryupload,
		ondismissupload,
	}: {
		workspaceId: string;
		workspace: string;
		drafts: CommentDrafts;
		slot: string;
		failure?: string | null;
		working?: boolean;
		body?: Document;
		placeholder?: string;
		label?: string;
		submitLabel?: string;
		onsubmit: (body: Document, attachmentIds: string[]) => Promise<string | null>;
		oncancel?: () => void;
		uploads?: UploadTask[];
		onfiles?: (files: File[]) => string[] | void;
		oncancelupload?: (id: string) => void;
		onretryupload?: (id: string) => void;
		ondismissupload?: (id: string) => void;
	} = $props();

	const id = $props.id();

	let dropping = $state(false);
	let editor = $state.raw<{
		settle: (taskId: string, content: DocumentNode) => boolean;
		abandon: (taskId: string) => void;
	} | null>(null);

	const draft = $derived(drafts.of(slot, body));
	const sending = $derived(drafts.sending.busy(slot));
	const empty = $derived(documentEmpty(draft));
	const inFlight = $derived((uploads ?? []).some((task) => !settled(task)));
	const attached = $derived(
		(uploads ?? []).filter((task) => task.state === "done" && task.attachment)
	);

	const placed = new Set<string>();

	$effect(() => {
		for (const task of uploads ?? []) {
			if (placed.has(task.id)) continue;

			if (task.state === "failed" || task.state === "cancelled") {
				placed.add(task.id);
				editor?.abandon(task.id);

				continue;
			}

			if (task.state !== "done" || !task.attachment) continue;

			placed.add(task.id);
			editor?.settle(task.id, attachmentNode(task.attachment));
		}
	});

	function take(files: File[]) {
		if (files.length === 0 || !onfiles) return;

		onfiles(files);
	}

	async function send() {
		if (empty || working || sending || inFlight) return;

		const held = { drafts, slot, written: draft };
		const attachmentIds = attached.map((task) => task.attachment?.id ?? "").filter(Boolean);

		await held.drafts.sending.once(held.slot, async () => {
			held.drafts.refuse(held.slot, null);

			const refusal = await onsubmit(held.written, attachmentIds);

			if (refusal) held.drafts.refuse(held.slot, refusal);
			else held.drafts.drop(held.slot);
		});
	}
</script>

<div
	class="flex flex-col gap-2 rounded-lg {dropping ? 'outline-2 outline-dashed outline-offset-2 outline-ring' : ''}"
	role="group"
	ondragover={(event) => {
		if (!onfiles) return;
		event.preventDefault();
		dropping = true;
	}}
	ondragleave={() => (dropping = false)}
	ondrop={(event) => {
		if (!onfiles) return;
		event.preventDefault();
		dropping = false;
		take(Array.from(event.dataTransfer?.files ?? []));
	}}
>
	<Label for="comment-{id}" class="sr-only">{label}</Label>
	<div class="rounded-md border border-line-default px-2.5 pb-1 motion-control focus-within:border-ring">
		<Editor
			bind:this={editor}
			bind:document={() => draft, (written) => drafts.write(slot, written, body)}
			id="comment-{id}"
			{workspaceId}
			{workspace}
			{placeholder}
			{label}
			disabled={working || sending}
			minHeight="min-h-17.5"
			onfiles={onfiles ? (files) => onfiles(files) : undefined}
			onmetaenter={() => {
				void send();

				return true;
			}}
		/>
	</div>

	<ControlFailure line={drafts.refusal(slot) ?? failure} />

	{#if uploads && uploads.length > 0}
		<UploadList
			{uploads}
			oncancel={(taskId) => oncancelupload?.(taskId)}
			onretry={(taskId) => onretryupload?.(taskId)}
			ondismiss={(taskId) => {
				editor?.abandon(taskId);
				ondismissupload?.(taskId);
			}}
		/>
	{/if}

	<ActionGroup>
		{#if onfiles}
			<AttachmentPicker disabled={working || sending} onfiles={take} iconOnly />
		{/if}

		<div class="flex-1"></div>

		{#if oncancel}
			<Button variant="ghost" size="sm" disabled={working || sending} onclick={oncancel}>
				Cancel
			</Button>
		{/if}

		<span class="hidden items-center gap-1.5 text-xs text-muted-foreground sm:inline-flex">
			<Kbd keys="⌘ ↵" /> {submitLabel.toLowerCase()}
		</span>

		<Button size="sm" disabled={working || sending || empty || inFlight} onclick={() => void send()}>
			{working || sending ? "Working" : inFlight ? "Uploading" : submitLabel}
		</Button>
	</ActionGroup>
</div>
