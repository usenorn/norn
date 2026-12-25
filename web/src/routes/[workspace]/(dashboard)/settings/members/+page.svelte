<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { z } from "zod";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { navigating, page } from "$app/state";
	import UserRound from "@lucide/svelte/icons/user-round";
	import Ascending from "@lucide/svelte/icons/arrow-down-az";
	import Descending from "@lucide/svelte/icons/arrow-up-za";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import DirectoryBack from "#lib/settings/directory-back.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import { settingsDetailHref } from "#lib/settings/navigation.js";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import { Switch } from "#lib/components/ui/switch/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import * as Tabs from "#lib/components/ui/tabs/index.js";
	import Tag from "#lib/components/norn/tag.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as InputGroup from "#lib/components/ui/input-group/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { withSlot } from "#lib/account/accounts.js";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine, retryLine } from "#lib/api/attempt.js";
	import { Further } from "#lib/api/further.svelte.js";
	import { keys } from "#lib/api/keys.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadMore from "#lib/components/norn/load-more.svelte";
	import { Spinner } from "#lib/components/ui/spinner/index.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import MemberRemovalPanel from "#lib/workspace/member-removal.svelte";
	import { foundMember } from "#lib/workspace/member.remote.js";
	import MemberTokens from "#lib/workspace/member-tokens.svelte";
	import {
		authMethodLabel,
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
		membershipFailureLine,
		membershipRoles,
		removalFailureFor,
		roleFailureFor,
		roleLabels,
		roleNotes,
		searchDebounceMs,
		segmentFrom,
		segmentLabels,
		withMember,
		withoutMember,
		type ChangeMemberRoleProblem,
		type FoundMember,
		type MemberListing,
		type MemberRemoval,
		type MemberRows,
		type MemberSegment,
		type Membership,
		type MembershipRole,
		type RemoveMemberProblem,
	} from "#lib/workspace/members.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { membersPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const edits = new SettingEdits<MemberRows>(async () => {
		await Promise.all([invalidate(keys.members(data.workspace.id)), asked?.refresh()]);
	});

	let unlinked = $state.raw<{ over: string[]; accountIds: string[] } | null>(null);
	let unlinking = $state.raw<Membership | null>(null);
	let unlinkOpen = $state(false);

	const linked = $derived(
		data.linked.filter((id) => unlinked?.over !== data.linked || !unlinked.accountIds.includes(id))
	);

	const preview = $derived(
		import.meta.env.DEV ? membersPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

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

	const arrivingAt = $derived(
		navigating.to && !navigating.shallow && navigating.to.url.pathname === page.url.pathname
			? navigating.to.url.searchParams
			: null
	);
	const loadedSegment = $derived(preview?.segment ?? segmentFrom(page.url.searchParams.get("kind")));
	const segment = $derived<MemberSegment>(
		arrivingAt ? segmentFrom(arrivingAt.get("kind")) : loadedSegment
	);
	const switching = $derived(segment !== loadedSegment);
	const searching = $derived(arrivingAt !== null && (arrivingAt.get("q") ?? "") !== committed);
	const agentsPath = $derived(workspacePath(slug, "/settings/agents"));
	const clearSearchPath = $derived(
		workspacePath(slug, `/settings/members${segment === "agents" ? "?kind=agents" : ""}`)
	);

	const listing = $derived<MemberListing>(
		switching ? { kind: "loading" } : (preview?.listing ?? data.listing)
	);
	const source = $derived<MemberListing>(preview?.listing ?? data.listing);

	const further = new Further<Membership>(() => ({
		source,
		scope: `${loadedSegment}:${committed}`,
		nextCursor: source.kind === "results" ? source.nextCursor : undefined,
		read: readMore,
		keyOf: (member) => member.accountId,
	}));

	const selectedId = $derived(preview?.selected ?? page.url.searchParams.get("section"));
	const held = $derived(further.after(membersOf(source)));
	const known = $derived(data.members.find((member) => member.accountId === selectedId) ?? null);
	const lookedUp = $derived(
		selectedId !== null && !known && !held.some((member) => member.accountId === selectedId)
	);
	const askable = $derived(lookedUp && z.uuid().safeParse(selectedId).success);
	const asked = $derived(
		askable && selectedId
			? foundMember({ workspaceId: data.workspace.id, accountId: selectedId })
			: null
	);
	const found = $derived<FoundMember | null>(
		lookedUp && !askable
			? { kind: "nobody" }
			: asked?.error
				? { kind: "unavailable" }
				: (asked?.current ?? null)
	);
	const loaded = $derived<MemberRows>({
		members: held,
		elsewhere: known ?? (found?.kind === "member" ? found.member : null),
	});
	const rows = $derived(edits.over(loaded));
	const members = $derived(rows.members);
	const morePages = $derived(preview?.paging !== undefined || further.nextCursor !== undefined);

	let removedId = $state<string | null>(null);

	const leavingId = $derived((arrivingAt ?? page.url.searchParams).get("remove"));
	const removal = $derived.by<MemberRemoval>(() => {
		if (preview?.removal) return preview.removal;
		if (arrivingAt?.get("remove") && leavingId !== page.url.searchParams.get("remove")) {
			return { kind: "loading", accountId: arrivingAt.get("remove")! };
		}

		return leavingId && leavingId !== removedId ? data.removal : { kind: "closed" };
	});
	const removalId = $derived(
		removal.kind === "closed"
			? null
			: "member" in removal
				? removal.member.accountId
				: removal.accountId
	);

	const selected = $derived(
		removalId
			? undefined
			: (members.find((member) => member.accountId === selectedId) ??
				(rows.elsewhere?.accountId === selectedId ? rows.elsewhere : undefined))
	);
	let roleFilter = $state<MembershipRole | "all">("all");
	let reverse = $state(false);
	const visible = $derived.by(() => {
		const kept = members.filter((member) => member.accountId === removalId || roleFilter === "all" || member.role === roleFilter);
		kept.sort((left, right) => memberName(left).localeCompare(memberName(right), "en"));
		return reverse ? kept.reverse() : kept;
	});
	const directoryInView = $derived(members.some(isDirectoryManaged));

	$effect(() => {
		if (committed === pushed) return;

		pushed = committed;
		draft = committed;
	});

	$effect(() => () => clearTimeout(debounce));

	$effect(() => {
		if (preview?.notice) showSuccess(preview.notice);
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

	async function readMore(cursor: string) {
		const outcome = await attempt({
			run: () =>
				api.GET("/workspaces/{workspaceId}/members", {
					params: {
						path: { workspaceId: workspace.id },
						query: {
							query: committed || undefined,
							limit: memberPageSize,
							cursor,
							kind: kindsFor(loadedSegment),
						},
					},
				}),
		});

		return outcome.kind === "done"
			? { rows: outcome.value.members, nextCursor: outcome.value.nextCursor }
			: null;
	}

	function keepBeyondFirstPage(accountId: string, apply: (rows: Membership[]) => Membership[]) {
		if (!membersOf(source).some((member) => member.accountId === accountId)) further.change(apply);
	}

	const changed = (accountId: string, change: Partial<Membership>) => (rows: Membership[]) =>
		rows.map((held) => (held.accountId === accountId ? { ...held, ...change } : held));

	async function changeRole(member: Membership, role: MembershipRole) {
		if (role === member.role) return;

		const { accountId } = member;
		const line = await edits.perform({
			control: `role:${accountId}`,
			loaded: () => loaded,
			change: (value) => withMember(value, accountId, (held) => ({ ...held, role })),
			run: () =>
				api.PATCH("/workspaces/{workspaceId}/members/{accountId}", {
					params: { path: { workspaceId: workspace.id, accountId } },
					body: { role },
				}),
			confirmed: (updated) => (value) =>
				withMember(value, accountId, (held) => ({ ...held, ...updated })),
			refused: (problem) =>
				membershipFailureLine(roleFailureFor(problem as ChangeMemberRoleProblem, member)),
		});

		if (line !== null) return;

		keepBeyondFirstPage(accountId, changed(accountId, { role }));
		showSuccess(`${memberName(member)} is now ${roleLabels[role]}`, {
			detail: "They see the change the next time they load a page.",
		});
	}

	async function changeAuditAccess(member: Membership, readsAudit: boolean) {
		const { accountId } = member;
		const line = await edits.perform({
			control: `audit:${accountId}`,
			loaded: () => loaded,
			change: (value) => withMember(value, accountId, (held) => ({ ...held, readsAudit })),
			run: () =>
				api.PUT("/workspaces/{workspaceId}/members/{accountId}/audit-access", {
					params: { path: { workspaceId: workspace.id, accountId } },
					body: { readsAudit },
				}),
			confirmed: (updated) => (value) =>
				withMember(value, accountId, (held) => ({ ...held, ...updated })),
			refused: () => `${memberName(member)}’s audit log access did not change. ${retryLine}`,
		});

		if (line !== null) return;

		keepBeyondFirstPage(accountId, changed(accountId, { readsAudit }));
		showSuccess(
			readsAudit
				? `${memberName(member)} can read the audit log.`
				: `${memberName(member)} can no longer read the audit log.`
		);
	}

	function askToUnlink(member: Membership) {
		unlinking = member;
		unlinkOpen = true;
	}

	async function unlinkProvider(): Promise<string | null> {
		if (!unlinking) return null;

		const member = unlinking;
		const outcome = await attempt({
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/sso/identities/{accountId}", {
					params: { path: { workspaceId: workspace.id, accountId: member.accountId } },
				}),
		});

		if (outcome.kind !== "done") {
			return outcomeLine(
				outcome,
				outcome.kind === "refused" && outcome.status === 403
					? membershipFailureLine({ kind: "forbidden" })
					: retryLine
			);
		}

		unlinked = {
			over: data.linked,
			accountIds: [
				...(unlinked?.over === data.linked ? unlinked.accountIds : []),
				member.accountId,
			],
		};
		showSuccess(`${memberName(member)} was unlinked from the provider.`);
		void invalidate(keys.memberAccess(workspace.id));

		return null;
	}

	async function remove(member: Membership): Promise<string | null> {
		const line = await edits.perform({
			control: "remove",
			loaded: () => loaded,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/members/{accountId}", {
					params: { path: { workspaceId: workspace.id, accountId: member.accountId } },
				}),
			confirmed: () => (value) => withoutMember(value, member.accountId),
			refused: (problem) =>
				membershipFailureLine(removalFailureFor(problem as RemoveMemberProblem, member)),
		});

		if (line !== null) return line;

		keepBeyondFirstPage(member.accountId, (rows) =>
			rows.filter((held) => held.accountId !== member.accountId)
		);
		removedId = member.accountId;
		showSuccess(`${memberName(member)} was removed from ${workspace.name}`);
		await closeRemoval();

		return null;
	}

	async function closeRemoval() {
		const next = new URL(page.url.href);
		next.searchParams.delete("remove");
		next.searchParams.delete("section");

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
					end: "That’s everyone.",
				}
	);

	function rowLocked(member: Membership): boolean {
		return isDirectoryManaged(member) || member.accountId === viewerId;
	}
</script>

<svelte:head><title>Members · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Members"
	description="People, roles and access"
	meta={morePages ? `${members.length}+` : String(members.length)}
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
				<div class="flex w-40 items-center gap-2">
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
				{#if preview?.changing || edits.saving(`role:${member.accountId}`)}
					<Spinner size={14} aria-label="Saving the role" />
				{/if}
			</div>
			<ControlFailure
				line={edits.failure(`role:${member.accountId}`) ??
					(preview?.failure ? membershipFailureLine(preview.failure) : null)}
			/>
			{#if !machine(member.kind)}
				<div class="flex items-center justify-between gap-5">
					<div class="flex flex-col gap-1">
						<Heading as="h3" size="label">Audit log access</Heading>
						<SupportingText>Allow this person to read the workspace audit log independently of their role.</SupportingText>
					</div>
					<Switch
						checked={member.readsAudit ?? false}
						onCheckedChange={(checked) => changeAuditAccess(member, checked)}
						aria-label="Audit log access for {memberName(member)}"
					/>
				</div>
				<ControlFailure line={edits.failure(`audit:${member.accountId}`)} />
			{/if}
			<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
				<Metadata size="label">
					<time datetime={member.joinedAt}>{joinedOn(member.joinedAt, workspace.timezone)}</time>
				</Metadata>
				<Metadata size="label">{lastActive(member.lastActiveAt, data.now, workspace.timezone)}</Metadata>
				{#if linked.includes(member.accountId)}
					<Metadata size="label">Linked to your provider</Metadata>
					<Button
						variant="link"
						size="inline"
						aria-label="Unlink {memberName(member)} from the provider"
						onclick={() => askToUnlink(member)}
					>
						Unlink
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
					disabled={isDirectoryManaged(member)}
					aria-label="Remove {memberName(member)} from {workspace.name}"
					href={removeHref(member)}
				>
					Remove from workspace
				</Button>
			{/if}
		</SectionPanel>
	{:else if selectedId && !removalId}
		<DirectoryBack label={segment === "agents" ? "All agents and integrations" : "All members"} href={settingsDetailHref(page.url)} />
		{#if found?.kind === "nobody"}
			<Notice variant="muted" title="That person is not here">
				They are not a member of {workspace.name}, or were removed since this link was made.
			</Notice>
		{:else if found?.kind === "unavailable"}
			<Notice variant="destructive" title="Couldn’t load this member">
				<Button variant="secondary" size="sm" loading={asked?.loading} onclick={() => asked?.refresh()}>
					Try again
				</Button>
			</Notice>
		{:else}
			<div class="flex items-center gap-3" aria-busy="true" aria-label="Loading this member">
				<Skeleton class="size-8 shrink-0" />
				<div class="flex flex-1 flex-col gap-2">
					<Skeleton class="h-3 w-36" />
					<Skeleton class="h-2.5 w-52 max-w-full" />
				</div>
			</div>
		{/if}
	{:else}
		<section class="flex flex-col gap-4">
			<div class="flex items-center gap-2" role="search">
				<InputGroup.Root>
					<InputGroup.Addon>
						{#if searching}
							<Spinner size={16} aria-label="Searching" />
						{:else}
							<Chisel name="search" aria-hidden="true" />
						{/if}
					</InputGroup.Addon>
					<InputGroup.Input
						id="member-search"
						type="search"
						aria-label={copy.searchLabel}
						enterkeyhint="search"
						autocapitalize="none"
						spellcheck="false"
						placeholder={copy.searchPlaceholder}
						value={draft}
						oninput={(event) => type(event.currentTarget.value)}
						onkeydown={flush}
					/>
				</InputGroup.Root>
				<div class="w-28 shrink-0 sm:w-40">
					<Select.Root type="single" bind:value={roleFilter} disabled={!!removalId}>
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

			{#if removal.kind !== "closed" && (listing.kind !== "results" || !members.some((member) => member.accountId === removalId))}
				{@render leaving(removal)}
			{/if}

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
				<div class={["motion-control", searching && "opacity-60"]} aria-busy={searching}>
					<RowGroup as="ul">
						{#each visible as member (member.accountId)}
							<li>
								{#if removalId === member.accountId && removal.kind !== "closed"}
									{@render leaving(removal)}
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
				</div>

				{#if morePages}
					<LoadMore
						loading={further.loading || preview?.paging === "loading"}
						failed={further.failed || preview?.paging === "unavailable"}
						onmore={() => further.more()}
					/>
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

		{#if data.tokens}
			<MemberTokens {workspace} tokens={data.tokens} />
		{/if}
	{/if}
</SettingsPage>

{#snippet leaving(removal: Exclude<MemberRemoval, { kind: "closed" }>)}
	<MemberRemovalPanel
		{removal}
		workspaceName={workspace.name}
		busy={preview?.removing}
		refused={preview?.failure ? membershipFailureLine(preview.failure) : null}
		onremove={remove}
		oncancel={closeRemoval}
	/>
{/snippet}

<ConfirmDialog
	bind:open={unlinkOpen}
	title="Unlink {unlinking ? memberName(unlinking) : ""} from the provider?"
	description="The next single sign-on starts a new link for them. Other ways they sign in are not affected."
	action="Unlink"
	onconfirm={unlinkProvider}
/>
