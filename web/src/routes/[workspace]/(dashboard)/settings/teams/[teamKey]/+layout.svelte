<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { provideTeamSettings } from "#lib/team/team-settings-context.js";
	import { teamSettingsEntryAt } from "#lib/team/team-settings-sections.js";
	import { teamOf } from "#lib/team/team-settings.js";
	import { teamSettingsPath, type Team } from "#lib/team/teams.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { teamSettingsPreviewStates } from "./preview";
	import type { LayoutProps } from "./$types";
	import SettingsBody from "#lib/settings/settings-body.svelte";

	let { data, children }: LayoutProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? teamSettingsPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	const slug = $derived(data.workspace.slug);
	const settings = $derived(preview?.settings ?? data.settings);
	const team = $derived(teamOf(settings));
	const archived = $derived(settings.kind === "archived");
	const readOnly = $derived(preview?.readOnly ?? data.readOnly);
	const entry = $derived(teamSettingsEntryAt(page.url.pathname));

	provideTeamSettings({
		get team() {
			return team as Team;
		},
		get archived() {
			return archived;
		},
		get readOnly() {
			return readOnly;
		},
	});
</script>

<svelte:head>
	<title>
		{entry ? `${entry.title} · ` : ""}{team ? team.name : "Team"} · {data.workspace.name} · Norn
	</title>
</svelte:head>

{#snippet crumb(href: string, label: string)}
	<a
		{href}
		class="text-md font-medium tracking-snug whitespace-nowrap text-muted-foreground motion-control hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
	>
		{label}
	</a>
	<span class="text-md text-muted-foreground" aria-hidden="true">/</span>
{/snippet}

<div class="relative flex min-h-0 flex-1 flex-col">
	<SettingsBody reserveActions={entry?.section === "notifications" || entry?.section === "general"}>
		{#snippet header()}
			<div class="flex-none border-b border-line-default">
				<nav
					aria-label="Breadcrumb"
					class="scrollbar-none flex h-14 min-w-0 items-center gap-2 overflow-x-auto md:h-17"
				>
					<Chisel name="teams" class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
					{#if team && entry}
						{@render crumb(workspacePath(slug, "/settings/teams"), "Teams")}
						{@render crumb(teamSettingsPath(slug, team.key), team.name)}
						<Heading as="h1" class="min-w-0 truncate">
							{entry.title}
						</Heading>
					{:else if team}
						{@render crumb(workspacePath(slug, "/settings/teams"), "Teams")}
						<Heading as="h1" class="min-w-0 truncate">{team.name}</Heading>
					{:else}
						<h1 class="sr-only">Team settings</h1>
						<a
							href={workspacePath(slug, "/settings/teams")}
							class="text-md font-medium tracking-snug whitespace-nowrap text-muted-foreground motion-control hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
						>
							Teams
						</a>
					{/if}
				</nav>
			</div>
		{/snippet}
		{#if settings.kind === "loading"}
			<Skeleton class="h-40" aria-busy="true" />
		{:else if settings.kind === "not_found"}
			<div class="flex flex-col gap-2">
				<Heading>No team here</Heading>
				<SupportingText>
					There is no team at this address in {data.workspace.name}, or it is private and you are
					not on it.
				</SupportingText>
				<div>
					<Button variant="secondary" size="sm" href={workspacePath(slug, "/settings/teams")}>
						Back to teams
					</Button>
				</div>
			</div>
		{:else if !team}
			<LoadFailure resource="this team" retry source={keys.teams(data.workspace.id)} />
		{:else}
			{#if archived}
				<Alert.Root variant="destructive">
					<Chisel name="archive" />
					<Alert.Title>This team is archived</Alert.Title>
					<Alert.Description>
						Its issues stay readable and {team.key}-1 style references still resolve. Nothing about
						the team can change until it is brought back from General.
					</Alert.Description>
				</Alert.Root>
			{/if}

			{#if readOnly}
				<Notice variant="destructive" title="You cannot change this team">
					Only workspace administrators can change a team's settings. What you hear about from
					it under Notifications is still yours to set.
				</Notice>
			{/if}

			{#key team.id}
				{@render children()}
			{/key}
		{/if}
	</SettingsBody>
</div>
