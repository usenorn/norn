import { error } from "@sveltejs/kit";
import { getRequestEvent, query } from "$app/server";
import { z } from "zod";

const deliveryAsked = z.object({
	workspaceId: z.uuid(),
	webhookId: z.uuid(),
	deliveryId: z.uuid(),
});

export const deliveryDetail = query(deliveryAsked, async (path) => {
	const { data, response } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/webhooks/{webhookId}/deliveries/{deliveryId}",
		{ params: { path } }
	);

	if (!data) error(response.status, "The delivery could not be read.");

	return data;
});
