import { attempt, type ApiResult } from "#lib/api/attempt.js";
import { api } from "#lib/api/index.js";
import { reportingFetch } from "#lib/api/reporting-fetch.js";
import type { components } from "#lib/api/dashboard.gen.js";
import {
	importFailure,
	type ImportFailure,
	type ImportFile,
	type ImportProblem,
	type ImportRun,
} from "./imports";

export type Step<T> = { ok: true; value: T } | { ok: false; failure: ImportFailure };

type SourceConfiguration = components["schemas"]["ConfigureImportRequest"];

const place = (workspaceId: string, importRunId: string) => ({
	params: { path: { workspaceId, importRunId } },
});

export async function step<T>(run: () => Promise<ApiResult<T>>): Promise<Step<T>> {
	const outcome = await attempt({ run });

	if (outcome.kind === "done") return { ok: true, value: outcome.value };

	return {
		ok: false,
		failure:
			outcome.kind === "refused"
				? importFailure(outcome.problem as ImportProblem)
				: { kind: "unavailable" },
	};
}

export function configure(workspaceId: string, runId: string, body: SourceConfiguration) {
	return step(() =>
		api.PUT("/workspaces/{workspaceId}/imports/{importRunId}/source", {
			...place(workspaceId, runId),
			body,
		})
	);
}

export function stage(workspaceId: string, runId: string) {
	return step(() =>
		api.POST("/workspaces/{workspaceId}/imports/{importRunId}/stage", place(workspaceId, runId))
	);
}

export function revert(workspaceId: string, runId: string) {
	return step(() =>
		api.POST("/workspaces/{workspaceId}/imports/{importRunId}/revert", place(workspaceId, runId))
	);
}

export function progressOf(workspaceId: string, runId: string): Promise<Step<ImportRun>> {
	return step(() =>
		api.GET("/workspaces/{workspaceId}/imports/{importRunId}", place(workspaceId, runId))
	);
}

export function uploadFile(
	workspaceId: string,
	runId: string,
	file: File,
	signal: AbortSignal,
	onprogress: (share: number) => void
): Promise<Step<ImportFile>> {
	return step(() =>
		api.POST("/workspaces/{workspaceId}/imports/{importRunId}/file", {
			...place(workspaceId, runId),
			body: { file: file.name },
			bodySerializer: () => {
				const form = new FormData();

				form.append("file", file);

				return form;
			},
			signal,
			fetch: reportingFetch(onprogress),
		})
	);
}
