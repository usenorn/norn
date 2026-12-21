<script lang="ts">
	import IssueCardReference from "./issue-card-reference.svelte";
	import type { Snippet } from "svelte";
	import UnassignedAvatar from "#lib/components/norn/unassigned-avatar.svelte";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import PriorityIcon from "#lib/components/norn/priority-icon.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import LabelChips from "#lib/labels/label-chips.svelte";
	import { cn } from "#lib/utils.js";
	import { dueLabel, overdue } from "#lib/time.js";
	import { finished } from "#lib/team/states.js";
	import type { RowProperty } from "./display";
	import type { Issue } from "./issues";
	import { rovingControls } from "#lib/shortcuts/roving.js";
	import { touchDrag, type TouchDragHandlers } from "#lib/issues/touch-drag.js";

	let {
		issue,
		href,
		assignee = "",
		now = "",
		timezone = "UTC",
		selected = false,
		selecting = selected,
		cursor = false,
		pending = false,
		onselect,
		onarrive,
		shown = ["labels", "due"],
		priorityControl,
		stateControl,
		labelsControl,
		assigneeControl,
		draggable = false,
		dragging = false,
		ondragstart,
		ondragend,
		touchdrag,
		class: className,
	}: {
		issue: Issue;
		href: string;
		assignee?: string;
		now?: string;
		timezone?: string;
		selected?: boolean;
		selecting?: boolean;
		cursor?: boolean;
		pending?: boolean;
		onselect?: (extend: boolean) => void;
		onarrive?: () => void;
		shown?: RowProperty[];
		priorityControl?: Snippet<[Issue]>;
		stateControl?: Snippet<[Issue]>;
		labelsControl?: Snippet<[Issue, boolean]>;
		assigneeControl?: Snippet<[Issue]>;
		draggable?: boolean;
		dragging?: boolean;
		ondragstart?: (event: DragEvent) => void;
		ondragend?: (event: DragEvent) => void;
		touchdrag?: TouchDragHandlers;
		class?: string;
	} = $props();

	const labels = $derived(shown.includes("labels") ? issue.labels : []);
	const due = $derived(shown.includes("due") ? issue.dueOn : undefined);
	const done = $derived(finished(issue.state.category));
	const late = $derived(!done && overdue(due, now, timezone));
</script>

<div
	role="listitem"
	{@attach rovingControls(cursor)}
	{@attach touchDrag(draggable && !pending ? touchdrag : undefined)}
	onfocusin={onarrive}
	data-issue={issue.id}
	data-selected={selected}
	data-cursor={cursor}
	aria-current={cursor ? "true" : undefined}
	data-dragging={dragging}
	data-pending={pending}
	aria-busy={pending}
	draggable={draggable && !pending}
	{ondragstart}
	{ondragend}
	class={cn(
		"group/card relative flex flex-col pointer-coarse:select-none pointer-coarse:[-webkit-touch-callout:none] has-[[data-row-anchor]:focus-visible]:outline-2 has-[[data-row-anchor]:focus-visible]:outline-offset-2 has-[[data-row-anchor]:focus-visible]:outline-ring gap-1.5 rounded-lg border border-line-subtle bg-card px-3 py-2 motion-control hover:border-ink-400 cursor-row active:bg-paper-2 data-[dragging=true]:opacity-40 data-[pending=true]:opacity-60",
		draggable && !pending && "cursor-grab active:cursor-grabbing",
		className
	)}
>
	<div class="flex items-center gap-1.5">
		{#if stateControl}
			<span class="relative z-1 flex">{@render stateControl(issue)}</span>
		{:else}
			<StatusIcon category={issue.state.category} name={issue.state.name} />
		{/if}
		<IssueCardReference
			reference={issue.reference}
			{selected}
			{selecting}
			disabled={pending}
			{onselect}
		/>
		<span class="flex-1"></span>
		{#if priorityControl}
			<span class="relative z-1 flex">{@render priorityControl(issue)}</span>
		{:else}
			<PriorityIcon priority={issue.priority} class="size-icon-row" />
		{/if}
	</div>

	{#if pending}
		<span class="line-clamp-2 h-11 wrap-anywhere text-issue font-medium text-ink-900">{issue.title}</span>
	{:else}
		<a
			data-row-anchor
			{href}
			title={issue.title}
			draggable="false"
			onclick={(event) => {
				if (!onselect || !(event.metaKey || event.ctrlKey || event.shiftKey)) return;

				event.preventDefault();
				onselect(event.shiftKey);
			}}
			class="line-clamp-2 h-11 wrap-anywhere text-issue font-medium text-ink-900 outline-none after:absolute after:inset-0"
		>
			{issue.title}
		</a>
	{/if}

	<div class="flex min-h-5 items-center gap-1.5">
		<span class="relative z-1 flex min-w-0 items-center gap-1.5 overflow-hidden">
			{#if labelsControl}
				{@render labelsControl(issue, true)}
			{:else}
				<LabelChips {labels} place="card" />
			{/if}
		</span>
		<span class="min-w-1.5 flex-1"></span>
		{#if issue.cycleNumber}
			<span class="tabular-nums text-2xs whitespace-nowrap text-muted-foreground">
				Cycle {issue.cycleNumber}
			</span>
		{/if}
		{#if due}
			<span
				class="tabular-nums text-2xs whitespace-nowrap {late
					? 'text-priority-urgent'
					: 'text-muted-foreground'}"
			>
				{dueLabel(due, now, timezone, done)}
			</span>
		{/if}
		<span class="relative z-1 flex flex-none">
			{#if assigneeControl}
				{@render assigneeControl(issue)}
			{:else if assignee}
				<PersonAvatar
					accountId={issue.assigneeAccountId ?? ""}
					name={assignee}
					size="xs"
					title={assignee}
				/>
			{:else}
				<UnassignedAvatar />
			{/if}
		</span>
	</div>
</div>
