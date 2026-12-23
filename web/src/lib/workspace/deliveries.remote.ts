import { error } from "@sveltejs/kit";
import { getRequestEvent, query } from "$app/server";
import { z } from "zod";

const deliveriesAsked = z.object({ workspaceId: z.uuid() });

export const invitationDeliveries = query(deliveriesAsked, async (path) => {
	const { data, response } = await getRequestEvent().locals.api.GET(
		"/workspaces/{workspaceId}/invitations",
		{ params: { path } }
	);

	if (!data) error(response.status, "The invitations could not be read.");

	return data.map(({ id, delivery }) => ({ id, delivery }));
});
