import { describe, expect, it } from "vitest";
import { auditExportPath, auditFilters, auditFilterSearch, auditQuery, noAuditFilters } from "./audit";

const read = (query: string) => auditFilters(new URLSearchParams(query));

describe("audit filters", () => {
	it("survive a trip through the address", () => {
		const filters = {
			action: "token.minted",
			actor: "",
			resourceKind: "webhook",
			from: "2026-08-01",
			to: "2026-08-05",
		} as const;

		expect(read(auditFilterSearch(filters).slice(1))).toEqual(filters);
		expect(auditFilterSearch(noAuditFilters)).toBe("");
	});

	it("ignore an action or a day that does not exist", () => {
		expect(read("action=nothing.real&from=2026-13-45&to=yesterday")).toEqual(noAuditFilters);
	});

	it("include the whole of the last day, in the workspace's own time", () => {
		const { from, to } = auditQuery(
			{ ...noAuditFilters, from: "2026-08-05", to: "2026-08-05" },
			"Europe/Kyiv"
		);

		expect(Date.parse(from ?? "")).toBe(Date.parse("2026-08-04T21:00:00Z"));
		expect(Date.parse(to ?? "")).toBe(Date.parse("2026-08-05T21:00:00Z"));
	});

	it("reach the export unchanged", () => {
		expect(auditExportPath("w1", { ...noAuditFilters, action: "token.minted" }, "UTC")).toBe(
			"/v1/workspaces/w1/audit/export?action=token.minted"
		);
	});
});
