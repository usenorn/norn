<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import PriorityIcon from "#lib/components/norn/priority-icon.svelte";
	import SearchSelect from "#lib/components/norn/search-select.svelte";
	import * as Select from "#lib/components/ui/select/index.js";
	import { priorities } from "#lib/issues/issues.js";
	import LabelDot from "#lib/labels/label-dot.svelte";
	import type { MappingInput } from "./import-schema";
	import PersonSelect from "#lib/workspace/person-select.svelte";
	import {
		decisionLabel,
		decisionsFor,
		mappingLabel,
		targetsFor,
		type ImportDecision,
		type ImportMapping,
		type ImportTargets,
	} from "./imports";

	type Row = MappingInput["decisions"][number];

	let {
		workspaceId,
		mapping,
		row,
		targets,
		disabled,
		onchange,
	}: {
		workspaceId: string;
		mapping: ImportMapping;
		row: Row;
		targets: ImportTargets;
		disabled: boolean;
		onchange: (patch: Partial<Row>) => void;
	} = $props();

	const name = $derived(mappingLabel(mapping));
	const reachable = $derived(targetsFor(mapping.kind, targets));
	const options = $derived(reachable ?? []);
	const colors = $derived(new Map(options.map((option) => [option.id, option.color])));
	const priority = $derived(priorities.find((held) => held.value === row.targetValue));
</script>

{#snippet dot(option: { value: string })}
	{@const color = colors.get(option.value)}
	{#if color}<LabelDot {color} />{/if}
{/snippet}

<li
	class={[
		"flex flex-wrap items-center gap-2 rounded-md border px-3 py-2",
		row.decision === "" ? "border-warning/40" : "border-line-subtle",
	]}
>
	<div class="flex min-w-40 flex-1 flex-col gap-0.5">
		<span class="text-sm text-ink-900">{name}</span>
		{#if mapping.sourceEmail}
			<Metadata format="code">{mapping.sourceEmail}</Metadata>
		{/if}
		{#if mapping.suggestedReason}
			<Metadata>{mapping.suggestedReason}</Metadata>
		{/if}
	</div>

	<Select.Root
		type="single"
		value={row.decision}
		{disabled}
		onValueChange={(value) =>
			onchange({ decision: value as Row["decision"], targetId: "", targetValue: "" })}
	>
		<Select.Trigger class="w-48" aria-label="What to do with {name}">
			{row.decision === "" ? "Not decided" : decisionLabel(row.decision as ImportDecision)}
		</Select.Trigger>
		<Select.Content>
			{#each decisionsFor(mapping.kind) as decision (decision)}
				<Select.Item value={decision} label={decisionLabel(decision)}>
					{decisionLabel(decision)}
				</Select.Item>
			{/each}
		</Select.Content>
	</Select.Root>

	{#if row.decision === "map" && mapping.kind === "priority"}
		<Select.Root
			type="single"
			value={row.targetValue}
			{disabled}
			onValueChange={(targetValue) => onchange({ targetValue })}
		>
			<Select.Trigger class="w-56" aria-label="What {name} becomes">
				{priority?.label ?? "Choose a priority"}
			</Select.Trigger>
			<Select.Content>
				{#each priorities as { value, label } (value)}
					<Select.Item {value} {label}>
						<PriorityIcon priority={value} />
						{label}
					</Select.Item>
				{/each}
			</Select.Content>
		</Select.Root>
	{:else if row.decision === "map"}
		<div class="w-56">
			{#if mapping.kind === "user"}
				<PersonSelect
					{workspaceId}
					value={row.targetId}
					known={options}
					unset="Choose what it becomes"
					{disabled}
					aria-label="What {name} becomes"
					onpick={(targetId) => onchange({ targetId })}
				/>
			{:else}
				<SearchSelect
					options={options.map((option) => ({
						value: option.id,
						label: option.name,
						hint: option.detail,
						checked: option.id === row.targetId,
					}))}
					label={options.find((option) => option.id === row.targetId)?.name ??
						(row.targetId && !reachable ? "Already chosen" : "Choose what it becomes")}
					placeholder="Search"
					disabled={disabled || reachable === null}
					mark={mapping.kind === "label" ? dot : undefined}
					aria-label="What {name} becomes"
					onpick={(targetId) => onchange({ targetId })}
				/>
			{/if}
		</div>
	{/if}
</li>
