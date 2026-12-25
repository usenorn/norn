<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import UnassignedAvatar from "./unassigned-avatar.svelte";
	import PersonAvatar from "./person-avatar.svelte";
	import PriorityIcon from "./priority-icon.svelte";
	import StatusIcon from "./status-icon.svelte";
	import ProgressBar from "./progress-bar.svelte";
	import LabelChips from "#lib/labels/label-chips.svelte";
	import RowLabels from "#lib/labels/row-labels.svelte";
	import RowTrigger from "#lib/issues/row-trigger.svelte";
	import type { RowEdit } from "#lib/issues/row-editing.js";
	import RowSummary from "./row-summary.svelte";
	import { workRow } from "./work-row.js";
	import { dueLabel, overdue } from "#lib/time.js";
	import { finished } from "#lib/team/states.js";
	import { totalIssues } from "#lib/issues/board.js";
	import type { RowProperty } from "#lib/issues/display.js";
	import type { Issue } from "#lib/issues/issues.js";
	import { rovingControls } from "#lib/shortcuts/roving.js";
	import { touchDrag, type TouchDragHandlers } from "#lib/issues/touch-drag.js";

	let {
		issue,
		nested = false,
		showCycle = true,
		href,
		assignee = "",
		now = "",
		timezone = "UTC",
		cursor = false,
		selected = false,
		pending = false,
		onselect,
		onarrive,
		shown = ["labels", "due"],
		onedit,
		draggable = false,
		dragging = false,
		ondragstart,
		ondragend,
		touchdrag,
		class: className,
	}: {
		issue: Issue;
		nested?: boolean;
		showCycle?: boolean;
		href: string;
		assignee?: string;
		now?: string;
		timezone?: string;
		cursor?: boolean;
		selected?: boolean;
		pending?: boolean;
		onselect?: (extend: boolean) => void;
		onarrive?: () => void;
		shown?: RowProperty[];
		onedit?: RowEdit;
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
	const children = $derived(issue.childProgress);
	const hasChildren = $derived(children ? totalIssues(children) > 0 : false);

	const dueLine = $derived(due ? dueLabel(due, now, timezone, done) : "");
	const firstName = $derived(assignee.split(" ")[0] ?? "");
	const styles = $derived(workRow({ interactive: true, draggable: draggable && !pending, finished: done, late }));
</script>

{#snippet person()}
	{#if assignee}
		<PersonAvatar
			accountId={issue.assigneeAccountId ?? ""}
			name={assignee}
			size="xs"
			title={assignee}
		/>
	{:else}
		<UnassignedAvatar />
	{/if}
{/snippet}

<div
	role={nested ? undefined : "listitem"}
	{@attach rovingControls(cursor)}
	{@attach touchDrag(draggable && !pending ? touchdrag : undefined)}
	onfocusin={onarrive}
	data-issue={issue.id}
	data-cursor={cursor}
	aria-current={cursor ? "true" : undefined}
	data-selected={selected}
	data-dragging={dragging}
	data-pending={pending}
	aria-busy={pending}
	draggable={draggable && !pending}
	{ondragstart}
	{ondragend}
	class={styles.root({ class: className })}
>
	{#if onselect}
		<Checkbox
			checked={selected}
			aria-label="Select {issue.reference}"
			disabled={pending}
			onclick={(event) => {
				event.preventDefault();
				onselect(event.shiftKey);
			}}
			class="relative z-1 -mr-0.5 hidden sm:flex opacity-0 group-hover/row:opacity-100 focus-visible:opacity-100 data-checked:opacity-100"
		/>
	{/if}

	{#if onedit}
		<span class="relative z-1 order-last flex flex-none sm:order-none">
			<RowTrigger property="priority" reference={issue.reference} disabled={pending} {onedit}>
				<PriorityIcon priority={issue.priority} class="size-icon-row" />
			</RowTrigger>
		</span>
	{:else}
		<PriorityIcon priority={issue.priority} class="size-icon-row order-last sm:order-none" />
	{/if}

	<span class={styles.reference()} data-strong={cursor || selected}>
		{issue.reference}
	</span>

	{#if onedit}
		<span class="relative z-1 order-first flex flex-none sm:order-none">
			<RowTrigger property="state" reference={issue.reference} disabled={pending} {onedit}>
				<StatusIcon category={issue.state.category} name={issue.state.name} />
			</RowTrigger>
		</span>
	{:else}
		<span class="order-first flex flex-none sm:order-none">
			<StatusIcon category={issue.state.category} name={issue.state.name} />
		</span>
	{/if}

	<RowSummary reference={issue.reference} due={dueLine} {late} assignee={firstName}>
		{#if pending}
			<span class={styles.title({ interactive: false })}>
				{issue.title}
			</span>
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
				class={styles.title()}
			>
				{issue.title}
			</a>
		{/if}
	</RowSummary>
	<span class={styles.properties()}>
		{#if issue.blocked}
			<Chisel name="link" class="size-icon-row shrink-0 text-priority-urgent" aria-label="Blocked" />
		{/if}
		{#if hasChildren && children}
			<ProgressBar progress={children} label={false} class="hidden md:inline-flex" />
		{/if}
		{#if onedit}
			<RowTrigger property="labels" reference={issue.reference} disabled={pending} {onedit}>
				<RowLabels {labels} place="row" />
			</RowTrigger>
		{:else}
			<LabelChips {labels} place="row" />
		{/if}
		{#if issue.estimate}
			<span class="hidden tabular-nums text-2xs text-muted-foreground sm:inline">
				{issue.estimate}
			</span>
		{/if}
		{#if showCycle && issue.cycleNumber}
			<span class="hidden tabular-nums text-2xs whitespace-nowrap text-muted-foreground lg:inline">
				Cycle {issue.cycleNumber}
			</span>
		{/if}
		{#if shown.includes("due")}
			<span class={styles.due()}>{dueLine}</span>
		{/if}
		{#if onedit}
			<RowTrigger property="assignee" reference={issue.reference} disabled={pending} {onedit}>
				{@render person()}
			</RowTrigger>
		{:else}
			{@render person()}
		{/if}
	</span>
</div>
