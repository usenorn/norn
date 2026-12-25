import { api } from "#lib/api/index.js";
import { attempt, unknownLine } from "#lib/api/attempt.js";
import type { components } from "#lib/api/dashboard.gen.js";
import { Watch } from "#lib/api/watch.svelte.js";
import { failures, outcomeLabel, settled, type BulkActionResult } from "#lib/issues/bulk.js";
import { issueFailureMessage, readIssueFailure } from "#lib/issues/issues.js";

export type BulkChange = components["schemas"]["BulkChange"];

export type ChangeOutcome =
	| { kind: "applied" }
	| { kind: "refused"; detail: string; unchanged: string[] };

const lostTrackLine =
	"It is still running, but we lost track of it. Reload in a moment to see what changed.";

function finished(workspaceId: string, started: BulkActionResult): Promise<BulkActionResult | null> {
	return new Promise((resolve) => {
		const watch = new Watch<BulkActionResult>({
			read: (bulkActionId) =>
				api.GET("/workspaces/{workspaceId}/bulk-actions/{bulkActionId}", {
					params: { path: { workspaceId, bulkActionId } },
				}),
			settled: (result) => settled(result.status),
			identify: (result) => result.id,
			onended: resolve,
		});

		watch.start(started.id, started);
	});
}

export async function applyChange(
	workspaceId: string,
	issueIds: string[],
	change: BulkChange,
	onqueued: () => void = () => {}
): Promise<ChangeOutcome> {
	const outcome = await attempt({
		run: () =>
			api.POST("/workspaces/{workspaceId}/issues/bulk", {
				params: { path: { workspaceId } },
				body: { change, issueIds },
			}),
	});

	if (outcome.kind === "unknown") return { kind: "refused", detail: unknownLine, unchanged: issueIds };

	if (outcome.kind === "refused") {
		return {
			kind: "refused",
			detail: issueFailureMessage(readIssueFailure(outcome.problem)),
			unchanged: issueIds,
		};
	}

	let result: BulkActionResult | null = outcome.value;

	if (!settled(result.status)) {
		onqueued();
		result = await finished(workspaceId, result);
	}

	if (!result) return { kind: "refused", detail: lostTrackLine, unchanged: [] };

	const failed = failures(result);

	if (failed.length === 0) return { kind: "applied" };

	return {
		kind: "refused",
		detail: failed
			.map((entry) => `${entry.reference} · ${outcomeLabel(entry.outcome)}`)
			.join(". "),
		unchanged: failed.map((entry) => entry.issueId),
	};
}
