<script lang="ts">
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Dot from "@lucide/svelte/icons/dot";
	import Info from "@lucide/svelte/icons/info";
	import Reply from "@lucide/svelte/icons/reply";
	import SmilePlus from "@lucide/svelte/icons/smile-plus";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import Markdown from "#lib/issues/markdown.svelte";
	import CommentComposer from "#lib/comments/comment-composer.svelte";
	import {
		commentSlot,
		replySlot,
		rewriteSlot,
		type CommentDrafts,
	} from "#lib/comments/comment-drafts.svelte.js";
	import { asDocument, type Document } from "#lib/editor/document.js";
	import {
		authorLabel,
		commentFailureMessage,
		reacted,
		reactionGlyphs,
		reactionLabels,
		reactions,
		unreachableLine,
		type CommentFailure,
		type CommentMention,
		type CommentReaction,
		type CommentThread,
		type IssueComment,
	} from "#lib/comments/comments.js";
	import type { UploadTask } from "#lib/attachments/upload.js";

	let {
		thread,
		events = [],
		canEdit = true,
		lockedLine = "",
		workspaceId,
		workspace,
		accountId,
		drafts,
		when,
		working = false,
		loadingEarlier = false,
		earlierFailed = false,
		failure = null,
		unreachable = [],
		onpost,
		onedit,
		onremove,
		onreact,
		onmore,
		onpromote,
		uploads,
		onfiles,
		oncancelupload,
		onretryupload,
		ondismissupload,
	}: {
		thread: CommentThread;
		events?: { id: string; at: string; line: string }[];
		canEdit?: boolean;
		lockedLine?: string;
		workspaceId: string;
		workspace: string;
		accountId: string;
		drafts: CommentDrafts;
		when: (instant: string) => string;
		working?: boolean;
		loadingEarlier?: boolean;
		earlierFailed?: boolean;
		failure?: CommentFailure | null;
		unreachable?: CommentMention[];
		onpost: (
			body: Document,
			attachmentIds: string[],
			parentCommentId?: string
		) => Promise<string | null>;
		onedit: (commentId: string, body: Document) => Promise<string | null>;
		onremove: (commentId: string) => void;
		onreact: (commentId: string, reaction: CommentReaction, on: boolean) => Promise<string | null>;
		onmore: () => void;
		onpromote?: (comment: IssueComment, into: "issue" | "description") => void;
		uploads?: UploadTask[];
		onfiles?: (files: File[]) => string[] | void;
		oncancelupload?: (id: string) => void;
		onretryupload?: (id: string) => void;
		ondismissupload?: (id: string) => void;
	} = $props();

	const ready = $derived(thread.kind === "ready" ? thread : null);
	const missed = $derived(unreachableLine(unreachable));
	const stream = $derived(
		[
			...(ready?.comments ?? []).map((comment) => ({ at: comment.createdAt, comment, event: null })),
			...events.map((event) => ({ at: event.at, comment: null, event })),
		].sort((first, second) => first.at.localeCompare(second.at))
	);

	function reactionSlot(commentId: string): string {
		return `reaction:${commentId}`;
	}

	async function react(commentId: string, reaction: CommentReaction, on: boolean) {
		const held = drafts;

		held.refuse(reactionSlot(commentId), null);
		held.refuse(reactionSlot(commentId), await onreact(commentId, reaction, on));
	}

	function editable(comment: IssueComment): boolean {
		return !comment.deleted && comment.authorAccountId === accountId;
	}

	function removable(comment: IssueComment): boolean {
		return !comment.deleted && comment.authorAccountId === accountId;
	}
</script>

{#snippet entry(comment: IssueComment, reply: boolean)}
	<li
		id="comment-{comment.id}"
		class="flex scroll-mt-16 flex-col gap-1.75 rounded-sm py-3.25 target:bg-surface-cursor {reply
			? 'pl-4'
			: 'border-t border-line-subtle'}"
	>
		<div class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
			<span class="flex items-center gap-1 text-md font-medium tracking-snug text-ink-900">
				{#if comment.authorKind === "agent"}
					<Chisel name="agents" class="size-3.5 text-muted-foreground" aria-label="An agent wrote this" />
				{/if}
				{authorLabel(comment)}
			</span>
			<Metadata format="number">
				<time datetime={comment.createdAt}>{when(comment.createdAt)}</time>
			</Metadata>
			{#if comment.edited}
				<Metadata>
					edited{comment.editedAt ? ` ${when(comment.editedAt)}` : ""}
				</Metadata>
			{/if}
		</div>

		{#if comment.deleted}
			<p class="text-sm text-muted-foreground italic">This comment was deleted.</p>
		{:else if drafts.rewriting === comment.id}
			<CommentComposer
				{workspaceId}
				{workspace}
				{drafts}
				slot={rewriteSlot(comment.id)}
				{working}
				body={asDocument(comment.bodyDoc)}
				placeholder="Edit your comment"
				submitLabel="Save"
				onsubmit={async (body) => {
					const refusal = await onedit(comment.id, body);

					if (!refusal) drafts.closeRewrite(comment.id);

					return refusal;
				}}
				oncancel={() => drafts.closeRewrite(comment.id)}
			/>
		{:else}
			<Markdown source={comment.body} />

			{#if comment.mentions.length > 0}
				<SupportingText size="caption">
					Mentioned {comment.mentions.map((mention) => mention.name).join(", ")}
				</SupportingText>
			{/if}
		{/if}

		<div class="flex flex-wrap items-center gap-1">
			{#each comment.reactions as tally (tally.reaction)}
				<Button
					variant={reacted(tally, accountId) ? "secondary" : "ghost"}
					size="sm"
					disabled={working || comment.deleted}
					aria-pressed={reacted(tally, accountId)}
					aria-label="{reactionLabels[tally.reaction]} ({tally.accountIds.length})"
					onclick={() => void react(comment.id, tally.reaction, !reacted(tally, accountId))}
				>
					<span aria-hidden="true">{reactionGlyphs[tally.reaction]}</span>
					{tally.accountIds.length}
				</Button>
			{/each}

			{#if !comment.deleted}
				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<Button {...props} variant="ghost" size="sm" disabled={working} aria-label="React">
								<SmilePlus aria-hidden="true" />
							</Button>
						{/snippet}
					</DropdownMenu.Trigger>
					<DropdownMenu.Content align="start">
						{#each reactions as reaction (reaction)}
							<DropdownMenu.Item onSelect={() => void react(comment.id, reaction, true)}>
								<span aria-hidden="true">{reactionGlyphs[reaction]}</span>
								{reactionLabels[reaction]}
							</DropdownMenu.Item>
						{/each}
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			{/if}

			{#if !reply}
				<Button
					variant="ghost"
					size="sm"
					disabled={working}
					onclick={() => (drafts.replyingTo = drafts.replyingTo === comment.id ? "" : comment.id)}
				>
					<Chisel name="reply" />
					Reply
				</Button>
			{/if}

			{#if editable(comment)}
				<Button
					variant="ghost"
					size="sm"
					disabled={working}
					onclick={() => (drafts.rewriting = drafts.rewriting === comment.id ? "" : comment.id)}
				>
					Edit
				</Button>
			{/if}

			{#if removable(comment)}
				<Button variant="ghost" size="sm" disabled={working} onclick={() => onremove(comment.id)}>
					Delete
				</Button>
			{/if}

			{#if onpromote && !comment.deleted}
				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<Button {...props} variant="ghost" size="sm" disabled={working}>Turn into</Button>
						{/snippet}
					</DropdownMenu.Trigger>
					<DropdownMenu.Content align="start">
						<DropdownMenu.Item onSelect={() => onpromote(comment, "issue")}>
							A sub-issue
						</DropdownMenu.Item>
						<DropdownMenu.Item onSelect={() => onpromote(comment, "description")}>
							Part of the description
						</DropdownMenu.Item>
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			{/if}
		</div>

		<ControlFailure line={drafts.refusal(reactionSlot(comment.id))} />

		{#if comment.replies.length > 0}
			<ul class="flex flex-col gap-4">
				{#each comment.replies as child (child.id)}
					{@render entry(child, true)}
				{/each}
			</ul>
		{/if}

		{#if drafts.replyingTo === comment.id}
			<div class="pl-4">
				<CommentComposer
					{workspaceId}
					{workspace}
					{drafts}
					slot={replySlot(comment.id)}
					{working}
					placeholder="Reply to {authorLabel(comment)}"
					submitLabel="Reply"
					onsubmit={async (body, attachmentIds) => {
						const refusal = await onpost(body, attachmentIds, comment.id);

						if (!refusal) drafts.closeReply(comment.id);

						return refusal;
					}}
					oncancel={() => drafts.closeReply(comment.id)}
				/>
			</div>
		{/if}
	</li>
{/snippet}

<div class="flex flex-col gap-2">
	{#if missed}
		<Alert.Root>
			<Alert.Title>Some people were not notified</Alert.Title>
			<Alert.Description>{missed}</Alert.Description>
		</Alert.Root>
	{/if}

	{#if thread.kind === "loading"}
		<Skeleton class="h-24" aria-busy="true" />
	{:else if thread.kind === "unavailable"}
		<SupportingText>We could not read this conversation.</SupportingText>
	{:else}
		{#if ready?.nextCursor}
			<Button
				loading={loadingEarlier}
				onclick={onmore}
				variant="secondary" size="sm" class="w-full"
			>
				{loadingEarlier ? "Loading" : "Load earlier comments"}
			</Button>
			<ControlFailure
				line={earlierFailed ? "Earlier comments did not load. Try again in a moment." : null}
			/>
		{/if}

		{#if stream.length > 0}
			<ul class="flex flex-col">
				{#each stream as item (item.comment?.id ?? item.event?.id)}
					{#if item.comment}
						{@render entry(item.comment, false)}
					{:else if item.event}
						<li class="flex min-h-7 items-start gap-2.25 py-1.25">
							<span class="inline-flex h-4.5 w-4 flex-none items-center justify-center">
								<Dot class="size-3 text-muted-foreground" aria-hidden="true" />
							</span>
							<span class="min-w-0 text-sm text-pretty text-ink-600">{item.event.line}</span>
							<span class="min-w-2 flex-1"></span>
							<span class="pt-px tabular-nums text-2xs whitespace-nowrap text-muted-foreground">
								<time datetime={item.event.at}>{when(item.event.at)}</time>
							</span>
						</li>
					{/if}
				{/each}
			</ul>
		{/if}

	{/if}

	{#if canEdit}
		<div class="mt-1.5 flex gap-2.75 pt-2">
			<div class="min-w-0 flex-1">
				<CommentComposer
					{workspaceId}
					{workspace}
					{drafts}
					slot={commentSlot}
					failure={failure && commentFailureMessage(failure)}
					{working}
					{uploads}
					{onfiles}
					{oncancelupload}
					{onretryupload}
					{ondismissupload}
					label="Write a comment"
					placeholder="Ask a question or leave what you found. Watchers are notified."
					submitLabel="Comment"
					onsubmit={(body, attachmentIds) => onpost(body, attachmentIds)}
				/>
			</div>
		</div>
	{:else if lockedLine}
		<div
			class="mt-2 flex min-h-11 items-center gap-2.25 rounded-md border border-line-default px-2.75"
		>
			<Info class="size-icon-row shrink-0 text-muted-foreground" aria-hidden="true" />
			<Metadata size="body">{lockedLine}</Metadata>
		</div>
	{/if}
</div>
