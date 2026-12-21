<script lang="ts">
	import MemberRow from "#lib/components/norn/member-row.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import X from "@lucide/svelte/icons/x";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import {
		memberFailureMessage,
		membersOf,
		rosterFor,
		type MemberFailure,
		type TeamRoster,
	} from "#lib/team/members.js";
	import { memberName, searchDebounceMs, type Membership } from "#lib/workspace/members.js";

	const candidateLimit = 8;

	let {
		workspace,
		team,
		roster,
		failure = null,
		readOnly = false,
		archived = false,
		busy = false,
	}: {
		workspace: { id: string; name: string; slug: string };
		team: { id: string; name: string };
		roster: TeamRoster;
		failure?: MemberFailure | null;
		readOnly?: boolean;
		archived?: boolean;
		busy?: boolean;
	} = $props();

	let changed = $state.raw<TeamRoster | null>(null);
	let refused = $state.raw<MemberFailure | null>(null);
	let candidateQuery = $state("");
	let candidates = $state.raw<Membership[]>([]);
	let searching = $state(false);
	let adding = $state("");
	let removing = $state("");
	let choosing = $state(false);
	let candidateDebounce: ReturnType<typeof setTimeout> | undefined;

	const standing = $derived(changed ?? roster);
	const members = $derived(membersOf(standing));
	const shown = $derived(refused ?? failure);
	const working = $derived(busy || adding !== "" || removing !== "");
	const locked = $derived(working || archived || readOnly);

	$effect(() => () => clearTimeout(candidateDebounce));

	async function findCandidates(query: string) {
		if (!query) {
			candidates = [];

			return;
		}

		searching = true;

		try {
			const { data: found } = await api.GET("/workspaces/{workspaceId}/members", {
				params: { path: { workspaceId: workspace.id }, query: { query, limit: candidateLimit } },
			});

			candidates = (found?.members ?? []).filter(
				(candidate) => !members.some((member) => member.accountId === candidate.accountId)
			);
		} catch {
			candidates = [];
		} finally {
			searching = false;
		}
	}

	function openChoosing() {
		clearTimeout(candidateDebounce);
		candidateQuery = "";
		candidates = [];
		refused = null;
		choosing = true;
	}

	function searchCandidates(value: string) {
		candidateQuery = value;
		clearTimeout(candidateDebounce);
		candidateDebounce = setTimeout(() => void findCandidates(value), searchDebounceMs);
	}

	async function addMember(accountId: string) {
		adding = accountId;
		refused = null;

		try {
			const { data: added, error } = await api.POST(
				"/workspaces/{workspaceId}/teams/{teamId}/members",
				{
					params: { path: { workspaceId: workspace.id, teamId: team.id } },
					body: { accountId },
				}
			);

			if (added) {
				changed = { kind: "added", members: [...members, added], member: added };
				candidates = candidates.filter((candidate) => candidate.accountId !== accountId);
				await invalidate(keys.page(page.route.id));

				return;
			}

			if (error?.status === 403) {
				refused = { kind: "forbidden" };

				return;
			}

			if (error && "code" in error && error.code === "team_member_exists") {
				refused = { kind: "already_member" };

				return;
			}

			refused = error?.status === 404 ? { kind: "not_in_workspace" } : { kind: "unavailable" };
		} catch {
			refused = { kind: "unavailable" };
		} finally {
			adding = "";
		}
	}

	async function removeMember(accountId: string) {
		removing = accountId;
		refused = null;

		try {
			const { error } = await api.DELETE(
				"/workspaces/{workspaceId}/teams/{teamId}/members/{accountId}",
				{ params: { path: { workspaceId: workspace.id, teamId: team.id, accountId } } }
			);

			if (error) {
				refused = error.status === 403 ? { kind: "forbidden" } : { kind: "unavailable" };

				return;
			}

			changed = rosterFor(members.filter((member) => member.accountId !== accountId));
			await invalidate(keys.page(page.route.id));
		} catch {
			refused = { kind: "unavailable" };
		} finally {
			removing = "";
		}
	}
</script>

<div class="flex flex-col gap-4">
	{#if shown && !choosing}
		<Notice variant="destructive" title="Couldn’t update team membership">
			{memberFailureMessage(shown)}
		</Notice>
	{/if}

	{#if standing.kind === "loading"}
		<Skeleton class="h-20" aria-busy="true" />
	{:else if standing.kind === "unavailable"}
		<SupportingText>
			We could not load who is on this team.
		</SupportingText>
	{:else if members.length === 0}
		<SupportingText>Nobody is on this team yet.</SupportingText>
	{:else}
		<ul class="flex flex-col rounded-lg border border-line-default" aria-live="polite">
			{#each members as member (member.accountId)}
				<MemberRow accountId={member.accountId} name={member.displayName} email={member.email}>
					{#if !archived && !readOnly}
						<Button
							variant="ghost"
							size="icon-sm"
							disabled={locked}
							aria-label="Remove {member.displayName} from {team.name}"
							onclick={() => void removeMember(member.accountId)}
						>
							<X aria-hidden="true" />
						</Button>
					{/if}
				</MemberRow>
			{/each}
		</ul>
	{/if}

	{#if !archived && !readOnly}
		<div>
			<Button variant="secondary" disabled={busy || removing !== ""} onclick={openChoosing}>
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
				{memberFailureMessage(refused)}
			</Notice>
		{/if}

		<div class="flex flex-col gap-2" role="search">
			<label for="team-member-search" class="text-sm font-medium text-ink-900">
				Search {workspace.name}
			</label>
			<Input
				id="team-member-search"
				type="search"
				enterkeyhint="search"
				autocapitalize="none"
				spellcheck="false"
				placeholder="Name or email"
				disabled={working}
				value={candidateQuery}
				oninput={(event) => searchCandidates(event.currentTarget.value)}
			/>

			{#if candidateQuery && candidates.length === 0 && !searching}
				<SupportingText>
					Nobody in {workspace.name} matches “{candidateQuery}”.
					<Button
						href="/invite-teammates?workspace={workspace.slug}"
						variant="link"
						size="inline"
					>
						Invite them to {workspace.name}
					</Button>
					first.
				</SupportingText>
			{:else if candidates.length > 0}
				<RowGroup as="ul">
					{#each candidates as candidate (candidate.accountId)}
						<li>
							<Button
								variant="ghost"
								size="option"
								disabled={working}
								onclick={() => void addMember(candidate.accountId)}
							>
								<PersonAvatar
									accountId={candidate.accountId}
									name={memberName(candidate)}
									size="sm"
								/>
								<span class="min-w-0 flex-1 truncate text-left text-md text-ink-900">
									{memberName(candidate)}
								</span>
								<span class="shrink-0 text-sm text-muted-foreground">
									{adding === candidate.accountId ? "Adding" : "Add"}
								</span>
							</Button>
						</li>
					{/each}
				</RowGroup>
			{/if}
		</div>

		<Dialog.Footer>
			<Button variant="secondary" onclick={() => (choosing = false)}>Done</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
