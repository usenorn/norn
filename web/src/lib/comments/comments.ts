import type { components } from "#lib/api/dashboard.gen.js";

export type IssueComment = components["schemas"]["IssueComment"];
export type CommentMention = components["schemas"]["CommentMention"];
export type CommentReaction = components["schemas"]["CommentReaction"];
export type CommentReactionTally = components["schemas"]["CommentReactionTally"];
export type MentionTarget = components["schemas"]["MentionTarget"];

export type CommentThread =
	| { kind: "loading" }
	| { kind: "empty" }
	| { kind: "ready"; comments: IssueComment[]; nextCursor?: string }
	| { kind: "unavailable" };

export type CommentFailure =
	| { kind: "deleted" }
	| { kind: "not_replyable" }
	| { kind: "not_yours" }
	| { kind: "invalid"; fields: string[] }
	| { kind: "gone" }
	| { kind: "uncertain" }
	| { kind: "unavailable" };

export const reactions: CommentReaction[] = [
	"up",
	"down",
	"celebrate",
	"thinking",
	"eyes",
	"heart",
];

export const reactionGlyphs: Record<CommentReaction, string> = {
	up: "👍",
	down: "👎",
	celebrate: "🎉",
	thinking: "🤔",
	eyes: "👀",
	heart: "❤️",
};

export const reactionLabels: Record<CommentReaction, string> = {
	up: "Agree",
	down: "Disagree",
	celebrate: "Celebrate",
	thinking: "Thinking about it",
	eyes: "Looking at it",
	heart: "Love it",
};

const failureMessages: Record<CommentFailure["kind"], string> = {
	deleted: "This comment was deleted while you were looking at it.",
	not_replyable: "Replies go on a top-level comment, not on another reply.",
	not_yours: "Only the person who wrote a comment can edit it.",
	invalid: "Write something first — a comment cannot be empty.",
	gone: "This comment is no longer here.",
	uncertain:
		"We could not tell whether this was posted. Look for it in the discussion before sending it again.",
	unavailable: "Nothing was saved. Wait a moment and try again.",
};

export function commentFailureMessage(failure: CommentFailure): string {
	return failureMessages[failure.kind];
}

export function readCommentFailure(error: unknown): CommentFailure {
	if (!error || typeof error !== "object") return { kind: "unavailable" };

	const problem = error as {
		code?: string;
		errors?: { field?: string }[];
		status?: number;
	};

	if (problem.code === "comment_deleted") return { kind: "deleted" };
	if (problem.code === "comment_not_replyable") return { kind: "not_replyable" };

	if (problem.errors) {
		return {
			kind: "invalid",
			fields: problem.errors.map((entry) => entry.field ?? "").filter(Boolean),
		};
	}

	if (problem.status === 403) return { kind: "not_yours" };
	if (problem.status === 404) return { kind: "gone" };

	return { kind: "unavailable" };
}

export function replaceComment(comments: IssueComment[], changed: IssueComment): IssueComment[] {
	return comments.map((comment) =>
		comment.id === changed.id
			? { ...changed, replies: changed.replies.length > 0 ? changed.replies : comment.replies }
			: { ...comment, replies: replaceComment(comment.replies, changed) }
	);
}

export function findComment(comments: IssueComment[], id: string): IssueComment | undefined {
	for (const comment of comments) {
		const found = comment.id === id ? comment : findComment(comment.replies, id);

		if (found) return found;
	}

	return undefined;
}

export function placeComment(comments: IssueComment[], arrived: IssueComment): IssueComment[] {
	if (findComment(comments, arrived.id)) return replaceComment(comments, arrived);
	if (!arrived.parentCommentId) return [...comments, arrived];

	return comments.map((comment) =>
		comment.id === arrived.parentCommentId
			? { ...comment, replies: [...comment.replies, arrived] }
			: comment
	);
}

export function aheadOf(read: CommentThread, heard: IssueComment[]): IssueComment[] {
	const listed = read.kind === "ready" ? read.comments : [];

	return heard.filter((comment) => {
		const known = findComment(listed, comment.id);

		if (!known) return !comment.deleted;
		if (known.deleted !== comment.deleted) return comment.deleted;

		return (comment.editedAt ?? "") > (known.editedAt ?? "");
	});
}

export function holdsReaction(
	comment: IssueComment,
	reaction: CommentReaction,
	accountId: string
): boolean {
	return comment.reactions.some(
		(tally) => tally.reaction === reaction && tally.accountIds.includes(accountId)
	);
}

export function withReaction(
	comment: IssueComment,
	reaction: CommentReaction,
	accountId: string,
	on: boolean
): IssueComment {
	const tally = comment.reactions.find((held) => held.reaction === reaction);
	const others = (tally?.accountIds ?? []).filter((held) => held !== accountId);
	const accountIds = on ? [...others, accountId] : others;

	if (!tally) {
		return on ? { ...comment, reactions: [...comment.reactions, { reaction, accountIds }] } : comment;
	}

	return {
		...comment,
		reactions: comment.reactions
			.map((held) => (held.reaction === reaction ? { ...held, accountIds } : held))
			.filter((held) => held.accountIds.length > 0),
	};
}

export function threadWith(
	page: CommentThread,
	earlier: { comments: IssueComment[]; nextCursor?: string } | null,
	heard: IssueComment[]
): CommentThread {
	if (page.kind === "loading" || page.kind === "unavailable") return page;

	const first = page.kind === "ready" ? page.comments : [];
	const listed = new Set(first.map((comment) => comment.id));
	const comments = heard.reduce(placeComment, [
		...first,
		...(earlier?.comments ?? []).filter((comment) => !listed.has(comment.id)),
	]);

	if (comments.length === 0) return page;

	return {
		kind: "ready",
		comments,
		nextCursor: earlier ? earlier.nextCursor : page.kind === "ready" ? page.nextCursor : undefined,
	};
}

export function authorLabel(comment: IssueComment): string {
	return comment.authorName || "Someone who has left";
}

export function reacted(tally: CommentReactionTally, accountId: string): boolean {
	return tally.accountIds.includes(accountId);
}

export function unreachableLine(mentions: CommentMention[]): string {
	const names = mentions.map((mention) => mention.name);

	if (names.length === 0) return "";

	const listed =
		names.length === 1
			? names[0]
			: `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;

	return `${listed} cannot see this issue, so they were not notified.`;
}
