import { retryLine, unknownLine, type Outcome } from "#lib/api/attempt.js";
import type { components } from "#lib/api/dashboard.gen.js";

export type AcceptanceCriterion = components["schemas"]["AcceptanceCriterion"];
export type CriterionEvidence = components["schemas"]["CriterionEvidence"];
export type EvidenceKind = components["schemas"]["EvidenceKind"];

export type CriteriaPanel =
	| { kind: "empty" }
	| { kind: "ready"; criteria: AcceptanceCriterion[] }
	| { kind: "unavailable" };

export const evidenceKinds: { kind: EvidenceKind; label: string; hint: string }[] = [
	{ kind: "test", label: "A test", hint: "Where the run can be read" },
	{ kind: "screenshot", label: "A screenshot", hint: "Where the picture is" },
	{ kind: "pull_request", label: "A pull request", hint: "Where the change is" },
	{ kind: "person", label: "Somebody checked it", hint: "Who checked, and what they did" },
];

export const evidenceLabels: Record<EvidenceKind, string> = {
	test: "Test",
	screenshot: "Screenshot",
	pull_request: "Pull request",
	person: "Checked by hand",
};

export function needsAddress(kind: EvidenceKind): boolean {
	return kind !== "person";
}

export function provenLine(criteria: AcceptanceCriterion[]): string {
	const proven = criteria.filter((criterion) => criterion.proven).length;

	if (criteria.length === 0) return "";

	return `${proven} of ${criteria.length} proven`;
}

export type EvidenceRefusal = { line: string; field?: "label" | "url" };

export function readEvidenceRefusal(outcome: Outcome<unknown>): EvidenceRefusal | null {
	if (outcome.kind === "done") return null;
	if (outcome.kind === "unknown") return { line: unknownLine };

	const problem = (outcome.problem ?? {}) as { errors?: { field?: string }[] };
	const refused = (problem.errors ?? []).map((entry) => entry.field);

	if (refused.includes("label")) return { field: "label", line: "Norn would not take that wording." };
	if (refused.includes("url")) return { field: "url", line: "Norn would not take that link." };
	if (outcome.status === 403) return { line: "You may not change the evidence on this issue." };
	if (outcome.status === 404) {
		return { line: "That criterion is no longer in the description. Reload to see what it says now." };
	}

	return { line: `The evidence was not saved. ${retryLine}` };
}

export function withEvidence(panel: CriteriaPanel, filed: CriterionEvidence): CriteriaPanel {
	return acrossEvidence(panel, (criterion) =>
		criterion.id === filed.criterionId
			? [...criterion.evidence.filter((held) => held.id !== filed.id), filed]
			: criterion.evidence
	);
}

export function withoutEvidence(panel: CriteriaPanel, evidenceId: string): CriteriaPanel {
	return acrossEvidence(panel, (criterion) =>
		criterion.evidence.filter((held) => held.id !== evidenceId)
	);
}

function acrossEvidence(
	panel: CriteriaPanel,
	evidenceOf: (criterion: AcceptanceCriterion) => CriterionEvidence[]
): CriteriaPanel {
	if (panel.kind !== "ready") return panel;

	return {
		kind: "ready",
		criteria: panel.criteria.map((criterion) => {
			const evidence = evidenceOf(criterion);

			return { ...criterion, evidence, proven: evidence.some((held) => !held.stale) };
		}),
	};
}
