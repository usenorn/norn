<script lang="ts" module>
	export type KnownPerson = { id: string; name: string; detail?: string };
</script>

<script lang="ts">
	import SearchSelect from "#lib/components/norn/search-select.svelte";
	import { foundMember, matchingMembers } from "./member.remote";
	import { memberName, searchDebounceMs } from "./members";

	let {
		workspaceId,
		value,
		known,
		disabled,
		unset,
		onpick,
		...field
	}: {
		workspaceId: string;
		value: string;
		known: KnownPerson[];
		disabled: boolean;
		unset: string;
		onpick: (accountId: string) => void;
		[attribute: string]: unknown;
	} = $props();

	let search = $state("");
	let text = $state("");
	let picked = $state.raw<KnownPerson | null>(null);

	const asked = $derived(text ? matchingMembers({ workspaceId, text }) : null);
	const people = $derived<KnownPerson[]>(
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
		if (!value) return unset;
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
