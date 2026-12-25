<script lang="ts">
	import type { Snippet } from "svelte";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { api } from "#lib/api/index.js";
	import { attempt } from "#lib/api/attempt.js";
	import { rowsOf, taken, type Listed } from "#lib/api/listed.js";
	import { memberName, searchDebounceMs, type Membership } from "./members.js";

	const offeredAtOnce = 8;

	let {
		workspaceId,
		label,
		placeholder,
		present,
		nobody,
		onpick,
	}: {
		workspaceId: string;
		label: string;
		placeholder: string;
		present: string[];
		nobody: Snippet<[string]>;
		onpick: (candidate: Membership) => void;
	} = $props();

	const id = $props.id();

	let query = $state("");
	let found = $state.raw<Listed<Membership>>({ kind: "empty" });
	let looking = $state(false);
	let asked = 0;
	let pause: ReturnType<typeof setTimeout> | undefined;

	const offered = $derived(
		rowsOf(found).filter((candidate) => !present.includes(candidate.accountId))
	);

	$effect(() => () => clearTimeout(pause));

	function search(value: string) {
		query = value;
		clearTimeout(pause);

		const turn = ++asked;
		const text = value.trim();

		if (text === "") {
			found = { kind: "empty" };
			looking = false;

			return;
		}

		looking = true;
		if (found.kind !== "ready") found = { kind: "loading" };

		pause = setTimeout(() => void look(text, turn), searchDebounceMs);
	}

	async function look(text: string, turn: number) {
		const outcome = await attempt({
			run: () =>
				api.GET("/workspaces/{workspaceId}/members", {
					params: { path: { workspaceId }, query: { query: text, limit: offeredAtOnce } },
				}),
		});

		if (turn !== asked) return;

		looking = false;
		found =
			outcome.kind === "done" ? taken(outcome.value.members, true) : { kind: "unavailable" };
	}
</script>

<div class="flex flex-col gap-2" role="search">
	<label for={id} class="text-sm font-medium text-ink-900">{label}</label>
	<Input
		{id}
		type="search"
		enterkeyhint="search"
		autocapitalize="none"
		spellcheck="false"
		{placeholder}
		value={query}
		oninput={(event) => search(event.currentTarget.value)}
	/>

	<div aria-live="polite">
		{#if looking}
			<SupportingText>Looking…</SupportingText>
		{/if}
		{#if found.kind === "unavailable"}
			<div class="flex flex-wrap items-center gap-2">
				<SupportingText>We could not search just now.</SupportingText>
				<Button variant="outline" size="sm" onclick={() => search(query)}>Try again</Button>
			</div>
		{:else if found.kind === "no_matches"}
			<SupportingText>{@render nobody(query)}</SupportingText>
		{:else if found.kind === "ready" && offered.length === 0 && !looking}
			<SupportingText>Everyone who matches is already here.</SupportingText>
		{:else if found.kind === "ready"}
			<RowGroup as="ul">
				{#each offered as candidate (candidate.accountId)}
					<li>
						<Button variant="ghost" size="option" onclick={() => onpick(candidate)}>
							<PersonAvatar
								accountId={candidate.accountId}
								name={memberName(candidate)}
								size="sm"
							/>
							<span class="min-w-0 flex-1 truncate text-left text-md text-ink-900">
								{memberName(candidate)}
							</span>
							<span class="shrink-0 text-sm text-muted-foreground">Add</span>
						</Button>
					</li>
				{/each}
			</RowGroup>
		{/if}
	</div>
</div>
