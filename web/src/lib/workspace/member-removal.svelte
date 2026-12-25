<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Retry from "#lib/components/norn/retry.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { memberName, type MemberRemoval, type Membership } from "./members";

	let {
		removal,
		workspaceName,
		refused = null,
		busy = false,
		onremove,
		oncancel,
	}: {
		removal: Exclude<MemberRemoval, { kind: "closed" }>;
		workspaceName: string;
		refused?: string | null;
		busy?: boolean;
		onremove: (member: Membership) => Promise<string | null>;
		oncancel: () => void;
	} = $props();

	let sending = $state(false);
	let failure = $state<string | null>(null);

	const removing = $derived(sending || busy);

	async function remove(member: Membership) {
		if (sending) return;

		sending = true;
		failure = null;

		try {
			failure = await onremove(member);
		} finally {
			sending = false;
		}
	}
</script>

<div class="flex flex-col gap-3 bg-paper-2 px-3 py-3" role="group" aria-label="Remove a member">
	{#if removal.kind === "loading"}
		<SupportingText>Checking what this would affect…</SupportingText>
	{:else if removal.kind === "not_in_view"}
		<SupportingText>That person is not a member of {workspaceName} any more.</SupportingText>
		<div><Button variant="ghost" size="sm" onclick={oncancel}>Close</Button></div>
	{:else if removal.kind === "unavailable"}
		<p class="text-sm text-destructive" role="alert">
			We could not check what removing this person would affect.
		</p>
		<div class="flex flex-wrap gap-2">
			<Retry />
			<Button variant="ghost" size="sm" onclick={oncancel}>Cancel</Button>
		</div>
	{:else}
		{@const { member, teams, soleAdmin } = removal}
		<Heading as="h3" size="label">Remove {memberName(member)} from {workspaceName}?</Heading>

		{#if soleAdmin}
			<p class="text-sm leading-normal text-destructive text-pretty">
				{memberName(member)} is the only admin. A workspace always needs one, so this cannot go ahead
				until someone else is made an admin.
			</p>
		{:else}
			<SupportingText>
				They lose access immediately. You can invite them back at any time. Issues assigned to them
				stay assigned to them.
			</SupportingText>
		{/if}

		{#if teams.length > 0}
			<div class="flex flex-col gap-1.5">
				<SupportingText>
					They are on {teams.length} team{teams.length === 1 ? "" : "s"}. Removing them from {workspaceName}
					takes them out of all of them.
				</SupportingText>
				<ul class="flex flex-wrap gap-x-3 gap-y-1">
					{#each teams as team (team.id)}
						<li class="flex items-center gap-1.5">
							<TeamKey key={team.key} />
							<Metadata size="label">{team.name}</Metadata>
						</li>
					{/each}
				</ul>
			</div>
		{/if}

		<ControlFailure line={failure ?? refused} />

		<div class="flex flex-wrap gap-2">
			<Button
				variant="destructive"
				loading={removing}
				disabled={soleAdmin}
				onclick={() => remove(member)}
			>
				{removing ? "Removing" : "Remove from workspace"}
			</Button>
			<Button variant="ghost" disabled={removing} onclick={oncancel}>Cancel</Button>
		</div>
	{/if}
</div>
