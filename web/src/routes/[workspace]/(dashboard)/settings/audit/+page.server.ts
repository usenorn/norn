import {
	auditFilters,
	auditPage,
	auditQuery,
	type AuditFilters,
	type AuditRecord,
} from "#lib/audit/audit.js";
import { keys } from "#lib/api/keys.js";
import type { PageServerLoad } from "./$types";

export type AuditPageData = {
	record: AuditRecord;
	filters: AuditFilters;
};

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	url,
	params,
}): Promise<AuditPageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const filters = auditFilters(url.searchParams);
	const { workspace } = await scope.reach();
	const { data, error, response } = await locals.api.GET("/workspaces/{workspaceId}/audit", {
		params: {
			path: { workspaceId: workspace.id },
			query: { ...auditQuery(filters, workspace.timezone), limit: auditPage },
		},
	});

	if (data) {
		const { events, nextCursor, retentionDays } = data;

		return {
			filters,
			record:
				events.length === 0
					? { kind: "empty", retentionDays }
					: { kind: "ready", events, nextCursor, retentionDays },
		};
	}

	if (response.status === 403) return { filters, record: { kind: "forbidden" } };

	return {
		filters,
		record: { kind: error && "code" in error && error.code === "audit_unlicensed" ? "unlicensed" : "unavailable" },
	};
};
