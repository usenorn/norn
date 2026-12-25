<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { page } from "$app/state";
	import AccountSwitcher from "#lib/account/account-switcher.svelte";
	import { logoSource } from "#lib/workspace/logo.js";
	import SidebarItem from "#lib/components/norn/sidebar-item.svelte";
	import SidebarSection from "#lib/components/norn/sidebar-section.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { cyclePath } from "#lib/cycles/cycles.js";
	import { teamIssuesPath } from "#lib/issues/listing.js";
	import { teamProjectsPath } from "#lib/projects/projects.js";
	import { teamPath, teamSettingsPath } from "#lib/team/teams.js";
	import { useCounts } from "#lib/workspace/counts.svelte.js";
	import { viewEntries, viewsPath } from "#lib/views/views.js";
	import { isCurrent, isExactly, primaryNav, workspacePath } from "#lib/workspace/navigation.js";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const slug = $derived(data.workspace.slug);
	const workspaceContext = $derived({
		slug,
		name: data.workspace.name,
		logoUrl: logoSource(data.workspace.logoUrl, data.member.slot),
	});
	const pathname = $derived(page.url.pathname);
	const search = $derived(page.url.searchParams);
	const current = $derived((href: string) => isCurrent(pathname, search, href));
	const exactly = $derived((href: string) => isExactly(pathname, href));

	const counts = useCounts();
	const nav = $derived(primaryNav(slug, counts.shown.waiting, counts.shown.unread));
	const views = $derived(viewEntries(slug, data.views ?? []));
	const teams = $derived((data.teams ?? []).filter((team) => team.status === "active"));
	const cycleFor = $derived((teamId: string) => data.cycles.find((entry) => entry.teamId === teamId));
</script>

<svelte:head><title>Menu · {data.workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col overflow-y-auto">
	<h1 class="sr-only">Menu</h1>
	<nav
		aria-label="Menu"
		class="mx-auto flex w-full max-w-140 flex-col gap-1 px-3 py-3 pb-[calc(--spacing(6)+env(safe-area-inset-bottom))]"
	>
		{#each nav as entry (entry.href)}
			{#if entry.thread === "issues"}<SidebarSection label="Workspace" />{/if}
			<SidebarItem
				href={entry.href}
				label={entry.label}
				thread={entry.thread}
				count={entry.count}
				active={current(entry.href)}
				size="touch"
			/>
		{/each}

		<SidebarSection label="Teams">
			{#snippet action()}
				<Button
					variant="ghost"
					size="icon-sm"
					href={workspacePath(slug, "/settings/teams?new")}
					aria-label="New team"
				>
					<Chisel name="add" />
				</Button>
			{/snippet}
		</SidebarSection>
		{#each teams as team (team.id)}
			{@const running = cycleFor(team.id)}
			<SidebarItem
				href={teamPath(slug, team.key)}
				label={team.name}
				thread={team.visibility === "private" ? "private" : "teams"}
				active={exactly(teamPath(slug, team.key))}
				size="touch"
			/>
			<SidebarItem
				href={teamIssuesPath(slug, team.key)}
				label="Issues"
				thread="issues"
				indent
				active={current(teamIssuesPath(slug, team.key))}
				size="touch"
			/>
			<SidebarItem
				href={teamProjectsPath(slug, team.key)}
				label="Projects"
				thread="projects"
				indent
				active={current(teamProjectsPath(slug, team.key))}
				size="touch"
			/>
			{#if running}
				<SidebarItem
					href={cyclePath(slug, running.cycle)}
					label={running.cycle.name}
					thread="cycles"
					indent
					active={current(cyclePath(slug, running.cycle))}
					size="touch"
				/>
			{/if}
			<SidebarItem
				href={teamSettingsPath(slug, team.key)}
				label="Team settings"
				thread="settings"
				indent
				active={current(teamSettingsPath(slug, team.key))}
				size="touch"
			/>
		{/each}
		{#if teams.length === 0}
			<SidebarItem
				href={workspacePath(slug, "/settings/teams?new")}
				label="Create a team"
				thread="add"
				indent
				active={false}
				size="touch"
			/>
		{/if}

		<SidebarSection label="Views">
			{#snippet action()}
				<Button
					variant="ghost"
					size="icon-sm"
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
				size="touch"
			/>
		{/each}
		<SidebarItem
			href={viewsPath(slug)}
			label={views.length === 0 ? "Save a view" : "All views"}
			thread={views.length === 0 ? "add" : "list"}
			indent
			active={exactly(viewsPath(slug))}
			size="touch"
		/>

		<SidebarSection label="Workspace" />
		<SidebarItem
			href={workspacePath(slug, "/settings")}
			label="Settings"
			thread="settings"
			active={current(workspacePath(slug, "/settings"))}
			size="touch"
		/>

		<SidebarSection label="Account" />
		<div class="flex h-11 items-center gap-2 px-1">
			<AccountSwitcher
				accounts={data.accounts}
				actingAccountId={data.member.id}
				workspace={workspaceContext}
				trigger="person"
				class="min-w-0 flex-1"
			/>
		</div>
	</nav>
</div>
