<script lang="ts">
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import X from "@lucide/svelte/icons/x";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import MemberRow from "#lib/components/norn/member-row.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { api } from "#lib/api/index.js";
	import { attempt, type ApiResult } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import { withSlot } from "#lib/account/accounts.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import { Turns } from "#lib/api/turns.js";
	import { keepsFocus } from "#lib/keep-focus.js";
	import { presence } from "#lib/presence.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import {
		memberFailure,
		memberFailureMessage,
		membersOf,
		type MemberFailure,
		type TeamMember,
		type TeamRoster,
	} from "#lib/team/members.js";
	import MemberSearch from "#lib/workspace/member-search.svelte";
	import { memberName, type Membership } from "#lib/workspace/members.js";

	let {
		workspace,
		team,
		roster,
		failure = null,
		readOnly = false,
		archived = false,
	}: {
		workspace: { id: string; name: string; slug: string };
		team: { id: string; name: string };
		roster: TeamRoster;
		failure?: MemberFailure | null;
		readOnly?: boolean;
		archived?: boolean;
	} = $props();

	type Change = (held: TeamMember[]) => TeamMember[];

	const changes = new Tentative<Change>();
	const turns = new Turns();
	const present = presence();

	type Refused = { accountId: string; failure: MemberFailure };

	let refused = $state.raw<Refused | null>(null);
	let choosing = $state(false);

	const members = $derived(
		changes.over(roster).reduce((held, change) => change(held), membersOf(roster))
	);
	const homeless = $derived(
		refused !== null && !members.some((member) => member.accountId === refused?.accountId)
	);
	const shown = $derived(homeless ? (refused?.failure ?? null) : failure);
	const locked = $derived(archived || readOnly);

	async function act(
		change: Change,
		accountId: string,
		run: () => Promise<ApiResult<unknown>>,
		missed: string
	): Promise<boolean> {
		const id = changes.begin(change);

		refused = null;

		const outcome = await turns.take(accountId, () => attempt({ run }));

		if (outcome.kind === "done") {
			changes.settle(id, roster);
			void invalidate(keys.page(page.route.id));
			void invalidate(keys.teams(workspace.id));

			return true;
		}

		changes.drop(id);

		const failed = memberFailure(outcome);

		if (present.here) refused = { accountId, failure: failed };
		else showFailure(`${missed} ${memberFailureMessage(failed)}`);

		return false;
	}

	function join(member: TeamMember, target: { id: string; name: string }): Promise<boolean> {
		const { id: workspaceId } = workspace;

		return act(
			(held) => [...held.filter((other) => other.accountId !== member.accountId), member],
			member.accountId,
			() =>
				api.POST("/workspaces/{workspaceId}/teams/{teamId}/members", {
					params: { path: { workspaceId, teamId: target.id } },
					body: { accountId: member.accountId },
				}),
			`${member.displayName} is not on ${target.name}.`
		);
	}

	async function add(candidate: Membership) {
		const displayName = memberName(candidate);
		const target = { id: team.id, name: team.name };
		const joined = await join(
			{
				teamId: target.id,
				accountId: candidate.accountId,
				displayName,
				email: candidate.email ?? "",
			},
			target
		);

		if (joined) showSuccess(`Added ${displayName} to ${target.name}`);
	}

	async function remove(member: TeamMember) {
		const target = { id: team.id, name: team.name };
		const { id: workspaceId } = workspace;
		const left = await act(
			(held) => held.filter((other) => other.accountId !== member.accountId),
			member.accountId,
			() =>
				api.DELETE("/workspaces/{workspaceId}/teams/{teamId}/members/{accountId}", {
					params: {
						path: { workspaceId, teamId: target.id, accountId: member.accountId },
					},
				}),
			`${member.displayName} is still on ${target.name}.`
		);

		if (!left) return;

		showSuccess(`Removed ${member.displayName} from ${target.name}`, {
			action: "Undo",
			onaction: () => void join(member, target),
		});
	}

	function openChoosing() {
		refused = null;
		choosing = true;
	}
</script>

<div class="flex flex-col gap-4" {@attach keepsFocus}>
	{#if roster.kind === "loading"}
		<Skeleton class="h-20" aria-busy="true" />
	{:else if roster.kind === "unavailable"}
		<LoadFailure resource="who is on this team" retry />
	{:else if members.length === 0}
		<SupportingText>Nobody is on this team yet.</SupportingText>
	{:else}
		<ul class="flex flex-col rounded-lg border border-line-default" aria-live="polite">
			{#each members as member (member.accountId)}
				<MemberRow
					accountId={member.accountId}
					name={member.displayName}
					email={member.email}
					failure={refused?.accountId === member.accountId
						? memberFailureMessage(refused.failure)
						: null}
				>
					{#if !locked}
						<Button
							variant="ghost"
							size="icon-sm"
							aria-label="Remove {member.displayName} from {team.name}"
							onclick={() => void remove(member)}
						>
							<X aria-hidden="true" />
						</Button>
					{/if}
				</MemberRow>
			{/each}
		</ul>
	{/if}

	{#if shown && !choosing}
		<Notice variant="destructive" title="Couldn’t update team membership">
			{memberFailureMessage(shown)}
		</Notice>
	{/if}

	{#if !locked && roster.kind !== "unavailable"}
		<div>
			<Button variant="secondary" onclick={openChoosing}>
				<Chisel name="invite" />
				Add someone
			</Button>
		</div>
	{/if}
</div>

<Dialog.Root bind:open={choosing}>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>Add someone to {team.name}</Dialog.Title>
			<Dialog.Description>
				Belonging to {workspace.name} does not put someone on this team. Find who should be on it.
			</Dialog.Description>
		</Dialog.Header>

		{#if refused}
			<Notice variant="destructive" title="Couldn’t update team membership">
				{memberFailureMessage(refused.failure)}
			</Notice>
		{/if}

		<MemberSearch
			workspaceId={workspace.id}
			label="Search {workspace.name}"
			placeholder="Name or email"
			present={members.map((member) => member.accountId)}
			onpick={(candidate) => void add(candidate)}
		>
			{#snippet nobody(query)}
				Nobody in {workspace.name} matches “{query}”.
				<Button href={withSlot(`/invite-teammates?workspace=${workspace.slug}`, page.data.member?.slot ?? null)} variant="link" size="inline">
					Invite them to {workspace.name}
				</Button>
				first.
			{/snippet}
		</MemberSearch>

		<Dialog.Footer>
			<Button variant="secondary" onclick={() => (choosing = false)}>Done</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
