import { api } from "#lib/api/index.js";
import {
	asDocument,
	documentEmpty,
	documentText,
	emptyDocument,
	type Document,
} from "#lib/editor/document.js";
import { outlivesPage } from "#lib/editor/keepalive.js";
import type { components } from "#lib/api/dashboard.gen.js";

export type IssueDraft = components["schemas"]["IssueDraft"];

export type DraftFields = {
	draftId?: string;
	teamId?: string;
	title: string;
	description: Document;
	stateId?: string;
	projectId?: string;
	cycleId?: string;
	assigneeId?: string;
	parentIssueId?: string;
	labelIds?: string[];
	attachmentIds?: string[];
	priority?: IssueDraft["priority"];
	estimate?: number;
	dueOn?: string;
};

export function worthKeeping(fields: DraftFields): boolean {
	return fields.title.trim() !== "" || !documentEmpty(fields.description);
}

export async function keepDraft(
	workspaceId: string,
	fields: DraftFields,
	hiding = false
): Promise<IssueDraft | null> {
	try {
		const { data, error } = await api.PUT("/workspaces/{workspaceId}/issue-drafts", {
			params: { path: { workspaceId } },
			keepalive: hiding && outlivesPage(fields),
			body: {
				draftId: fields.draftId,
				teamId: fields.teamId || undefined,
				title: fields.title,
				description: documentText(fields.description),
				descriptionDoc: documentEmpty(fields.description) ? undefined : fields.description,
				stateId: fields.stateId || undefined,
				projectId: fields.projectId || undefined,
				cycleId: fields.cycleId || undefined,
				assigneeId: fields.assigneeId || undefined,
				parentIssueId: fields.parentIssueId || undefined,
				labelIds: fields.labelIds?.length ? fields.labelIds : undefined,
				attachmentIds: fields.attachmentIds?.length ? fields.attachmentIds : undefined,
				priority: fields.priority,
				estimate: fields.estimate && fields.estimate > 0 ? fields.estimate : undefined,
				dueOn: fields.dueOn || undefined,
			},
		});

		return error ? null : (data ?? null);
	} catch {
		return null;
	}
}

export function draftFields(draft: IssueDraft): Omit<DraftFields, "draftId"> {
	return {
		teamId: draft.teamId,
		title: draft.title,
		description: asDocument(draft.descriptionDoc ?? emptyDocument),
		stateId: draft.stateId,
		projectId: draft.projectId,
		cycleId: draft.cycleId,
		assigneeId: draft.assigneeId,
		parentIssueId: draft.parentIssueId,
		labelIds: draft.labelIds,
		attachmentIds: draft.attachmentIds,
		priority: draft.priority,
		estimate: draft.estimate,
		dueOn: draft.dueOn,
	};
}

export async function readDrafts(workspaceId: string): Promise<IssueDraft[] | null> {
	try {
		const { data, error } = await api.GET("/workspaces/{workspaceId}/issue-drafts", {
			params: { path: { workspaceId } },
		});

		return error || !data ? null : data.drafts;
	} catch {
		return null;
	}
}

export async function dropDraft(workspaceId: string, draftId: string): Promise<boolean> {
	try {
		const { error } = await api.DELETE("/workspaces/{workspaceId}/issue-drafts/{draftId}", {
			params: { path: { workspaceId, draftId } },
		});

		return !error;
	} catch {
		return false;
	}
}

export function draftLabel(draft: IssueDraft): string {
	const title = draft.title.trim();

	if (title !== "") return title;

	const words = draft.description.trim().split(/\s+/).slice(0, 8).join(" ");

	return words === "" ? "An untitled draft" : words;
}
