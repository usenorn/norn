import { describe, expect, it } from "vitest";
import {
	readEvidenceRefusal,
	withEvidence,
	withoutEvidence,
	type CriteriaPanel,
	type CriterionEvidence,
} from "./criteria.js";
import { evidenceSchema } from "./evidence-schema.js";

const panel: CriteriaPanel = {
	kind: "ready",
	criteria: [
		{ id: "a", text: "Exports", checked: false, proven: false, evidence: [] },
		{ id: "b", text: "Imports", checked: false, proven: false, evidence: [] },
	],
};

function evidence(id: string, stale = false): CriterionEvidence {
	return { id, criterionId: "a", kind: "test", label: id, stale, recordedAt: "2026-01-01T00:00:00Z" };
}

function proven(held: CriteriaPanel): boolean[] {
	return held.kind === "ready" ? held.criteria.map((criterion) => criterion.proven) : [];
}

describe("evidence against a criterion", () => {
	it("proves only the criterion it was filed on, and unproves it when taken back", () => {
		const filed = withEvidence(panel, evidence("one"));

		expect(proven(filed)).toEqual([true, false]);
		expect(proven(withoutEvidence(filed, "one"))).toEqual([false, false]);
	});

	it("does not prove a criterion that has since been reworded", () => {
		expect(proven(withEvidence(panel, evidence("old", true)))).toEqual([false, false]);
	});

	it("puts a refusal beside the field it is about", () => {
		const outcome = { kind: "refused" as const, status: 422, problem: { errors: [{ field: "url" }] } };

		expect(readEvidenceRefusal(outcome)?.field).toBe("url");
	});

	it("needs a web link for everything but a person", () => {
		const asked = (kind: string, url: string) =>
			evidenceSchema.safeParse({ kind, label: "Seen", url }).success;

		expect(asked("person", "")).toBe(true);
		expect(asked("test", "")).toBe(false);
		expect(asked("test", "javascript:alert(1)")).toBe(false);
		expect(asked("test", "https://ci.example/1")).toBe(true);
	});
});
