<script lang="ts" module>
	export type BulkPicker = "state" | "assignee" | "cycle" | "more";
</script>

<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ConsoleBar from "#lib/components/norn/console-bar.svelte";
	import Archive from "@lucide/svelte/icons/archive";
	import X from "@lucide/svelte/icons/x";
	import UnassignedAvatar from "#lib/components/norn/unassigned-avatar.svelte";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import PriorityIcon from "#lib/components/norn/priority-icon.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import PropertyPicker, { type PickerOption } from "./property-picker.svelte";
	import { priorities, type IssuePriority } from "./issues";
	import type { TeamCyclesRead } from "#lib/cycles/cycles.js";
	import type { WorkflowState } from "#lib/team/states.js";
	import type { Member } from "./members";

	let {
		count,
		states,
		members,
		cycles,
		working = false,
		onpriority,
		onstate,
		onassignee,
		oncycle,
		onreloadcycles,
		onstatus,
		onclear,
	}: {
		count: number;
		states: WorkflowState[];
		members: Member[];
		cycles: TeamCyclesRead | null;
		working?: boolean;
		onpriority: (priority: IssuePriority) => void;
		onstate: (stateId: string) => void;
		onassignee: (accountId: string) => void;
		oncycle: (cycleId: string) => void;
		onreloadcycles: () => void;
		onstatus: (status: "archived" | "pending_deletion") => void;
		onclear: () => void;
	} = $props();

	let pickingState = $state(false);
	let pickingAssignee = $state(false);
	let pickingCycle = $state(false);
	let pickingMore = $state(false);

	export function pick(what: BulkPicker) {
		pickingState = what === "state";
		pickingAssignee = what === "assignee";
		pickingCycle = what === "cycle";
		pickingMore = what === "more";

		if (what === "cycle") reloadFailedCycles();
	}

	function reloadFailedCycles() {
		if (cycles?.kind === "failed") onreloadcycles();
	}

	const stateOptions = $derived<PickerOption[]>(
		states.map((state) => ({ value: state.id, label: state.name }))
	);

	const assigneeOptions = $derived<PickerOption[]>([
		...members.map((member) => ({
			value: member.accountId,
			label: member.displayName || member.email || "Someone",
		})),
		{ value: "", label: "Unassigned" },
	]);

	const cycleOptions = $derived<PickerOption[]>(
		cycles?.kind === "ready"
			? [
					...cycles.cycles.map((cycle) => ({ value: cycle.id, label: cycle.name })),
					{ value: "", label: "No cycle" },
				]
			: []
	);

	const cycleWaiting = $derived(
		cycles?.kind === "failed"
			? "Couldn’t load this team’s cycles"
			: cycles?.kind === "loading"
				? "Loading cycles…"
				: undefined
	);
</script>

<ConsoleBar label="Bulk actions" placement="footer">
	<span class="text-xs whitespace-nowrap text-primary-foreground tabular-nums">
		{count} selected
	</span>

	<span class="h-4 w-px bg-line-inverse" aria-hidden="true"></span>

	<PropertyPicker
		bind:open={pickingState}
		options={stateOptions}
		placeholder="Set status…"
		onpick={onstate}
	>
		{#snippet trigger(props)}
			<Button
				{...props}
				variant="inverse"
				size="sm"
				disabled={working || stateOptions.length === 0}
			>
				Set status
			</Button>
		{/snippet}
		{#snippet mark(option)}
			{@const state = states.find((candidate) => candidate.id === option.value)}
			{#if state}
				<StatusIcon category={state.category} decorative />
			{/if}
		{/snippet}
	</PropertyPicker>

	<PropertyPicker
		bind:open={pickingAssignee}
		options={assigneeOptions}
		placeholder="Assign to…"
		onpick={onassignee}
	>
		{#snippet trigger(props)}
			<Button {...props} variant="inverse" size="sm" disabled={working}>
				Assign
			</Button>
		{/snippet}
		{#snippet mark(option)}
			{#if option.value}
				<PersonAvatar accountId={option.value} name={option.label} size="xs" />
			{:else}
				<UnassignedAvatar />
			{/if}
		{/snippet}
	</PropertyPicker>

	{#if cycles}
		<PropertyPicker
			bind:open={
				() => pickingCycle,
				(open) => {
					pickingCycle = open;

					if (open) reloadFailedCycles();
				}
			}
			options={cycleOptions}
			placeholder="Move to cycle…"
			empty={cycleWaiting}
			onpick={oncycle}
		>
			{#snippet trigger(props)}
				<Button {...props} variant="inverse" size="sm" disabled={working}>
					Move to cycle
				</Button>
			{/snippet}
		</PropertyPicker>
	{/if}

	<DropdownMenu.Root bind:open={pickingMore}>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button
					{...props}
					variant="inverse"
					size="sm"
					disabled={working}
					aria-label="More bulk actions"
				>
					<Chisel name="more" />
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="start">
			<DropdownMenu.Group>
				<DropdownMenu.GroupHeading>Set priority</DropdownMenu.GroupHeading>
				{#each priorities as choice (choice.value)}
					<DropdownMenu.Item onSelect={() => onpriority(choice.value)}>
						<PriorityIcon priority={choice.value} />
						{choice.label}
					</DropdownMenu.Item>
				{/each}
			</DropdownMenu.Group>
			<DropdownMenu.Separator />
			<DropdownMenu.Group>
				<DropdownMenu.Item onSelect={() => onstatus("archived")}>
					<Chisel name="archive" />
					Archive
				</DropdownMenu.Item>
				<DropdownMenu.Item variant="destructive" onSelect={() => onstatus("pending_deletion")}>
					<Chisel name="delete" />
					Delete
				</DropdownMenu.Item>
			</DropdownMenu.Group>
		</DropdownMenu.Content>
	</DropdownMenu.Root>

	<span class="flex-1"></span>

	<span
		class="hidden items-center gap-1.5 text-xs whitespace-nowrap text-primary-foreground/80 sm:inline-flex"
	>
		<Kbd keys="Esc" tone="inverse" />
		clear
	</span>

	<Button
		variant="console"
		size="icon-sm"
		aria-label="Clear selection"
		onclick={onclear}
	>
		<X aria-hidden="true" />
	</Button>
</ConsoleBar>
