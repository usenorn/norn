<script lang="ts">
	import type { Snippet } from "svelte";
	import { api } from "#lib/api/index.js";
	import { attempt } from "#lib/api/attempt.js";
	import { teamFilter } from "./filter";
	import { candidateOf, type IssueCandidate } from "./issues";
	import PropertyPicker, { type PickerOption } from "./property-picker.svelte";

	type Found =
		| { kind: "searching" }
		| { kind: "ready"; issues: IssueCandidate[] }
		| { kind: "unavailable" };

	const offered = 20;
	const mostRead = 200;
	const typingPauseMs = 150;

	let {
		workspaceId,
		teamId,
		open = $bindable(false),
		placeholder = "Search issues…",
		leading = [],
		excluded = [],
		chosen,
		onpick,
		onlead,
		trigger,
	}: {
		workspaceId: string;
		teamId?: string;
		open?: boolean;
		placeholder?: string;
		leading?: PickerOption[];
		excluded?: string[];
		chosen?: string;
		onpick: (issue: IssueCandidate) => void;
		onlead?: (value: string) => void;
		trigger: Snippet<[Record<string, unknown>]>;
	} = $props();

	let search = $state("");
	let found = $state.raw<Found>({ kind: "searching" });
	let asked = 0;

	const issues = $derived(
		found.kind === "ready" ? found.issues.filter((issue) => !excluded.includes(issue.id)) : []
	);
	const options = $derived<PickerOption[]>([
		...(search.trim() === "" ? leading : []),
		...issues.map((issue) => ({
			value: issue.id,
			label: `${issue.reference} ${issue.title}`,
			hint: issue.state.name,
			checked: issue.id === chosen,
		})),
	]);
	const emptyLines: Record<Found["kind"], string> = {
		searching: "Searching…",
		ready: "No issue matches that.",
		unavailable: "We could not search issues. Type again to retry.",
	};

	$effect(() => {
		if (!open) return;

		const text = search.trim();
		const pause = setTimeout(() => void look(text), text === "" ? 0 : typingPauseMs);

		return () => clearTimeout(pause);
	});

	async function look(text: string) {
		const turn = ++asked;

		if (found.kind === "unavailable") found = { kind: "searching" };

		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/issues/query", {
					params: { path: { workspaceId } },
					body: {
						...(text === "" ? {} : { text }),
						...(teamId ? { filter: teamFilter(teamId) } : {}),
						sort: [{ field: "updatedAt", descending: true }],
						limit: Math.min(offered + excluded.length, mostRead),
					},
				}),
		});

		if (turn !== asked) return;

		found =
			outcome.kind === "done"
				? { kind: "ready", issues: outcome.value.issues.map(candidateOf) }
				: { kind: "unavailable" };
	}

	function pick(value: string) {
		const issue = issues.find((candidate) => candidate.id === value);

		if (issue) onpick(issue);
		else onlead?.(value);
	}
</script>

<PropertyPicker
	{options}
	{placeholder}
	empty={emptyLines[found.kind]}
	filter={false}
	bind:open
	bind:search
	onpick={pick}
	{trigger}
/>
