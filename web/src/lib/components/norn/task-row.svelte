<script lang="ts">
	import UnassignedAvatar from "./unassigned-avatar.svelte";
	import PersonAvatar from "./person-avatar.svelte";
	import PriorityIcon from "./priority-icon.svelte";
	import StatusIcon from "./status-icon.svelte";
	import LabelChips from "#lib/labels/label-chips.svelte";
	import RowSummary from "./row-summary.svelte";
	import { workRow } from "./work-row.js";
	import { dueLabel, overdue } from "#lib/time.js";
	import { finished } from "#lib/team/states.js";
	import type { RowProperty } from "#lib/issues/display.js";
	import type { Task } from "#lib/tasks/types.js";

	let {
		task,
		href,
		cursor = false,
		selected = false,
		draggable = false,
		dragging = false,
		ondragstart,
		ondragend,
		shown: showing = ["labels", "due"],
		now = "",
		timezone = "UTC",
		showAssignee = true,
		class: className,
	}: {
		task: Task;
		href: string;
		cursor?: boolean;
		selected?: boolean;
		draggable?: boolean;
		dragging?: boolean;
		ondragstart?: (event: DragEvent) => void;
		ondragend?: (event: DragEvent) => void;
		shown?: readonly RowProperty[];
		now?: string;
		timezone?: string;
		showAssignee?: boolean;
		class?: string;
	} = $props();

	const labels = $derived(showing.includes("labels") ? task.labels : []);
	const settled = $derived(finished(task.state.category));
	const due = $derived(showing.includes("due") && task.dueOn ? task.dueOn : undefined);
	const late = $derived(!settled && overdue(due, now, timezone));
	const dueLine = $derived(due ? dueLabel(due, now, timezone, settled) : "");
	const firstName = $derived(showAssignee ? (task.assignee?.split(" ")[0] ?? "") : "");
	const styles = $derived(workRow({ draggable, finished: settled, late }));
</script>

<a
	href={task.draftKey ? undefined : href}
	aria-busy={task.draftKey ? true : undefined}
	data-row-anchor={task.draftKey ? undefined : true}
	title={task.title}
	{draggable}
	{ondragstart}
	{ondragend}
	data-cursor={cursor}
	aria-current={cursor ? "true" : undefined}
	data-selected={selected}
	data-dragging={dragging}
	class={styles.root({ class: className })}
>
	<PriorityIcon priority={task.priority} class="size-icon-row order-last sm:order-none" />
	<span class={styles.reference()} data-strong={cursor || selected}>
		{task.id}
	</span>
	<span class="order-first flex flex-none sm:order-none">
		<StatusIcon category={task.state.category} name={task.state.name} />
	</span>
	<RowSummary reference={task.id} due={dueLine} {late} assignee={firstName}>
		<span
			class={styles.title()}
		>
			{task.title}
		</span>
	</RowSummary>
	<span class={styles.properties()}>
		<LabelChips {labels} place="row" />
		{#if showing.includes("due")}
			<span class={styles.due()}>{dueLine}</span>
		{/if}
		{#if showAssignee}
			{#if task.assignee}
				<PersonAvatar
					accountId={task.assigneeAccountId ?? ""}
					name={task.assignee}
					size="xs"
					title={task.assignee}
				/>
			{:else}
				<UnassignedAvatar />
			{/if}
		{/if}
	</span>
</a>
