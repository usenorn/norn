import { getRequestEvent, query } from "$app/server";
import { z } from "zod";
import { aiProviderFailure, type AiProviderModels } from "./ai-provider";

export const providerModels = query(z.uuid(), async (workspaceId): Promise<AiProviderModels> => {
	const { data, error } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/ai-provider/models",
		{ params: { path: { workspaceId } } }
	);

	if (error) return { kind: "failed", failure: aiProviderFailure(error) };

	return data
		? { kind: "listed", models: data.models, embeddingModels: data.embeddingModels }
		: { kind: "failed", failure: { kind: "unavailable" } };
});
