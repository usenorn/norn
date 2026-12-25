import { keys } from "#lib/api/keys.js";
import { readDiff } from "#lib/executions/diff.server.js";
import { askedRevision, type RepositoryDiff } from "#lib/executions/review.js";
import { reviewPreviewStates } from "./preview";
import type { LayoutServerLoad } from "./$types";

export type ReviewDiffs = { diffs: Record<string, RepositoryDiff> };

export const load: LayoutServerLoad = async ({ depends, locals, params, url }): Promise<ReviewDiffs> => {
	const scope = locals.scope({ params, url });

	depends(keys.executionDiffs(params.executionId));

	const { workspace } = await scope.reach();

	if (import.meta.env.DEV && reviewPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { diffs: {} };
	}

	const review = await locals.api.GET("/workspaces/{workspaceId}/executions/{executionId}/review", {
		params: {
			path: { workspaceId: workspace.id, executionId: params.executionId },
			query: { revision: askedRevision(url.searchParams.get("revision")) },
		},
	});

	const kept = (review.data?.repositories ?? []).flatMap(({ diffArtifactId }) => diffArtifactId ?? []);

	return {
		diffs: Object.fromEntries(
			await Promise.all(
				kept.map(
					async (artifactId) =>
						[
							artifactId,
							await readDiff(locals.api, workspace.id, params.executionId, artifactId),
						] as const
				)
			)
		),
	};
};
