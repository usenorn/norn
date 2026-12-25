import { keys } from "#lib/api/keys.js";
import {
	kindsFor,
	listingFor,
	memberPageSize,
	removalFor,
	segmentFrom,
	type MemberListing,
	type MemberRemoval,
	type MemberSegment,
} from "#lib/workspace/members.js";
import { membersPreviewStates } from "./preview";
import type { PageServerLoad } from "./$types";

export type MembersData = {
	now: string;
	listing: MemberListing;
	query: string;
	segment: MemberSegment;
	removal: MemberRemoval;
};

export const load: PageServerLoad = async ({ depends, route, locals, url, params }): Promise<MembersData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	depends(keys.members(workspace.id));

	const query = url.searchParams.get("q") ?? "";
	const segment = segmentFrom(url.searchParams.get("kind"));
	const leaving = url.searchParams.get("remove");

	if (import.meta.env.DEV && membersPreviewStates[url.searchParams.get("state") ?? ""]) {
		return { now: scope.now, listing: { kind: "loading" }, query, segment, removal: { kind: "closed" } };
	}

	const [members, preflight] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/members", {
			params: {
				path: { workspaceId: workspace.id },
				query: { query: query || undefined, limit: memberPageSize, kind: kindsFor(segment) },
			},
		}),
		leaving
			? locals.api.GET("/workspaces/{workspaceId}/members/{accountId}/removal", {
					params: { path: { workspaceId: workspace.id, accountId: leaving } },
				})
			: null,
	]);

	return {
		now: scope.now,
		listing: listingFor(members.data, query),
		query,
		segment,
		removal:
			leaving && preflight
				? removalFor(leaving, preflight.data, preflight.response.status)
				: { kind: "closed" },
	};
};
