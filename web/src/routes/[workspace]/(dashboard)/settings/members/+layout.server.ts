import type { WorkspaceAPIToken } from "#lib/account/tokens.js";
import { keys } from "#lib/api/keys.js";
import type { LayoutServerLoad } from "./$types";

export type MemberAccess = { linked: string[]; tokens: WorkspaceAPIToken[] | null };

export const load: LayoutServerLoad = async ({ depends, locals, params, url }): Promise<MemberAccess> => {
	const scope = locals.scope({ params, url });

	const { workspace } = await scope.reach();
	const path = { workspaceId: workspace.id };

	depends(keys.memberAccess(workspace.id));

	const [identities, tokens] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/sso/identities", { params: { path } }),
		locals.api.GET("/workspaces/{workspaceId}/tokens", { params: { path } }),
	]);

	return {
		linked: (identities.data ?? []).map((identity) => identity.accountId),
		tokens: tokens.error ? null : (tokens.data ?? []),
	};
};
