import { tv } from "#lib/utils.js";

export function referenceColumns(issues: readonly { reference: string }[]) {
	return issues.reduce((width, issue) => Math.max(width, issue.reference.length), 5) + 1;
}

export const workRow = tv({
	slots: {
		root: "flex min-h-14 items-center gap-3 rounded-row bg-card px-4 py-1.5 motion-row cursor-row hover:bg-accent data-[dragging=true]:opacity-40 data-[pending=true]:opacity-60 sm:h-row sm:min-h-0 sm:gap-2 sm:px-row-x sm:py-0",
		reference: "hidden w-[var(--reference-width,9ch)] flex-none whitespace-nowrap font-mono text-sm tabular-nums text-muted-foreground data-[strong=true]:text-foreground sm:block",
		title: "block truncate text-issue font-normal text-foreground",
		properties: "row-properties hidden min-w-0 max-w-[55%] items-center justify-end gap-2 text-xs text-muted-foreground sm:flex",
		due: "w-28 shrink-0 text-right text-xs whitespace-nowrap tabular-nums",
	},
	variants: {
		interactive: {
			true: {
				root: "group/row relative pointer-coarse:select-none pointer-coarse:[-webkit-touch-callout:none] has-[[data-row-anchor]:focus-visible]:outline-2 has-[[data-row-anchor]:focus-visible]:-outline-offset-2 has-[[data-row-anchor]:focus-visible]:outline-ring",
				title: "outline-none after:absolute after:inset-0",
				properties: "relative z-1",
			},
		},
		draggable: { true: { root: "cursor-grab active:cursor-grabbing" } },
		finished: { true: { title: "text-muted-foreground" } },
		late: { true: { due: "inline-flex items-center justify-end gap-1.5 text-ink-700 before:size-1.5 before:shrink-0 before:rounded-full before:bg-priority-urgent" } },
	},
});
