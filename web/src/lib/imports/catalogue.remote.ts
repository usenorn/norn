import { getRequestEvent, query } from "$app/server";
import { z } from "zod";
import type { CatalogueAnswer } from "./imports";

const catalogueAsked = z.object({
	workspaceId: z.uuid(),
	importRunId: z.uuid(),
	configuredAt: z.string().max(64),
});

function resumesAt(response: Response): string | undefined {
	const seconds = Number(response.headers.get("retry-after"));

	if (!Number.isFinite(seconds) || seconds <= 0) return undefined;

	return new Date(Date.now() + seconds * 1000).toISOString();
}

export const sourceCatalogue = query(
	catalogueAsked,
	async ({ workspaceId, importRunId }): Promise<CatalogueAnswer> => {
		const { data, error, response } = await getRequestEvent().locals.api.GET(
			"/workspaces/{workspaceId}/imports/{importRunId}/catalogue",
			{ params: { path: { workspaceId, importRunId } } }
		);

		if (data) return { kind: "catalogue", catalogue: data };

		switch (response.status) {
			case 429:
				return { kind: "rate_limited", resumesAt: resumesAt(response) };
			case 502:
				return {
					kind: "source_refused",
					reason: error && "reason" in error ? error.reason : undefined,
				};
			case 503:
				return { kind: "encryption_unavailable" };
			case 403:
				return { kind: "forbidden" };
			default:
				return { kind: "unavailable" };
		}
	}
);
