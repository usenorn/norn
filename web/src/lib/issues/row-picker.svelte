<script lang="ts">
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import LabelPicker from "#lib/labels/label-picker.svelte";
	import type { Label } from "#lib/labels/labels.js";
	import type { WorkflowState } from "#lib/team/states.js";
	import type { Issue, IssuePriority } from "./issues.js";
	import AssigneePicker from "./assignee-picker.svelte";
	import type { Member } from "./members.js";
	import PriorityPicker from "./priority-picker.svelte";
	import PropertyPicker from "./property-picker.svelte";
	import type { RowEditable } from "./row-editing.js";

	let {
		property,
		anchor,
		issue,
		workspaceId,
		states,
		people,
		labels,
		open = $bindable(false),
		onpriority,
		onstate,
		onassignee,
		onlabels,
	}: {
		property: RowEditable;
		anchor: HTMLElement;
		issue: Issue;
		workspaceId: string;
		states: WorkflowState[];
		people: Member[];
		labels: Label[];
		open?: boolean;
		onpriority: (priority: IssuePriority) => void;
		onstate: (stateId: string) => void;
		onassignee: (accountId: string, name: string) => void;
		onlabels: (labelIds: string[], picked: Label) => void;
	} = $props();

	$effect(() => {
		if (!open) return;

		anchor.ariaExpanded = "true";

		return () => (anchor.ariaExpanded = "false");
	});
</script>

{#if property === "priority"}
	<PriorityPicker chosen={issue.priority} {anchor} bind:open onchange={onpriority} />
{:else if property === "state"}
	<PropertyPicker
		options={states.map((state) => ({
			value: state.id,
			label: state.name,
			checked: state.id === issue.state.id,
		}))}
		placeholder="Set status…"
		{anchor}
		bind:open
		onpick={onstate}
	>
		{#snippet mark(option)}
			{@const state = states.find((candidate) => candidate.id === option.value)}
			{#if state}
				<StatusIcon category={state.category} decorative />
			{/if}
		{/snippet}
	</PropertyPicker>
{:else if property === "labels"}
	<LabelPicker
		{workspaceId}
		{labels}
		chosen={issue.labels}
		teamId={issue.teamId}
		{anchor}
		bind:open
		onchange={onlabels}
	/>
{:else}
	<AssigneePicker
		{workspaceId}
		{people}
		chosen={issue.assigneeAccountId ?? ""}
		align="end"
		{anchor}
		bind:open
		onpick={onassignee}
	/>
{/if}
