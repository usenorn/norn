import { mergeTimeline, timelinePreviewSize, type ExecutionEvent } from "./executions.js";

export type FurtherTimeline = { events: ExecutionEvent[]; more: boolean };

export type TimelineView = {
	read: ExecutionEvent[];
	newest: ExecutionEvent[];
	more: boolean;
	cursor: number | undefined;
};

export function timelineView(
	loaded: ExecutionEvent[],
	further: FurtherTimeline | null,
	pushed: ExecutionEvent[]
): TimelineView {
	const reached = mergeTimeline(loaded, further?.events ?? []);
	const more = further ? further.more : loaded.length >= timelinePreviewSize;
	const cursor = reached.at(-1)?.sequence;

	if (!more) return { read: mergeTimeline(reached, pushed), newest: [], more, cursor };

	const newest = mergeTimeline([], pushed).filter((event) => event.sequence > (cursor ?? 0));

	return { read: reached, newest, more, cursor };
}
