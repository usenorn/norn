<script lang="ts">
	import ThreadIcon from "#lib/components/norn/thread-icon.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { statesByTeam } from "#lib/team/states.js";
	import { provideCounts } from "#lib/workspace/counts.svelte.js";
	import { page } from "$app/state";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { keys } from "#lib/api/keys.js";
	import AccountSwitcher from "#lib/account/account-switcher.svelte";
	import { logoSource } from "#lib/workspace/logo.js";
	import SearchPalette from "#lib/search/search-palette.svelte";
	import RefreshNotice from "#lib/components/norn/refresh-notice.svelte";
	import StaleBanner from "#lib/realtime/stale-banner.svelte";
	import {
		invalidatedBy,
		pollWhileDegradedMs,
		polledKeys,
		provideRealtime,
	} from "#lib/realtime/connection.svelte.js";
	import ProviderRequired from "#lib/workspace/provider-required.svelte";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import { canCreateLabels } from "#lib/labels/create-label.js";
	import NewIssueDialog from "#lib/issues/deferred-new-issue-dialog.svelte";
	import { provideNewIssue } from "#lib/issues/new-issue.svelte.js";
	import { provideCommandTargets } from "#lib/command/scope.svelte.js";
	import { applyDensity, readDensity } from "#lib/layout/density.js";
	import { announceCreated, answerRefusal } from "#lib/issues/created-toast.js";
	import type { CreationOutcome } from "#lib/issues/creating.js";
	import { calendarDate } from "#lib/time.js";
	import ShortcutHelp from "#lib/shortcuts/shortcut-help.svelte";
	import { bindShortcuts, holdShortcuts, provideShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { isApplePlatform, keycap, shortcutOf } from "#lib/shortcuts/shortcuts.js";
	import { drainEarlyKeys } from "#lib/shortcuts/early-keys.js";
	import { destinations } from "#lib/shortcuts/destinations.js";
	import { bindRoam, provideRoam } from "#lib/shortcuts/roam/roam.svelte.js";
	import SidebarBranch from "#lib/components/norn/sidebar-branch.svelte";
	import SidebarItem from "#lib/components/norn/sidebar-item.svelte";
	import SidebarSection from "#lib/components/norn/sidebar-section.svelte";
	import WorkspaceMark from "#lib/components/norn/workspace-mark.svelte";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import {
		isCurrent,
		isExactly,
		mobileNav,
		primaryNav,
		workspacePath,
	} from "#lib/workspace/navigation.js";
	import { viewEntries, viewsPath } from "#lib/views/views.js";
	import { cyclePath } from "#lib/cycles/cycles.js";
	import { teamIssuesPath } from "#lib/issues/listing.js";
	import { teamPath, teamSettingsPath } from "#lib/team/teams.js";
	import { expansionCookie, toggledExpansion, writeExpanded } from "#lib/workspace/sidebar.js";
	import { untrack } from "svelte";
	import { cn } from "#lib/utils.js";
	import { panelBounds } from "#lib/layout/panels.js";
	import { providePanels } from "#lib/layout/panels.svelte.js";
	import ResizeHandle from "#lib/components/norn/resize-handle.svelte";
	import PanelLeft from "@lucide/svelte/icons/panel-left";
	import Keyboard from "@lucide/svelte/icons/keyboard";
	import { listReturn } from "#lib/issues/return-to-list.js";
	import { projectPath, projectsPath, teamProjectsPath } from "#lib/projects/projects.js";
	import type { LayoutProps } from "./$types";

	let { data, children }: LayoutProps = $props();

	const repairable = $derived(page.url.pathname.endsWith("/settings/authentication"));
	const narrowed = $derived(
		!repairable &&
			(import.meta.env.DEV && page.url.searchParams.get("state") === "provider_required"
				? true
				: data.narrowed)
	);

	const slug = $derived(data.workspace.slug);
	const workspaceContext = $derived({
		slug,
		name: data.workspace.name,
		logoUrl: logoSource(data.workspace.logoUrl, data.member.slot),
	});
	const pathname = $derived(page.url.pathname);
	const contextUrl = $derived.by(() => {
		const from = page.params.reference && listReturn(page.url, slug, "");
		return from ? new URL(from, page.url.href) : (page.shallow?.url ?? page.url);
	});
	const search = $derived(contextUrl.searchParams);
	const current = $derived((href: string) => isCurrent(contextUrl.pathname, contextUrl.searchParams, href));
	const exactly = $derived((href: string) => isExactly(pathname, href));

	let searching = $state(false);

	let opened = $state.raw<{ source: string[]; keys: string[] } | null>(null);

	const expanded = $derived(
		opened && opened.source === data.expanded ? opened.keys : data.expanded
	);

	function toggle(key: string) {
		const keys = toggledExpansion(expanded, key);

		opened = { source: data.expanded, keys };

		const name = expansionCookie(data.member.id, data.workspace.id);
		const year = 60 * 60 * 24 * 365;

		document.cookie = `${name}=${writeExpanded(keys)}; path=/; max-age=${year}; samesite=lax`;
	}

	const panels = providePanels(untrack(() => data.panels));
	const sidebar = panelBounds("sidebar");

	const realtime = provideRealtime();

	const workspaceId = $derived(data.workspace.id);
	const memberSlot = $derived(data.member.slot);

	$effect(() => {
		realtime.open(workspaceId, memberSlot);

		return () => realtime.close();
	});

	$effect(() => {
		const opened = workspaceId;

		return realtime.on((event) => realtime.refetch(...invalidatedBy(event, opened)));
	});

	$effect(() => {
		if (!realtime.degraded) return;

		const opened = workspaceId;
		const timer = setInterval(
			() => realtime.refetch(...polledKeys(opened)),
			pollWhileDegradedMs
		);

		return () => clearInterval(timer);
	});

	$effect(() => {
		const wake = () => {
			if (document.visibilityState === "visible") void realtime.flush();
		};

		document.addEventListener("visibilitychange", wake);

		return () => document.removeEventListener("visibilitychange", wake);
	});


	const shortcuts = provideShortcuts();
	const searchKeys = keycap(shortcutOf("search"), isApplePlatform());

	let helping = $state(false);

	bindRoam(provideRoam());

	const raising = provideNewIssue();
	const states = $derived(statesByTeam(data.states));

	provideCommandTargets();

	$effect(() => applyDensity(readDensity()));

	holdShortcuts(() => raising.open);

	function toggleSidebar() {
		if (panels.collapsed("sidebar")) panels.restore("sidebar");
		else panels.collapse("sidebar");
	}

	bindShortcuts({
		"toggle-sidebar": toggleSidebar,
		search: () => (searching = true),
		"search-find": () => (searching = true),
		help: () => (helping = true),
	});

	$effect(() => {
		if (teams.length === 0) return;

		return shortcuts.register("issue-new", () => raising.raise());
	});

	const settlement = $derived(raising.onsettled ?? settleHere(slug, data.workspace.id));

	function settleHere(where: string, workspaceId: string) {
		return (outcome: CreationOutcome) => settled(outcome, where, workspaceId);
	}

	async function settled(outcome: CreationOutcome, where: string, workspaceId: string) {
		if (outcome.kind === "refused") {
			answerRefusal(outcome, (input) => raising.raise(input));

			return;
		}

		announceCreated(
			outcome.issue,
			workspacePath(where, `/issues/${outcome.issue.reference}`),
			page.url.origin
		);

		await Promise.all([
			invalidate(keys.issues(workspaceId)),
			...(outcome.issue.triageState === "waiting" ? [invalidate(keys.triage(workspaceId))] : []),
		]);
	}

	$effect(() => {
		const released = destinations(slug).map((destination) =>
			shortcuts.register(destination.id, () => void goto(destination.href))
		);

		return () => released.forEach((release) => release());
	});

	const dayCheckMs = 60_000;
	const counts = provideCounts(() => data.counts);
	const nav = $derived(primaryNav(slug, counts.shown.waiting, counts.shown.unread));
	const views = $derived(viewEntries(slug, data.views ?? []));
	const tabs = $derived(mobileNav(slug));

	const teams = $derived((data.teams ?? []).filter((team) => team.status === "active"));
	const activeTeam = $derived(teams.find((team) => current(teamPath(slug, team.key))));
	const activeView = $derived(views.find((view) => current(view.href)));
	const locationName = $derived.by(() => {
		if (activeView) return activeView.label;
		if (activeTeam) {
			if (current(teamIssuesPath(slug, activeTeam.key))) return "Issues";
			if (current(teamProjectsPath(slug, activeTeam.key))) return "Projects";
			return activeTeam.name;
		}
		if (current(viewsPath(slug))) return "Views";
		return nav.find((entry) => current(entry.href))?.label;
	});
	const today = $derived(calendarDate(data.now, data.workspace.timezone));

	$effect(() => {
		const { id, timezone } = data.workspace;
		const dated = () => calendarDate(new Date().toISOString(), timezone);
		let day = dated();
		const watching = setInterval(() => {
			if (dated() === day) return;

			day = dated();
			void invalidate(keys.workspaceScope(id));
			void invalidate(keys.issues(id));
		}, dayCheckMs);

		return () => clearInterval(watching);
	});
	const cycleFor = $derived((teamId: string) => data.cycles.find((entry) => entry.teamId === teamId));

	$effect(() => {
		drainEarlyKeys((event) => shortcuts.handle(event));
	});
</script>

<div class="thread-frame relative flex h-dvh bg-background" style="--sidebar-width: {panels.width('sidebar')}px">
	<Button
		href="#content"
		class="fixed top-2 left-2 z-50 -translate-y-20 focus-visible:translate-y-0"
	>
		Skip to content
	</Button>

	<aside
		aria-label="Workspace sidebar"
		class={cn(
			"thread-rail relative hidden flex-none flex-col",
			!panels.collapsed("sidebar") && "md:flex"
		)}
	>
		<AccountSwitcher
			accounts={data.accounts}
			actingAccountId={data.member.id}
			workspace={workspaceContext}
		/>

		<Button variant="secondary" class="thread-search" onclick={() => (searching = true)}>
			<ThreadIcon name="search" active={searching} />
			<span class="flex-1 text-left">Search</span>
			<Kbd keys={searchKeys} />
		</Button>

		<nav aria-label="Workspace" data-roam="nav" class="thread-directory min-h-0 flex-1 overflow-y-auto">
			{#each nav as entry (entry.href)}
				{#if entry.thread === "issues"}
					<SidebarSection label="Workspace" />
				{/if}
				<SidebarItem
					href={entry.href}
					label={entry.label}
					thread={entry.thread}
					board={search.get("layout") === "board"}
					count={entry.count}
					active={!activeView && current(entry.href)}
				/>
			{/each}

			<SidebarSection label="Teams">
				{#snippet action()}
					<Button
						variant="ghost"
						size="icon-xs"
						href={workspacePath(slug, "/settings/teams?new")}
						aria-label="New team"
					>
						<Chisel name="add" />
					</Button>
				{/snippet}
			</SidebarSection>
			{#each teams as team (team.id)}
				{@const running = cycleFor(team.id)}
				<SidebarBranch
					id="team-{team.key}"
					href={teamPath(slug, team.key)}
					label={team.name}
					thread={team.visibility === "private" ? "private" : "teams"}
					active={exactly(teamPath(slug, team.key))}
					expanded={expanded.includes(team.key)}
					ontoggle={() => toggle(team.key)}
				>
					{#snippet action()}
						<DropdownMenu.Root>
							<DropdownMenu.Trigger>
								{#snippet child({ props })}
									<Button
										{...props}
										variant="ghost"
										size="icon-sm"
										aria-label="Actions for {team.name}"
									>
										<Chisel name="more" />
									</Button>
								{/snippet}
							</DropdownMenu.Trigger>
							<DropdownMenu.Content align="start">
								<DropdownMenu.Item>
									{#snippet child({ props })}
										<a {...props} href={teamSettingsPath(slug, team.key)}>
											<Chisel name="settings" />
											Team settings
										</a>
									{/snippet}
								</DropdownMenu.Item>
							</DropdownMenu.Content>
						</DropdownMenu.Root>
					{/snippet}
					<SidebarItem
						href={teamIssuesPath(slug, team.key)}
						label="Issues"
						thread="issues"
						board={search.get("layout") === "board"}
						indent
						active={current(teamIssuesPath(slug, team.key))}
					/>
					<SidebarItem
						href={teamProjectsPath(slug, team.key)}
						label="Projects"
						thread="projects"
						indent
						active={current(teamProjectsPath(slug, team.key))}
					/>
					{#if running}
						<SidebarItem
							href={cyclePath(slug, running.cycle)}
							label={running.cycle.name}
							thread="cycles"
							indent
							active={current(cyclePath(slug, running.cycle))}
						/>
					{/if}
				</SidebarBranch>
			{/each}
			{#if teams.length === 0}
				<SidebarItem
					href={workspacePath(slug, "/settings/teams?new")}
					label="Create a team"
					thread="add"
					indent
					active={false}
				/>
			{/if}

			<SidebarSection label="Views">
				{#snippet action()}
					<Button
						variant="ghost"
						size="icon-xs"
						href={viewsPath(slug)}
						aria-label="Manage saved views"
					>
						<Chisel name="settings" />
					</Button>
				{/snippet}
			</SidebarSection>
			{#each views as view (view.href)}
				<SidebarItem
					href={view.href}
					label={view.label}
					thread={view.thread}
					indent
					active={current(view.href)}
				/>
			{/each}
			<SidebarItem
				href={viewsPath(slug)}
				label={views.length === 0 ? "Save a view" : "All views"}
				thread={views.length === 0 ? "add" : "list"}
				indent
				active={exactly(viewsPath(slug))}
			/>
		</nav>

		<div class="thread-account flex shrink-0 items-center gap-1">
			<AccountSwitcher
				accounts={data.accounts}
				actingAccountId={data.member.id}
				workspace={workspaceContext}
				trigger="person"
			/>
			<Button
				href={workspacePath(slug, "/settings")}
				variant="ghost"
				size="icon-sm"
				aria-label="Settings"
			>
				<ThreadIcon name="settings" />
			</Button>
		</div>

		<ResizeHandle
			side="leading"
			width={panels.width("sidebar")}
			minimum={sidebar.minimum}
			maximum={sidebar.maximum}
			label="Workspace sidebar width"
			onresize={(width, room) => panels.resize("sidebar", width, room)}
			oncollapse={() => panels.collapse("sidebar")}
			class="hidden md:flex"
		/>
	</aside>

	<div class="thread-body flex min-w-0 flex-1 flex-col bg-card">
		<header class="thread-context hidden min-w-0 shrink-0 items-center gap-2 md:flex">
			<Button
				variant="ghost"
				size="icon-sm"
				title="Toggle sidebar  ["
				aria-label={panels.collapsed("sidebar") ? "Show the workspace sidebar" : "Hide the workspace sidebar"}
				aria-expanded={!panels.collapsed("sidebar")}
				onclick={toggleSidebar}
			>
				<PanelLeft />
			</Button>
			<div class="flex min-w-0 flex-1 items-center gap-2 truncate text-sm text-muted-foreground">
				{#if activeTeam}
					<a href={teamPath(slug, activeTeam.key)} class="truncate">{activeTeam.name}</a>
				{:else}
					<span class="truncate">{data.workspace.name}</span>
				{/if}
				{#if locationName && locationName !== activeTeam?.name}
					<span aria-hidden="true">/</span>
					<span class="truncate font-medium text-foreground">{locationName}</span>
				{/if}
			</div>
			{#if panels.collapsed("sidebar")}
				<Button variant="ghost" size="sm" onclick={() => (searching = true)}>
					<Chisel name="search" /> Search <Kbd keys={searchKeys} />
				</Button>
			{/if}
			<Button href={viewsPath(slug)} variant="ghost" size="sm" aria-label="Saved views">
				<Chisel name="save" /> Views
			</Button>
			<Button size="icon-sm" variant="ghost" title="Keyboard shortcuts  ?" aria-label="Keyboard shortcuts" onclick={() => (helping = true)}>
				<Keyboard />
			</Button>
		</header>
		<header
			class="flex h-13 flex-none items-center gap-2.5 border-b border-line-default px-4 md:hidden"
		>
			<WorkspaceMark name={data.workspace.name} logoUrl={workspaceContext.logoUrl} class="size-6" />
			<span class="min-w-0 flex-1 truncate text-lg font-medium tracking-snug text-ink-900">
				{data.workspace.name}
			</span>
			<Button variant="ghost" size="icon" aria-label="Search" onclick={() => (searching = true)}>
				<Chisel name="search" class="size-icon-toolbar" aria-hidden="true" />
			</Button>
			<AccountSwitcher
				accounts={data.accounts}
				actingAccountId={data.member.id}
				workspace={workspaceContext}
				trigger="avatar"
			/>
		</header>

		<main id="content" tabindex="-1" class="flex min-h-0 flex-1 flex-col outline-none">
			<StaleBanner shown={realtime.degraded} off={realtime.state === "off"} />
			{#if narrowed}
				<ProviderRequired workspace={data.workspace} />
			{:else}
				{#if data.incomplete}
					<RefreshNotice
						title="Part of this workspace did not load"
						onrefresh={() => invalidate(keys.workspaceScope(data.workspace.id))}
					>
						Lists and permissions on this page may be missing something. Nothing was changed.
					</RefreshNotice>
				{/if}
				{@render children()}
			{/if}
		</main>

		<nav
			aria-label="Sections"
			class="flex h-[calc(--spacing(15)+env(safe-area-inset-bottom))] flex-none items-stretch border-t border-line-default bg-card pb-[env(safe-area-inset-bottom)] md:hidden"
		>
			{#each tabs as entry, index (entry.href)}
				{#if index === 2}
					<div class="flex flex-1 items-center justify-center">
						<Button size="touch" aria-label="New issue" onclick={() => raising.raise()}>
							<Chisel name="add" />
						</Button>
					</div>
				{/if}
				<a
					href={entry.href}
					data-active={current(entry.href)}
					aria-current={current(entry.href) ? "page" : undefined}
					class="relative flex flex-1 flex-col items-center justify-center gap-0.5 text-2xs font-medium text-muted-foreground data-[active=true]:text-ink-900 data-[active=true]:before:absolute data-[active=true]:before:-top-px data-[active=true]:before:right-4 data-[active=true]:before:left-4 data-[active=true]:before:h-0.5 data-[active=true]:before:bg-thread"
				>
					<ThreadIcon name={entry.thread} active={current(entry.href)} board={search.get("layout") === "board"} unread={counts.shown.unread > 0} />
					{entry.label}
				</a>
			{/each}
		</nav>
	</div>
</div>

<svelte:window onkeydown={(event) => shortcuts.handle(event)} />

<ShortcutHelp bind:open={helping} />

{#if teams.length > 0}
	<NewIssueDialog
		bind:open={raising.open}
		workspaceId={data.workspace.id}
		workspace={data.workspace.slug}
		{teams}
		{states}
		members={data.members}
		labels={data.labels}
		projects={data.projects}
		{today}
		now={data.now}
		prefill={raising.prefill}
		canCreateLabel={canCreateLabels(
			data.members.find((member) => member.accountId === data.member.id)?.role
		)}
		onraising={raising.onraising}
		onsettled={settlement}
	/>
{/if}

<SearchPalette
	bind:open={searching}
	workspaceId={data.workspace.id}
	workspaceSlug={slug}
	{teams}
	cycles={data.cycles}
	views={data.views ?? []}
	projects={data.projects}
	members={data.members}
	labels={data.labels}
	states={data.states}
	creatable={teams.length > 0}
/>
