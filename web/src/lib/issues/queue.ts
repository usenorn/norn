import type { MyTasksPageData } from "#lib/tasks/listing.server.js";
import type { IssuesListingData } from "./listing.js";

export type IssueQueue =
	| { kind: "tasks"; listing: MyTasksPageData }
	| { kind: "issues"; listing: IssuesListingData; basePath: string };

let handed: { from: string; queue: IssueQueue } | null = null;

export function handOver(from: string, queue: IssueQueue) {
	handed = { from, queue };
}

export function handedOver(from: string): IssueQueue | null {
	return handed?.from === from ? handed.queue : null;
}
