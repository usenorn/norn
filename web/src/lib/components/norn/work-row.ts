import { tv } from "#lib/utils.js";

export function referenceColumns(issues: readonly { reference: string }[]) {
	return issues.reduce((width, issue) => Math.max(width, issue.reference.length), 5) + 1;
}

export const workRow = tv({
	slots: {
		root: "work-row cursor-row",
		reference: "work-reference font-mono",
		title: "work-title",
		properties: "work-properties row-properties",
		due: "w-28 shrink-0 text-right text-xs whitespace-nowrap tabular-nums",
	},
	variants: {
		interactive: {
			true: {
				root: "group/row work-touch relative",
				title: "work-title-link",
				properties: "relative z-1",
			},
		},
		draggable: { true: { root: "cursor-grab active:cursor-grabbing" } },
		finished: { true: { title: "text-muted-foreground" } },
		late: { true: { due: "inline-flex items-center justify-end gap-1.5 text-ink-700 before:size-1.5 before:shrink-0 before:rounded-full before:bg-priority-urgent" } },
	},
});
