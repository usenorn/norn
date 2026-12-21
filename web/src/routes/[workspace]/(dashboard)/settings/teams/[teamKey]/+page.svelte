<script lang="ts">
	import DirectoryGroup from "#lib/settings/directory-group.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import { useTeamSettings } from "#lib/team/team-settings-context.js";
	import { teamSettingsGroups } from "#lib/team/team-settings-sections.js";
	import { teamSettingsPath } from "#lib/team/teams.js";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const scope = useTeamSettings();
</script>

<nav aria-label="Team settings" class="flex flex-col gap-6">
	{#each teamSettingsGroups as group (group.label)}
		<DirectoryGroup title={group.label}>
			{#each group.entries as entry (entry.section)}
				<DirectoryRow
					href={teamSettingsPath(data.workspace.slug, scope.team.key, entry.section)}
					icon={entry.icon}
					title={entry.title}
					description={entry.description}
				/>
			{/each}
		</DirectoryGroup>
	{/each}
</nav>
