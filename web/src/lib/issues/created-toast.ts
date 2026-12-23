import { copyText } from "#lib/clipboard.js";
import { documentExcerpt } from "#lib/editor/document.js";
import { showFailure, showSuccess } from "#lib/toast/toasts.js";
import type { CreationOutcome } from "./creating";
import type { DescribedIssue } from "./issues";
import type { NewIssuePrefill } from "./new-issue-schema";

const excerptLength = 140;
const lingerFor = 8000;

export function announceCreated(issue: DescribedIssue, href: string, origin: string) {
	return showSuccess(`Created ${issue.reference}`, {
		href,
		detail: documentExcerpt(issue.descriptionDoc, excerptLength) || undefined,
		action: "Copy link",
		duration: lingerFor,
		onaction: () => void copyText(`${origin}${href}`, `Copied a link to ${issue.reference}`),
	});
}

export function answerRefusal(
	outcome: Extract<CreationOutcome, { kind: "refused" }>,
	reopen: (input: NewIssuePrefill) => void
) {
	if (outcome.input) reopen(outcome.input);
	else if (outcome.kept) showFailure(outcome.failure, { detail: "It is kept in your drafts." });
}
