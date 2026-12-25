<script lang="ts" module>
	export type Glyph =
		| "abandoned"
		| "active"
		| "activity"
		| "add"
		| "agents"
		| "api-key"
		| "archive"
		| "assignee"
		| "attach"
		| "blocks"
		| "board"
		| "branch"
		| "comment"
		| "complete"
		| "cycles"
		| "delegate"
		| "delete"
		| "due-date"
		| "duplicate"
		| "edit"
		| "estimate"
		| "export"
		| "filter"
		| "group"
		| "history"
		| "import"
		| "inbox"
		| "invite"
		| "issues"
		| "label"
		| "link"
		| "list"
		| "logs"
		| "mention"
		| "merge"
		| "milestone"
		| "more"
		| "move"
		| "my-issues"
		| "not-started"
		| "notifications"
		| "output"
		| "pause"
		| "permissions"
		| "pin"
		| "priority-high"
		| "priority-low"
		| "priority-medium"
		| "priority-urgent"
		| "private"
		| "projects"
		| "public"
		| "pull-request"
		| "reaction"
		| "related"
		| "reply"
		| "resolve"
		| "retry"
		| "review"
		| "roadmap"
		| "save"
		| "schedule"
		| "search"
		| "settings"
		| "sign-out"
		| "sort"
		| "start"
		| "stop"
		| "sub-issue"
		| "teams"
		| "terminal"
		| "timeline";
</script>

<script lang="ts">
	import sprite from "#lib/assets/chisel.svg?no-inline";
	import type { SVGAttributes } from "svelte/elements";

	let {
		name,
		"aria-label": label,
		...restProps
	}: SVGAttributes<SVGSVGElement> & { name: Glyph } = $props();
</script>

<svg
	width="16"
	height="16"
	viewBox="0 0 16 16"
	role={label ? "img" : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : true}
	{...restProps}
>
	<use href="{sprite}#{name}" width="16" height="16" />
</svg>
