import { api } from "#lib/api/index.js";
import { retryLine } from "#lib/api/attempt.js";
import { asDocument, documentEmpty, documentText } from "#lib/editor/document.js";
import type { components } from "#lib/api/dashboard.gen.js";
import type { TemplateInput } from "./template-schema";

export type IssueTemplate = components["schemas"]["IssueTemplate"];
export type TemplateField = components["schemas"]["TemplateField"];

type SaveIssueTemplateRequest = components["schemas"]["SaveIssueTemplateRequest"];

export type TemplateList =
	| { kind: "loading" }
	| { kind: "empty" }
	| { kind: "ready"; templates: IssueTemplate[] }
	| { kind: "unavailable" };

export type TemplateFailure =
	| { kind: "name_used" }
	| { kind: "too_many" }
	| { kind: "forbidden" }
	| { kind: "unavailable" };

export const templateFields: { field: TemplateField; label: string }[] = [
	{ field: "assignee", label: "Assignee" },
	{ field: "project", label: "Project" },
	{ field: "cycle", label: "Cycle" },
	{ field: "estimate", label: "Estimate" },
	{ field: "dueOn", label: "Due date" },
	{ field: "labels", label: "Labels" },
	{ field: "priority", label: "Priority" },
];

export function templatesFor(templates: IssueTemplate[] | undefined): TemplateList {
	if (!templates) return { kind: "unavailable" };

	return templates.length === 0 ? { kind: "empty" } : { kind: "ready", templates };
}

export function templatesOf(list: TemplateList): IssueTemplate[] {
	return list.kind === "ready" ? list.templates : [];
}

export function templateFailureMessage(failure: TemplateFailure): string {
	switch (failure.kind) {
		case "name_used":
			return "A template with that name is already kept here. Choose another name.";
		case "too_many":
			return "This team keeps as many templates as it can. Remove one before adding another.";
		case "forbidden":
			return "You may not change this team's templates.";
		default:
			return retryLine;
	}
}

export function readTemplateFailure(problem: unknown): TemplateFailure {
	if (typeof problem !== "object" || problem === null) return { kind: "unavailable" };

	if ("code" in problem && problem.code === "template_name_taken") return { kind: "name_used" };
	if ("code" in problem && problem.code === "template_limit_reached") return { kind: "too_many" };
	if ("status" in problem && problem.status === 403) return { kind: "forbidden" };

	return { kind: "unavailable" };
}

export function templateRequest(
	teamId: string,
	input: TemplateInput,
	stored: IssueTemplate | null
): SaveIssueTemplateRequest {
	const body = asDocument(input.body);

	return {
		templateId: stored?.id,
		teamId,
		name: input.name,
		description: input.description || undefined,
		title: input.title || undefined,
		body: documentText(body) || undefined,
		bodyDoc: documentEmpty(body) ? undefined : body,
		requiredFields: input.requiredFields,
		stateId: stored?.stateId,
		projectId: stored?.projectId,
		assigneeId: stored?.assigneeId,
		labelIds: stored?.labelIds,
		priority: stored?.priority,
		estimate: stored?.estimate,
		position: stored?.position,
	};
}

export function withTemplate(list: TemplateList, saved: IssueTemplate): TemplateList {
	const held = templatesOf(list);

	return templatesFor(
		held.some((template) => template.id === saved.id)
			? held.map((template) => (template.id === saved.id ? saved : template))
			: [...held, saved]
	);
}

export function withoutTemplate(list: TemplateList, id: string): TemplateList {
	return templatesFor(templatesOf(list).filter((template) => template.id !== id));
}

export async function readTemplates(
	workspaceId: string,
	teamId?: string
): Promise<IssueTemplate[] | undefined> {
	try {
		const { data, error } = await api.GET("/workspaces/{workspaceId}/issue-templates", {
			params: { path: { workspaceId }, query: teamId ? { teamId } : {} },
		});

		return error || !data ? undefined : data.templates;
	} catch {
		return undefined;
	}
}
