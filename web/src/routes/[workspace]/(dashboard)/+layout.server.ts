import { keys } from "#lib/api/keys.js";
import { waitingTotal } from "#lib/triage/triage.js";
import type { LayoutServerLoad } from "./$types";

export const load: LayoutServerLoad = async ({ depends, locals, params, url }) => {
	const scope = locals.scope({ params, url });

	const { workspace } = await scope.reach();

	depends(keys.triage(workspace.id));
	depends(keys.inbox(workspace.id));

	const path = { workspaceId: workspace.id };

	const [triage, inbox] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/triage", { params: { path, query: { limit: 1 } } }),
		locals.api.GET("/workspaces/{workspaceId}/notifications/unread-count", { params: { path } }),
	]);

	return { counts: { waiting: waitingTotal(triage.data), unread: inbox.data?.unread ?? 0 } };
};
