<script lang="ts" module>
	export type LabelPickerPlace = "field" | "dialog";
</script>

<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Tags from "@lucide/svelte/icons/tags";
	import * as Command from "#lib/components/ui/command/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import PropertyPicker, { type PickerOption } from "#lib/issues/property-picker.svelte";
	import LabelChips from "./label-chips.svelte";
	import LabelDot from "./label-dot.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { keys } from "#lib/api/keys.js";
	import { createLabel } from "./create-label";
	import {
		labelFailureMessage,
		selectable,
		toggled,
		type IssueLabel,
		type Label,
		type LabelFailure,
	} from "./labels";

	let {
		workspaceId,
		labels,
		chosen,
		teamId,
		place = "field",
		canCreate = false,
		disabled = false,
		anchor,
		open = $bindable(false),
		onchange,
		oncreated,
	}: {
		workspaceId: string;
		labels: Label[];
		chosen: IssueLabel[];
		teamId?: string;
		place?: LabelPickerPlace;
		canCreate?: boolean;
		disabled?: boolean;
		anchor?: HTMLElement;
		open?: boolean;
		onchange: (labelIds: string[], picked: Label) => void;
		oncreated?: (label: Label) => void;
	} = $props();

	let search = $state("");
	let creating = $state(false);
	let failure = $state<LabelFailure | null>(null);

	const reachable = $derived(teamId === undefined ? labels : selectable(labels, teamId));
	const options = $derived<PickerOption[]>(
		reachable.map((label) => ({
			value: label.id,
			label: label.name,
			checked: chosen.some((held) => held.id === label.id),
		}))
	);
	const wanted = $derived(search.trim());
	const creatable = $derived(
		wanted.length > 0 &&
			!reachable.some((label) => label.name.toLowerCase() === wanted.toLowerCase())
	);
	const triggerLabel = $derived(
		`Labels: ${chosen.map((label) => label.name).join(", ") || "none"}`
	);

	$effect(() => {
		if (!open) failure = null;
	});

	function pick(labelId: string) {
		const label = reachable.find((candidate) => candidate.id === labelId);

		if (!label) return;

		failure = null;
		onchange(toggled(chosen, label), label);
	}

	async function create() {
		if (!creatable || creating) return;

		creating = true;
		failure = null;

		const created = await createLabel(workspaceId, wanted);

		creating = false;

		if (created.kind === "failed") {
			failure = created.failure;

			return;
		}

		search = "";
		void invalidate(keys.labels(workspaceId));
		oncreated?.(created.label);
		onchange(toggled(chosen, created.label), created.label);
	}
</script>

{#snippet createRow(typed: string)}
	{#if creatable}
		<Command.Item value="create-{typed}" disabled={creating} onSelect={create}>
			<span class="inline-flex w-3.75 flex-none justify-center">
				<Chisel name="add" class="text-muted-foreground" aria-hidden="true" />
			</span>
			<span class="min-w-0 flex-1 truncate">
				{creating ? "Creating" : "Create"} “{wanted}”
			</span>
		</Command.Item>
	{:else if options.length === 0}
		<p class="px-2 py-1.5 text-sm text-muted-foreground">
			No labels reach this team. Type a name to create one.
		</p>
	{/if}
{/snippet}

{#snippet trigger(props: Record<string, unknown>)}
	{#if place === "dialog"}
		<Button {...props} variant="property" size="property" {disabled}>
			<Tags class="text-muted-foreground" aria-hidden="true" />
			{#if chosen.length > 0}
				<LabelChips labels={chosen} place="card" />
			{:else}
				Label
			{/if}
		</Button>
	{:else}
		<Button
			{...props}
			variant="row"
			size="field"
			aria-label={triggerLabel}
			data-property="Labels"
			{disabled}
			class="items-start"
		>
			{#if chosen.length > 0}
				<LabelChips labels={chosen} place="field" />
			{:else}
				<Tags class="size-icon-row text-muted-foreground" aria-hidden="true" />
				<span class="text-muted-foreground">Add labels</span>
			{/if}
		</Button>
	{/if}
{/snippet}

<PropertyPicker
	{options}
	placeholder={canCreate ? "Add or create a label…" : "Add label…"}
	class={anchor || place === "dialog" ? "w-49" : undefined}
	align={anchor ? "end" : "start"}
	{anchor}
	trigger={anchor ? undefined : trigger}
	empty="No labels reach this team"
	closeOnPick={false}
	bind:open
	bind:search
	onpick={pick}
	action={canCreate ? createRow : undefined}
>
	{#snippet mark(option)}
		<LabelDot color={reachable.find((label) => label.id === option.value)?.color} />
	{/snippet}
	{#snippet footer()}
		{#if failure}
			<p class="border-t border-line-subtle px-2 py-1.5 text-sm text-destructive" role="alert">
				{labelFailureMessage(failure)}
			</p>
		{/if}
	{/snippet}
</PropertyPicker>
