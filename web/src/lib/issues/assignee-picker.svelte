<script lang="ts">
	import type { Snippet } from "svelte";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import UnassignedAvatar from "#lib/components/norn/unassigned-avatar.svelte";
	import { matchingMembers } from "#lib/workspace/member.remote.js";
	import { assignees, memberName, searchDebounceMs } from "#lib/workspace/members.js";
	import type { Member } from "./members.js";
	import PropertyPicker, { type PickerOption } from "./property-picker.svelte";

	let {
		workspaceId,
		people,
		chosen,
		open = $bindable(false),
		align,
		anchor,
		trigger,
		shortcut,
		onpick,
	}: {
		workspaceId: string;
		people: Pick<Member, "accountId" | "displayName" | "email">[];
		chosen?: string;
		open?: boolean;
		align?: "start" | "center" | "end";
		anchor?: HTMLElement;
		trigger?: Snippet<[Record<string, unknown>]>;
		shortcut?: Snippet;
		onpick: (accountId: string, name: string) => void;
	} = $props();

	let search = $state("");
	let text = $state("");

	const asked = $derived(text ? matchingMembers({ workspaceId, text }) : null);
	const offered = $derived.by(() => {
		const known = new Set(people.map((member) => member.accountId));

		return [
			...people,
			...assignees(asked?.current ?? []).filter((member) => !known.has(member.accountId)),
		];
	});
	const options = $derived<PickerOption[]>([
		...offered.map((member) => ({
			value: member.accountId,
			label: memberName(member),
			keywords: member.email ? [member.email] : [],
			checked: member.accountId === chosen,
		})),
		{ value: "", label: "Unassigned", checked: chosen === "" },
	]);
	const empty = $derived.by(() => {
		if (asked?.error) return "We could not search just now.";
		if (text !== search.trim() || asked?.loading) return "Looking…";

		return "Nobody matches.";
	});

	$effect(() => {
		const next = search.trim();
		const timer = setTimeout(() => (text = next), next ? searchDebounceMs : 0);

		return () => clearTimeout(timer);
	});
</script>

<PropertyPicker
	{options}
	placeholder="Assign to…"
	{align}
	{anchor}
	{trigger}
	{shortcut}
	{empty}
	bind:open
	bind:search
	onpick={(value) =>
		onpick(value, value ? (options.find((option) => option.value === value)?.label ?? "") : "")}
>
	{#snippet mark(option)}
		{#if option.value}
			<PersonAvatar accountId={option.value} name={option.label} size="xs" />
		{:else}
			<UnassignedAvatar />
		{/if}
	{/snippet}
</PropertyPicker>
