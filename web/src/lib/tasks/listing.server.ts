import { listed, type Listed } from "#lib/api/listed.js";
import {
	carriesDisplay,
	displayCookie,
	readDisplay,
	sortFor,
	surfaceDefaults,
	writeDisplay,
	type Display,
} from "#lib/issues/display.js";
import { facetCount, facetFilters, readFacets, type Facets } from "#lib/issues/facets.js";
import { allOf, issuePageSize, type IssueFilter, type IssueQueryBody } from "#lib/issues/filter.js";
import type { Issue } from "#lib/issues/issues.js";
import { calendarDate } from "#lib/time.js";
import type { ListingRequest } from "#lib/issues/listing.server.js";

const openCategories = ["not_started", "active"];

export type MyTasksPageData = {
	query: IssueQueryBody;
	rows: Listed<Issue>;
	facets: Facets;
	display: Display;
	today: string;
	assignee: string;
	assigneeId: string;
};

type TaskRequest = Pick<ListingRequest,
	"api" | "workspaceId" | "memberId" | "now" | "timezone" | "url" | "cookies" | "rememberDisplay"
> & { memberName: string };

export async function taskListing(request: TaskRequest): Promise<MyTasksPageData> {
	const { api, workspaceId, memberId, memberName, now, timezone, url, cookies } = request;
	const q = url.searchParams;
	const remembered = displayCookie("tasks", memberId, workspaceId);
	const chosen = carriesDisplay(q) ? q : new URLSearchParams(cookies.get(remembered) ?? "");

	const facets = readFacets(q);
	const display = readDisplay(chosen, surfaceDefaults.tasks);
	const today = calendarDate(now, timezone);

	if (request.rememberDisplay !== false && carriesDisplay(q)) {
		cookies.set(remembered, writeDisplay(display).toString(), {
			path: "/",
			httpOnly: true,
			sameSite: "lax",
			maxAge: 60 * 60 * 24 * 365,
		});
	}

	const mine: IssueFilter[] = [
		{ field: "assignee", op: "is", values: [memberId] },
		{ field: "stateCategory", op: "in", values: openCategories },
	];

	const query: IssueQueryBody = {
		filter: allOf(...mine, ...facetFilters(facets, today)),
		sort: sortFor(display.ordering),
		limit: issuePageSize,
	};

	const assigned = await api.POST("/workspaces/{workspaceId}/issues/query", {
		params: { path: { workspaceId } },
		body: query,
	});

	return {
		query,
		rows: listed(
			assigned.data && { data: { rows: assigned.data.issues, nextCursor: assigned.data.nextCursor } },
			facetCount(facets) > 0
		),
		facets,
		display,
		today,
		assignee: memberName,
		assigneeId: memberId,
	};
}
