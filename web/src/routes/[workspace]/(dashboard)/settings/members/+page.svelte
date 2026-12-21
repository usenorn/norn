<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import Plug from "@lucide/svelte/icons/plug";
	import UserRound from "@lucide/svelte/icons/user-round";
	import Ascending from "@lucide/svelte/icons/arrow-down-az";
	import Descending from "@lucide/svelte/icons/arrow-up-za";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import DirectoryBack from "#lib/settings/directory-back.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import { settingsDetailHref } from "#lib/settings/navigation.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import { Switch } from "#lib/components/ui/switch/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import * as Tabs from "#lib/components/ui/tabs/index.js";
	import Tag from "#lib/components/norn/tag.svelte";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as InputGroup from "#lib/components/ui/input-group/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { withSlot } from "#lib/account/accounts.js";
	import { api } from "#lib/api/index.js";
	import {
		authMethodLabel,
		hasMore,
		isDeactivated,
		isDirectoryManaged,
		joinedOn,
		kindsFor,
		lastActive,
		machine,
		memberName,
		memberPageSize,
		memberSegments,
		membersOf,
		membershipFailureMessage,
		membershipFailureTitle,
		membershipRoles,
		removalFailureFor,
		roleFailureFor,
		roleLabels,
		roleNotes,
		searchDebounceMs,
		segmentFrom,
		segmentLabels,
		type MemberAction,
		type MemberListing,
		type MemberPaging,
		type MemberRemoval,
		type MemberSegment,
		type Membership,
		type MembershipFailure,
		type MembershipNotice,
		type MembershipRole,
	} from "#lib/workspace/members.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { membersPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	type Accumulated = { source: MemberListing; members: Membership[]; nextCursor?: string };

	let { data }: PageProps = $props();

	let unlinked = $state<string[]>([]);
	let unlinking = $state("");

	const linked = $derived(
		new Set((data.linked ?? []).filter((accountId) => !unlinked.includes(accountId)))
	);

	const preview = $derived(
		import.meta.env.DEV ? membersPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	let accumulated = $state.raw<Accumulated | null>(null);
	let localPaging = $state<MemberPaging>({ kind: "idle" });
	let localRemoval = $state<MemberRemoval>({ kind: "closed" });
	let localAction = $state<MemberAction>({ kind: "idle" });
	let localFailure = $state<MembershipFailure | null>(null);
	let localNotice = $state<MembershipNotice | null>(null);
	let reassignTo = $state("");
	let announcement = $state("");

	let draft = $state(page.url.searchParams.get("q") ?? "");
	let pushed = page.url.searchParams.get("q") ?? "";
	let debounce: ReturnType<typeof setTimeout> | undefined;

	const slug = $derived(page.params.workspace ?? "");
	const invitePath = $derived(
		withSlot(`/invite-teammates?workspace=${slug}`, page.data.acting?.slot ?? null)
	);
	const workspace = $derived(data.workspace);
	const viewerId = $derived(preview?.viewerId ?? data.member.id);
	const committed = $derived(page.url.searchParams.get("q") ?? "");

	const segment = $derived<MemberSegment>(
		preview?.segment ?? segmentFrom(page.url.searchParams.get("kind"))
	);
	const agentsPath = $derived(workspacePath(slug, "/settings/agents"));
	const clearSearchPath = $derived(
		workspacePath(slug, `/settings/members${segment === "agents" ? "?kind=agents" : ""}`)
	);

	const base = $derived<MemberListing>(preview?.listing ?? data.listing);
	const listing = $derived<MemberListing>(
		accumulated && accumulated.source === base && base.kind === "results"
			? { kind: "results", members: accumulated.members, nextCursor: accumulated.nextCursor }
			: base
	);

	const members = $derived(membersOf(listing));
	const paging = $derived<MemberPaging>(preview?.paging ?? localPaging);
	const action = $derived<MemberAction>(preview?.action ?? localAction);
	const failure = $derived<MembershipFailure | null>(preview?.failure ?? localFailure);
	const notice = $derived<MembershipNotice | null>(preview?.notice ?? localNotice);
	const busy = $derived(action.kind !== "idle" || localRemoval.kind === "removing");

	let revokedTokens = $state<string[]>([]);
	let revokingToken = $state<string | null>(null);

	const tokens = $derived(
		data.tokens?.filter((owned) => !revokedTokens.includes(owned.token.id)) ?? null
	);

	async function revokeToken(tokenId: string) {
		revokingToken = tokenId;

		try {
			const { error } = await api.DELETE("/workspaces/{workspaceId}/tokens/{tokenId}", {
				params: { path: { workspaceId: workspace.id, tokenId } },
			});

			if (!error) revokedTokens = [...revokedTokens, tokenId];
		} finally {
			revokingToken = null;
		}
	}

	const removalId = $derived(page.url.searchParams.get("remove"));
	const removal = $derived<MemberRemoval>(preview?.removal ?? localRemoval);
	const removalMember = $derived("member" in removal ? removal.member : null);

	const selected = $derived(
		removalId ? undefined : members.find((member) => member.accountId === page.url.searchParams.get("section"))
	);
	let roleFilter = $state<MembershipRole | "all">("all");
	let reverse = $state(false);
	const visible = $derived.by(() => {
		const rows = members.filter((member) => removalId || roleFilter === "all" || member.role === roleFilter);
		rows.sort((left, right) => memberName(left).localeCompare(memberName(right), "en"));
		return reverse ? rows.reverse() : rows;
	});
	const directoryInView = $derived(members.some(isDirectoryManaged));

	$effect(() => {
		if (committed === pushed) return;

		pushed = committed;
		draft = committed;
	});

	$effect(() => () => clearTimeout(debounce));

	$effect(() => {
		const id = removalId;

		if (!id) {
			localRemoval = { kind: "closed" };
			reassignTo = "";

			return;
		}

		if (localRemoval.kind !== "closed" && "accountId" in localRemoval && localRemoval.accountId === id) {
			return;
		}

		if (removalMember?.accountId === id) return;

		openRemoval(id);
	});

	async function commit(value: string) {
		pushed = value;

		const next = new URL(page.url.href);

		if (value) next.searchParams.set("q", value);
		else next.searchParams.delete("q");

		next.searchParams.delete("remove");

		await goto(next, { replace: true, reset: false });
	}

	async function chooseSegment(value: string) {
		roleFilter = "all";
		const next = new URL(page.url.href);

		if (value === "agents") next.searchParams.set("kind", "agents");
		else next.searchParams.delete("kind");

		next.searchParams.delete("remove");
		next.searchParams.delete("section");

		await goto(next, { reset: false });
	}

	function type(value: string) {
		draft = value;
		clearTimeout(debounce);
		debounce = setTimeout(() => commit(value), searchDebounceMs);
	}

	function flush(event: KeyboardEvent) {
		if (event.key !== "Enter") return;

		event.preventDefault();
		clearTimeout(debounce);
		commit(draft);
	}

	async function loadMore() {
		if (listing.kind !== "results" || !listing.nextCursor) return;

		localPaging = { kind: "loading" };

		try {
			const { data: next } = await api.GET("/workspaces/{workspaceId}/members", {
				params: {
					path: { workspaceId: workspace.id },
					query: {
						query: committed || undefined,
						limit: memberPageSize,
						cursor: listing.nextCursor,
						kind: kindsFor(segment),
					},
				},
			});

			if (!next) {
				localPaging = { kind: "unavailable" };

				return;
			}

			accumulated = {
				source: base,
				members: [...members, ...next.members],
				nextCursor: next.nextCursor,
			};
			localPaging = { kind: "idle" };
			announcement = copy.loaded(next.members.length);
		} catch {
			localPaging = { kind: "unavailable" };
		}
	}

	function replace(next: Membership[]) {
		accumulated = {
			source: base,
			members: next,
			nextCursor: listing.kind === "results" ? listing.nextCursor : undefined,
		};
	}

	async function changeRole(member: Membership, role: MembershipRole) {
		if (role === member.role) return;

		localAction = { kind: "changing_role", accountId: member.accountId };
		localFailure = null;
		localNotice = null;

		try {
			const { data: updated, error } = await api.PATCH(
				"/workspaces/{workspaceId}/members/{accountId}",
				{
					params: { path: { workspaceId: workspace.id, accountId: member.accountId } },
					body: { role },
				}
			);

			if (updated) {
				replace(members.map((row) => (row.accountId === updated.accountId ? updated : row)));
				localNotice = { kind: "role_changed", name: memberName(updated), role };
				announcement = `${memberName(updated)} is now ${roleLabels[role]}.`;

				return;
			}

			localFailure = roleFailureFor(error, member);
		} catch {
			localFailure = { kind: "unavailable" };
		} finally {
			localAction = { kind: "idle" };
		}
	}

	async function changeAuditAccess(member: Membership, reads: boolean) {
		localAction = { kind: "changing_role", accountId: member.accountId };
		localFailure = null;
		localNotice = null;

		try {
			const { data: updated, error } = await api.PUT(
				"/workspaces/{workspaceId}/members/{accountId}/audit-access",
				{
					params: { path: { workspaceId: workspace.id, accountId: member.accountId } },
					body: { readsAudit: reads },
				}
			);

			if (updated) {
				replace(members.map((row) => (row.accountId === updated.accountId ? updated : row)));
				announcement = reads
					? `${memberName(updated)} can read the audit log.`
					: `${memberName(updated)} can no longer read the audit log.`;

				return;
			}

			localFailure = roleFailureFor(error, member);
		} catch {
			localFailure = { kind: "unavailable" };
		} finally {
			localAction = { kind: "idle" };
		}
	}

	async function openRemoval(accountId: string) {
		const known = members.find((row) => row.accountId === accountId);

		if (!known) {
			localRemoval = { kind: "not_in_view", accountId };

			return;
		}

		localRemoval = { kind: "loading", accountId };

		try {
			const { data: preflight } = await api.GET(
				"/workspaces/{workspaceId}/members/{accountId}/removal",
				{ params: { path: { workspaceId: workspace.id, accountId } } }
			);

			if (!preflight) {
				localRemoval = { kind: "unavailable", accountId };

				return;
			}

			localRemoval = {
				kind: "ready",
				member: preflight.member,
				teams: preflight.teams,
				soleAdmin: preflight.soleAdmin,
			};
		} catch {
			localRemoval = { kind: "unavailable", accountId };
		}
	}

	async function unlinkProvider(member: Membership) {
		unlinking = member.accountId;
		localFailure = null;
		localNotice = null;

		try {
			const { error } = await api.DELETE(
				"/workspaces/{workspaceId}/sso/identities/{accountId}",
				{ params: { path: { workspaceId: workspace.id, accountId: member.accountId } } }
			);

			if (error) {
				localFailure = { kind: "unavailable" };

				return;
			}

			unlinked = [...unlinked, member.accountId];
			announcement = `${memberName(member)} was unlinked from the provider.`;
		} catch {
			localFailure = { kind: "unavailable" };
		} finally {
			unlinking = "";
		}
	}

	async function confirmRemoval() {
		if (removal.kind !== "ready") return;

		const member = removal.member;
		const target = members.find((row) => row.accountId === reassignTo);

		localRemoval = { ...removal, kind: "removing" };
		localFailure = null;
		localNotice = null;

		try {
			const { error } = await api.DELETE("/workspaces/{workspaceId}/members/{accountId}", {
				params: {
					path: { workspaceId: workspace.id, accountId: member.accountId },
					query: reassignTo ? { reassignTo } : {},
				},
			});

			if (error) {
				localFailure = removalFailureFor(error, member);
				localRemoval = { ...removal, kind: "ready" };

				return;
			}

			replace(members.filter((row) => row.accountId !== member.accountId));
			localNotice = {
				kind: "removed",
				name: memberName(member),
				reassigned: target ? memberName(target) : null,
			};
			announcement = `${memberName(member)} was removed.`;
			await closeRemoval();
		} catch {
			localFailure = { kind: "unavailable" };
			localRemoval = { ...removal, kind: "ready" };
		}
	}

	async function closeRemoval() {
		const next = new URL(page.url.href);
		next.searchParams.delete("remove");

		await goto(next, { replace: true, reset: false });
	}

	function removeHref(member: Membership): string {
		const next = new URL(page.url.href);
		next.searchParams.set("remove", member.accountId);

		return `${next.pathname}${next.search}`;
	}

	const copy = $derived(
		segment === "agents"
			? {
					searchLabel: "Search agents and integrations",
					searchPlaceholder: "Search agents",
					emptyTitle: "No agents or integrations yet",
					emptyDescription: `Nothing machine-run reaches ${workspace.name}.`,
					noMatchesTitle: "No matching agent or integration",
					noMatchesDescription: (query: string) =>
						`Nothing machine-run in ${workspace.name} matches “${query}”.`,
					loadMore: "Load more agents",
					loaded: (count: number) => `${count} more loaded.`,
					end: "That’s everything machine-run.",
				}
			: {
					searchLabel: "Search people",
					searchPlaceholder: "Search members",
					emptyTitle: "No people yet",
					emptyDescription: `Invite the first person to ${workspace.name}.`,
					noMatchesTitle: "No matching people",
					noMatchesDescription: (query: string) =>
						`Nobody in ${workspace.name} matches “${query}”.`,
					loadMore: "Load more people",
					loaded: (count: number) => `${count} more people loaded.`,
					end: "That’s everyone.",
				}
	);

	function rowLocked(member: Membership): boolean {
		return busy || isDirectoryManaged(member) || member.accountId === viewerId;
	}
</script>

<svelte:head><title>Members · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Members"
	description="People, roles and access"
	meta={hasMore(listing) ? `${members.length}+` : String(members.length)}
>
	{#snippet actions()}
		{#if segment === "agents"}
			<Button size="sm" href={agentsPath}>Manage agents</Button>
		{:else}
			<Button href={invitePath}><Chisel name="invite" />Invite people</Button>
		{/if}
	{/snippet}

	{#snippet toolbar()}
		<Tabs.Root value={segment} onValueChange={chooseSegment} class="gap-0">
			<Tabs.List variant="line" class="w-full justify-start overflow-x-auto px-0">
				{#each memberSegments as option (option)}
					<Tabs.Trigger value={option} class="flex-none">{segmentLabels[option]}</Tabs.Trigger>
				{/each}
			</Tabs.List>
		</Tabs.Root>
	{/snippet}
	<p class="sr-only" aria-live="polite" aria-atomic="true">{announcement}</p>

	{#if notice}
		<Alert.Root variant="success">
			<Stitch />
			{#if notice.kind === "role_changed"}
				<Alert.Title>{notice.name} is now {roleLabels[notice.role]}</Alert.Title>
				<Alert.Description>They see the change the next time they load a page.</Alert.Description>
			{:else}
				<Alert.Title>{notice.name} was removed from {workspace.name}</Alert.Title>
				<Alert.Description>
					{notice.reassigned
						? `Their work is now assigned to ${notice.reassigned}.`
						: "Nothing was reassigned."}
				</Alert.Description>
			{/if}
		</Alert.Root>
	{/if}

	{#if failure}
		<Notice variant="destructive" title={membershipFailureTitle(failure)}>
			{membershipFailureMessage(failure)}
		</Notice>
	{/if}

	{#if selected}
		<DirectoryBack label={segment === "agents" ? "All agents and integrations" : "All members"} href={settingsDetailHref(page.url)} />
		<SectionPanel>
			{@const member = selected}
			<div class="flex flex-wrap items-center gap-3">
				<PersonAvatar accountId={member.accountId} name={memberName(member)} />
				<div class="flex min-w-0 flex-1 flex-col gap-1">
					<Heading>{memberName(member)}</Heading>
					{#if member.email}<SupportingText class="wrap-anywhere">{member.email}</SupportingText>{/if}
				</div>
				{#if member.kind === "agent"}
					<Tag name="Agent" />
				{:else if member.kind === "integration"}
					<Tag name="Integration" />
				{/if}
				{#if member.accountId === viewerId}<Tag name="You" />{/if}
				{#if isDirectoryManaged(member)}<Tag name="Directory" />{/if}
				{#if isDeactivated(member)}<Tag name="Deactivated" />{/if}
			</div>
			<div class="flex flex-wrap items-center gap-3">
				<div class="flex min-w-0 flex-[1_1_15rem] flex-col gap-1">
					<Heading as="h3" size="label">Workspace role</Heading>
					<SupportingText>{roleNotes[member.role]}</SupportingText>
				</div>
				<div class="w-40">
					<Select.Root
						type="single"
						value={member.role}
						disabled={rowLocked(member)}
						onValueChange={(value) => changeRole(member, value as MembershipRole)}
					>
						<Select.Trigger aria-label="Role for {memberName(member)}">{roleLabels[member.role]}</Select.Trigger>
						<Select.Content>
							{#each membershipRoles as role (role)}
								<Select.Item value={role} label={roleLabels[role]}>{roleLabels[role]}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
			</div>
			{#if !machine(member.kind)}
				<div class="flex items-center justify-between gap-5">
					<div class="flex flex-col gap-1">
						<Heading as="h3" size="label">Audit log access</Heading>
						<SupportingText>Allow this person to read the workspace audit log independently of their role.</SupportingText>
					</div>
					<Switch
						checked={member.readsAudit ?? false}
						disabled={busy}
						onCheckedChange={(checked) => changeAuditAccess(member, checked)}
						aria-label="Audit log access for {memberName(member)}"
					/>
				</div>
			{/if}
			<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
				<Metadata size="label">
					<time datetime={member.joinedAt}>{joinedOn(member.joinedAt, workspace.timezone)}</time>
				</Metadata>
				<Metadata size="label">{lastActive(member.lastActiveAt, data.now, workspace.timezone)}</Metadata>
				{#if linked.has(member.accountId)}
					<Metadata size="label">Linked to your provider</Metadata>
					<Button
						variant="link"
						size="inline"
						disabled={unlinking === member.accountId}
						onclick={() => unlinkProvider(member)}
					>
						{unlinking === member.accountId ? "Unlinking" : "Unlink"}
					</Button>
				{:else if authMethodLabel(member.lastAuthMethod)}
					<Metadata size="label">{authMethodLabel(member.lastAuthMethod)}</Metadata>
				{/if}
			</div>
			{#if member.accountId !== viewerId}
				<Button
					variant="secondary"
					size="sm"
					class="self-start"
					disabled={busy || isDirectoryManaged(member)}
					aria-label="Remove {memberName(member)} from {workspace.name}"
					href={removeHref(member)}
				>
					Remove from workspace
				</Button>
			{/if}
		</SectionPanel>
	{:else}
		<section class="flex flex-col gap-4">
			<div class="flex items-center gap-2" role="search">
				<InputGroup.Root>
					<InputGroup.Addon><Chisel name="search" aria-hidden="true" /></InputGroup.Addon>
					<InputGroup.Input
						id="member-search"
						type="search"
						aria-label={copy.searchLabel}
						enterkeyhint="search"
						autocapitalize="none"
						spellcheck="false"
						placeholder={copy.searchPlaceholder}
						disabled={busy}
						value={draft}
						oninput={(event) => type(event.currentTarget.value)}
						onkeydown={flush}
					/>
				</InputGroup.Root>
				<div class="w-28 shrink-0 sm:w-40">
					<Select.Root type="single" bind:value={roleFilter} disabled={busy || !!removalId}>
						<Select.Trigger aria-label="Filter by role">
							{roleFilter === "all" ? "All roles" : roleLabels[roleFilter]}
						</Select.Trigger>
						<Select.Content>
							<Select.Item value="all" label="All roles">All roles</Select.Item>
							{#each membershipRoles as role (role)}
								<Select.Item value={role} label={roleLabels[role]}>{roleLabels[role]}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
				<Button
					variant="secondary"
					size="icon"
					aria-label="Reverse order"
					title="Reverse order"
					aria-pressed={reverse}
					onclick={() => (reverse = !reverse)}
				>
					{#if reverse}<Descending />{:else}<Ascending />{/if}
				</Button>
			</div>

			{#if listing.kind === "loading"}
				<ul class="flex flex-col gap-px" aria-busy="true" aria-label="Loading the list">
					{#each [0, 1, 2] as row (row)}
						<li class="flex h-14 items-center gap-3 px-3">
							<Skeleton class="size-8 shrink-0" />
							<div class="flex flex-1 flex-col gap-2">
								<Skeleton class="h-3 w-36" />
								<Skeleton class="h-2.5 w-52 max-w-full" />
							</div>
						</li>
					{/each}
				</ul>
			{:else if listing.kind === "unavailable"}
				<LoadFailure resource="workspace members" retry />
			{:else if listing.kind === "empty"}
				<Empty.Root>
					<Empty.Media variant="icon">
						{#if segment === "agents"}
							<Chisel name="agents" />
						{:else}
							<UserRound aria-hidden="true" />
						{/if}
					</Empty.Media>
					<Empty.Header>
						<Empty.Title>{copy.emptyTitle}</Empty.Title>
						<Empty.Description>{copy.emptyDescription}</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						{#if segment === "agents"}
							<Button size="sm" href={agentsPath}>Register an agent</Button>
						{:else}
							<Button size="sm" href={invitePath}>Invite people</Button>
						{/if}
					</Empty.Content>
				</Empty.Root>
			{:else if listing.kind === "no_matches"}
				<Empty.Root>
					<Empty.Media variant="icon">
						{#if segment === "agents"}
							<Chisel name="agents" />
						{:else}
							<UserRound aria-hidden="true" />
						{/if}
					</Empty.Media>
					<Empty.Header>
						<Empty.Title>{copy.noMatchesTitle}</Empty.Title>
						<Empty.Description>{copy.noMatchesDescription(listing.query)}</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<Button variant="secondary" size="sm" href={clearSearchPath}>Clear search</Button>
					</Empty.Content>
				</Empty.Root>
			{:else}
				<RowGroup as="ul">
					{#each visible as member (member.accountId)}
						<li>
							{#if removalId === member.accountId && removal.kind !== "closed"}
								<div class="flex flex-col gap-3 bg-paper-2 px-3 py-3" role="group">
									{#if removal.kind === "loading"}
										<SupportingText>Checking what this would affect…</SupportingText>
									{:else if removal.kind === "unavailable"}
										<p class="text-sm text-destructive">
											We could not check what removing {memberName(member)} would affect.
										</p>
										<div>
											<Button variant="ghost" size="sm" onclick={closeRemoval}>Cancel</Button>
										</div>
									{:else if removalMember}
										<Heading as="h3" size="label">
											Remove {memberName(removalMember)} from {workspace.name}?
										</Heading>

										{#if "soleAdmin" in removal && removal.soleAdmin}
											<p class="text-sm leading-normal text-destructive text-pretty">
												{memberName(removalMember)} is the only admin. A workspace always needs one,
												so this cannot go ahead until someone else is made an admin.
											</p>
										{:else}
											<SupportingText>
												They lose access immediately. You can invite them back at any time.
											</SupportingText>
										{/if}

										{#if "teams" in removal && removal.teams.length > 0}
											<div class="flex flex-col gap-1.5">
												<SupportingText>
													They are on {removal.teams.length} team{removal.teams.length === 1
														? ""
														: "s"}. Removing them from {workspace.name} takes them out of all of
													them.
												</SupportingText>
												<ul class="flex flex-wrap gap-x-3 gap-y-1">
													{#each removal.teams as team (team.id)}
														<li class="flex items-center gap-1.5">
															<TeamKey key={team.key} />
															<Metadata size="label">{team.name}</Metadata>
														</li>
													{/each}
												</ul>
											</div>
										{/if}

										{#if members.length > 1}
											<div class="flex flex-col gap-1.5">
												<span class="text-sm font-medium text-ink-900">Give their work to</span>
												<Select.Root
													type="single"
													value={reassignTo}
													disabled={busy}
													onValueChange={(value) => (reassignTo = value)}
												>
													<Select.Trigger aria-label="Reassign the work of {memberName(removalMember)}">
														{members.find((row) => row.accountId === reassignTo)
															? memberName(members.find((row) => row.accountId === reassignTo)!)
															: "Leave it unassigned"}
													</Select.Trigger>
													<Select.Content>
														{#each members.filter((row) => row.accountId !== removalMember.accountId) as candidate (candidate.accountId)}
															<Select.Item
																value={candidate.accountId}
																label={memberName(candidate)}
															>
																{memberName(candidate)}
															</Select.Item>
														{/each}
													</Select.Content>
												</Select.Root>
											</div>
										{/if}

										<div class="flex flex-wrap gap-2">
											<Button variant="destructive" disabled={busy} onclick={confirmRemoval}>
												{removal.kind === "removing"
													? "Removing"
													: reassignTo
														? "Remove and reassign"
														: "Remove without reassigning"}
											</Button>
											<Button variant="ghost" disabled={busy} onclick={closeRemoval}>Cancel</Button>
										</div>
									{/if}
								</div>
							{:else}
								<DirectoryRow
									title={memberName(member)}
									description={member.email || authMethodLabel(member.lastAuthMethod) || lastActive(member.lastActiveAt, data.now, workspace.timezone)}
									href={settingsDetailHref(page.url, member.accountId)}
								>
									{#snippet leading()}
										<PersonAvatar accountId={member.accountId} name={memberName(member)} />
									{/snippet}
									{#snippet trailing()}
										<span class="hidden min-w-0 gap-1 sm:flex">
											{#if member.accountId === viewerId}<Tag name="You" />{/if}
											{#if isDirectoryManaged(member)}<Tag name="Directory" />{/if}
											{#if isDeactivated(member)}<Tag name="Deactivated" />{/if}
											{#if member.kind === "agent"}<Tag name="Agent" />{/if}
											{#if member.kind === "integration"}<Tag name="Integration" />{/if}
										</span>
										<Metadata size="label">{roleLabels[member.role]}</Metadata>
									{/snippet}
								</DirectoryRow>
							{/if}
						</li>
					{:else}
						<li class="flex flex-wrap items-center justify-between gap-2 p-4">
							<SupportingText>No matching roles in the loaded members.</SupportingText>
							<Button size="sm" variant="secondary" onclick={() => (roleFilter = "all")}>Clear filter</Button>
						</li>
					{/each}
				</RowGroup>

				{#if removalId && removal.kind === "not_in_view"}
					<SupportingText>
						That person is not in this list. Search for them by name or email, then remove them
						from their row.
					</SupportingText>
				{/if}

				{#if hasMore(listing)}
					<div class="flex flex-col gap-1.5">
						<div>
							<Button
								variant="secondary"
								disabled={busy || paging.kind === "loading"}
								onclick={loadMore}
							>
								{paging.kind === "loading" ? "Loading" : copy.loadMore}
							</Button>
						</div>
						{#if paging.kind === "unavailable"}
							<p class="text-sm text-destructive">
								We could not load any more. Wait a moment and try again.
							</p>
						{/if}
					</div>
				{:else}
					<SupportingText>
						{committed ? `That’s everything matching “${committed}”.` : copy.end}
					</SupportingText>
				{/if}
			{/if}
		</section>

		<div class="flex flex-col gap-1">
			<Heading>Roles</Heading>
			<dl class="flex flex-col gap-0.5">
				{#each membershipRoles as role (role)}
					<div class="flex flex-wrap gap-x-2 text-sm leading-normal">
						<dt class="font-medium text-ink-900">{roleLabels[role]}</dt>
						<dd class="min-w-0 flex-1 text-muted-foreground text-pretty">{roleNotes[role]}</dd>
					</div>
				{/each}
			</dl>
			<SupportingText>
				Audit log access is separate from the workspace role. Even admins need explicit access.
			</SupportingText>
			{#if directoryInView}
				<SupportingText>
					Accounts marked Directory are provisioned by your identity provider. Change their role
					there.
				</SupportingText>
			{/if}
			{#if segment === "agents"}
				<SupportingText>
					This is the workspace role each agent and integration account holds. Registering an
					agent, its scopes and its credential live under
					<Button href={agentsPath} variant="link" size="inline">Agents</Button>.
				</SupportingText>
			{/if}
		</div>

		{#if tokens}
			<section class="flex flex-col gap-3">
				<div class="flex flex-col gap-1">
					<Heading>
						API tokens reaching {workspace.name}
					</Heading>
					<SupportingText>
						A token acts for the person who minted it and carries only what they may do. Revoking
						one here stops it everywhere at once.
					</SupportingText>
				</div>

				{#if tokens.length === 0}
					<SupportingText>
						No tokens reach this workspace.
					</SupportingText>
				{:else}
					<RowGroup as="ul">
						{#each tokens as owned (owned.token.id)}
							<li
								class="flex flex-col gap-2 border-b border-line-subtle p-3 last:border-b-0 sm:flex-row sm:items-start sm:justify-between"
							>
								<div class="flex min-w-0 flex-col gap-1.5">
									<div class="flex items-center gap-2">
										<Plug class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
										<span class="truncate text-sm text-ink-900">{owned.token.name}</span>
									</div>
									<SupportingText size="caption">
										Acts for {owned.ownerName} &lt;{owned.ownerEmail}&gt;
									</SupportingText>
									<div class="flex flex-wrap gap-1">
										{#each owned.token.scopes as scope (scope)}
											<Tag name={scope} />
										{/each}
									</div>
								</div>
								<div class="flex-none">
									<Button
										variant="secondary"
										size="sm"
										disabled={busy || revokingToken === owned.token.id}
										onclick={() => revokeToken(owned.token.id)}
									>
										{revokingToken === owned.token.id ? "Revoking…" : "Revoke"}
									</Button>
								</div>
							</li>
						{/each}
					</RowGroup>
				{/if}
			</section>
		{/if}
	{/if}
</SettingsPage>
