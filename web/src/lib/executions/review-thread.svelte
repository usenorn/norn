<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Markdown from "#lib/issues/markdown.svelte";
	import { onDateAndTime } from "#lib/time.js";
	import ReviewComposer from "./review-composer.svelte";
	import type { ReviewComment, ReviewThread } from "./review";

	let {
		thread,
		timezone,
		open,
		showHunk = false,
		onreply,
		onedit,
		ondelete,
		onresolve,
	}: {
		thread: ReviewThread;
		timezone: string;
		open: boolean;
		showHunk?: boolean;
		onreply: (parentId: string, body: string, publish: boolean) => Promise<string | null>;
		onedit: (commentId: string, body: string) => Promise<string | null>;
		ondelete: (commentId: string) => Promise<string | null>;
		onresolve: (commentId: string, resolved: boolean) => Promise<string | null>;
	} = $props();

	let replying = $state(false);
	let editing = $state<string | null>(null);
	let expanded = $state(false);
	let failure = $state<string | null>(null);
	let deleting = $state.raw<ReviewComment | null>(null);
	let confirming = $state(false);

	const resolved = $derived(Boolean(thread.root.resolvedAt));
	const folded = $derived(resolved && !expanded);
	const comments = $derived([thread.root, ...thread.replies]);

	async function toggleResolved() {
		failure = null;
		failure = await onresolve(thread.root.id, !resolved);
	}

	function askToDelete(held: ReviewComment) {
		deleting = held;
		confirming = true;
	}
</script>

{#snippet comment(held: ReviewComment)}
	<article class="flex min-w-0 flex-col gap-1.5 px-3 py-2.5">
		<header class="flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-0.5">
			<span class="flex items-center gap-1 text-xs font-medium text-ink-900">
				{#if held.authorKind === "agent"}
					<Chisel name="agents" class="size-3.5 text-muted-foreground" aria-label="An agent wrote this" />
				{/if}
				{held.authorName || "Somebody"}
			</span>
			<time class="tabular-nums text-2xs text-muted-foreground" datetime={held.createdAt}>
				{onDateAndTime(held.createdAt, timezone)}
			</time>
			{#if held.editedAt}
				<Metadata size="micro">edited</Metadata>
			{/if}
			{#if held.pending}
				<Eyebrow tone="attention">Draft</Eyebrow>
			{/if}
		</header>

		{#if editing === held.id}
			<ReviewComposer
				label="Edit your comment"
				initial={held.body}
				placeholder="Say what should change."
				primary={{ label: "Save", publish: false }}
				onsubmit={async (body) => {
					const refused = await onedit(held.id, body);

					if (refused === null) editing = null;

					return refused;
				}}
				oncancel={() => (editing = null)}
			/>
		{:else}
			<Markdown source={held.body} class="text-sm" />

			{#if open && held.mine}
				<div class="flex flex-wrap gap-1">
					<Button variant="ghost" size="xs" onclick={() => (editing = held.id)}>
						Edit
					</Button>
					<Button variant="ghost" size="xs" onclick={() => askToDelete(held)}>
						Delete
					</Button>
				</div>
			{/if}
		{/if}
	</article>
{/snippet}

<div
	class="flex min-w-0 flex-col rounded-sm border border-line-default bg-card font-sans whitespace-normal"
	aria-label={`Comment thread on line ${thread.root.line}`}
	role="group"
>
	{#if thread.root.outdated || resolved}
		<div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 border-b border-line-subtle px-3 py-1.5">
			{#if thread.root.outdated}
				<Eyebrow>Outdated</Eyebrow>
				<Metadata size="micro">
					Left on line {thread.root.line} of {thread.root.path}, which the run has since changed
				</Metadata>
			{/if}
			{#if resolved}
				<Eyebrow tone="success">Resolved</Eyebrow>
				<Metadata size="micro">
					by {thread.root.resolvedByName || "somebody"}
				</Metadata>
				<Button variant="ghost" size="xs" class="ml-auto" onclick={() => (expanded = !expanded)}>
					{expanded ? "Hide" : "Show"} the thread
				</Button>
			{/if}
		</div>
	{/if}

	{#if failure}
		<p role="alert" class="px-3 py-1.5 text-xs text-destructive">{failure}</p>
	{/if}

	{#if showHunk && thread.root.hunk}
		<pre
			class="border-b border-line-subtle bg-card px-3 py-2 font-mono text-2xs leading-relaxed wrap-anywhere whitespace-pre-wrap text-muted-foreground">{thread.root.hunk}</pre>
	{/if}

	{#if !folded}
		<div class="flex min-w-0 flex-col divide-y divide-line-subtle">
			{#each comments as held (held.id)}
				{@render comment(held)}
			{/each}
		</div>

		{#if open}
			<div class="border-t border-line-subtle px-3 py-2">
				{#if replying}
					<ReviewComposer
						label="Reply to this thread"
						placeholder="Reply…"
						primary={{ label: "Add to review", publish: false }}
						secondary={{ label: "Reply now", publish: true }}
								onsubmit={async (body, publish) => {
							const refused = await onreply(thread.root.id, body, publish);

							if (refused === null) replying = false;

							return refused;
						}}
						oncancel={() => (replying = false)}
					/>
				{:else}
					<div class="flex flex-wrap gap-1">
						<Button variant="ghost" size="xs" onclick={() => (replying = true)}>
							Reply
						</Button>
						{#if !thread.root.pending}
							<Button
								variant="ghost"
								size="xs"
								onclick={toggleResolved}
							>
								{resolved ? "Open it again" : "Resolve"}
							</Button>
						{/if}
					</div>
				{/if}
			</div>
		{/if}
	{/if}
</div>

<ConfirmDialog
	bind:open={confirming}
	title={deleting?.id === thread.root.id && thread.replies.length > 0
		? "Delete this thread?"
		: "Delete this comment?"}
	description={deleting?.id === thread.root.id && thread.replies.length > 0
		? "The comment and every reply to it are removed for everybody."
		: "It is removed for everybody and cannot be brought back."}
	action="Delete"
	onconfirm={async () => (deleting ? ondelete(deleting.id) : null)}
/>
