<script lang="ts">
	import SearchSelect from "#lib/components/norn/search-select.svelte";
	import { foundMember, matchingMembers } from "#lib/workspace/member.remote.js";
	import { memberName, searchDebounceMs } from "#lib/workspace/members.js";
	import type { ImportTargetOption } from "./imports";

	let {
		workspaceId,
		value,
		known,
		disabled,
		onpick,
		...field
	}: {
		workspaceId: string;
		value: string;
		known: ImportTargetOption[];
		disabled: boolean;
		onpick: (accountId: string) => void;
		[attribute: string]: unknown;
	} = $props();

	let search = $state("");
	let text = $state("");
	let picked = $state.raw<ImportTargetOption | null>(null);

	const asked = $derived(text ? matchingMembers({ workspaceId, text }) : null);
	const people = $derived<ImportTargetOption[]>(
		text
			? (asked?.current ?? []).map((member) => ({
					id: member.accountId,
					name: memberName(member),
					detail: member.email,
				}))
			: known
	);
	const held = $derived(
		known.find((person) => person.id === value) ?? (picked?.id === value ? picked : null)
	);
	const looked = $derived(
		value && !held ? foundMember({ workspaceId, accountId: value }) : null
	);
	const label = $derived.by(() => {
		if (!value) return "Choose what it becomes";
		if (held) return held.name;
		if (looked?.current?.kind === "member") return memberName(looked.current.member);

		return looked?.loading ? "Looking…" : "Somebody not here any more";
	});
	const empty = $derived.by(() => {
		if (asked?.error) return "We could not search just now.";

		return text !== search.trim() || asked?.loading ? "Looking…" : "Nobody matches.";
	});

	$effect(() => {
		const next = search.trim();
		const timer = setTimeout(() => (text = next), next ? searchDebounceMs : 0);

		return () => clearTimeout(timer);
	});
</script>

<SearchSelect
	{...field}
	options={people.map(({ id, name, detail }) => ({
		value: id,
		label: name,
		hint: detail,
		checked: id === value,
	}))}
	{label}
	{empty}
	{disabled}
	placeholder="Search people"
	filter={false}
	bind:search
	onpick={(id) => {
		picked = people.find((person) => person.id === id) ?? null;
		onpick(id);
	}}
/>
