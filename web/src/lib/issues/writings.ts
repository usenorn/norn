import { browser } from "$app/env";
import { api } from "#lib/api/index.js";
import { IssueWriting, type SendIssue, type WritingTarget } from "./issue-writing.svelte.js";

const patchIssue: SendIssue = ({ workspaceId, issueId }, body, keepalive) =>
	api.PATCH("/workspaces/{workspaceId}/issues/{issueId}", {
		params: { path: { workspaceId, issueId } },
		body,
		keepalive,
	});

const held = new Map<string, IssueWriting>();
let guarding = false;

function guard() {
	if (guarding) return;

	guarding = true;

	window.addEventListener("beforeunload", (event) => {
		const writings = [...held.values()];

		if (writings.some((writing) => writing.atRisk)) event.preventDefault();

		writings.forEach((writing) => writing.flushWhileHiding());
	});

	document.addEventListener("visibilitychange", () => {
		if (document.visibilityState !== "hidden") return;

		for (const writing of held.values()) writing.flushWhileHiding();
	});
}

export function writingFor(target: WritingTarget): IssueWriting {
	if (!browser) return new IssueWriting(target, patchIssue);

	guard();

	const key = `${target.accountId}/${target.issueId}`;

	for (const [name, writing] of held) {
		if (name !== key && !writing.attended && !writing.lasting) held.delete(name);
	}

	const writing = held.get(key) ?? new IssueWriting(target, patchIssue);

	held.set(key, writing);

	return writing;
}
