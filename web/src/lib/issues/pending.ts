import type { components } from "#lib/api/dashboard.gen.js";
import type { WorkflowState } from "#lib/team/states.js";
import type { Issue } from "./issues";

export type PendingEdit = { issueId: string; fields: Partial<Issue> };

export function perIssue(edits: PendingEdit[]): PendingEdit[] {
	const merged = new Map<string, Partial<Issue>>();

	for (const edit of edits) {
		merged.set(edit.issueId, { ...merged.get(edit.issueId), ...edit.fields });
	}

	return [...merged].map(([issueId, fields]) => ({ issueId, fields }));
}

export function lastPerIssue<T extends { issueId: string }>(moves: T[]): T[] {
	const last = new Map<string, T>();

	for (const move of moves) {
		last.delete(move.issueId);
		last.set(move.issueId, move);
	}

	return [...last.values()];
}

export function edited(issue: Issue, edits: PendingEdit[]): Issue {
	const held = edits.find((edit) => edit.issueId === issue.id);

	return held ? { ...issue, ...held.fields } : issue;
}

export function bulkFields(
	change: components["schemas"]["BulkChange"],
	states: WorkflowState[],
	assigneeName?: string
): Partial<Issue> | null {
	const fields: Partial<Issue> = {};
	const state = states.find((candidate) => candidate.id === change.stateId);

	if (state) fields.state = state;
	if (change.priority) fields.priority = change.priority;
	if (change.assigneeId) {
		fields.assigneeAccountId = change.assigneeId;
		fields.assigneeName = assigneeName;
	}
	if (change.clearAssignee) {
		fields.assigneeAccountId = undefined;
		fields.assigneeName = undefined;
	}

	return Object.keys(fields).length > 0 ? fields : null;
}
