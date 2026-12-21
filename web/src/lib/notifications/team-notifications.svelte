<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SaveBar from "#lib/settings/save-bar.svelte";
	import { saveBarOf } from "#lib/workspace/settings.js";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { api } from "#lib/api/index.js";
	import PreferenceGrid from "./preference-grid.svelte";
	import type { NotificationPreferences, TeamNotificationSetting } from "./notifications";
	import type { Team } from "#lib/team/teams.js";

	let {
		workspace,
		team,
		setting,
		locked = false,
	}: {
		workspace: { id: string; slug: string };
		team: Team;
		setting: TeamNotificationSetting;
		locked?: boolean;
	} = $props();

	let draft = $state.raw<NotificationPreferences | null>(null);
	let working = $state(false);
	let failed = $state(false);

	const ready = $derived(setting.kind === "ready" ? setting.settings : null);
	const preferences = $derived(draft ?? ready?.preferences ?? null);
	const overridden = $derived(ready?.overridden ?? false);
	const dirty = $derived(
		draft !== null && JSON.stringify(draft) !== JSON.stringify(ready?.preferences)
	);
	const busy = $derived(locked || working);

	async function save() {
		if (!draft) return;

		await send(() =>
			api.PUT("/workspaces/{workspaceId}/teams/{teamId}/notification-settings", {
				params: { path: { workspaceId: workspace.id, teamId: team.id } },
				body: draft as NotificationPreferences,
			})
		);
	}

	async function clear() {
		await send(() =>
			api.DELETE("/workspaces/{workspaceId}/teams/{teamId}/notification-settings", {
				params: { path: { workspaceId: workspace.id, teamId: team.id } },
			})
		);
	}

	async function send(call: () => Promise<{ error?: unknown }>) {
		working = true;
		failed = false;

		try {
			const { error } = await call();

			if (error) {
				failed = true;

				return;
			}

			draft = null;
			await invalidate(keys.page(page.route.id));
		} catch {
			failed = true;
		} finally {
			working = false;
		}
	}
</script>

<SectionPanel>
	<div class="flex flex-col gap-1">
		<Heading size="label" class="flex items-center gap-1.5">
			<Chisel name="notifications" class="size-icon-row shrink-0 text-muted-foreground" aria-hidden="true" />
			Your notifications from {team.name}
		</Heading>
		<SupportingText>
			{overridden
				? `These settings apply to ${team.key} alone. Drop them to go back to your workspace settings.`
				: `${team.key} currently follows your workspace settings. Change anything below to make it differ.`}
		</SupportingText>
	</div>

	{#if failed}
		<Notice variant="destructive" title="Couldn’t save team notifications">
			Try again in a moment.
		</Notice>
	{/if}

	{#if setting.kind === "loading"}
		<Skeleton class="h-40" aria-busy="true" />
	{:else if setting.kind === "unavailable"}
		<SupportingText>
			We could not load these settings. Nothing changed &mdash; wait a moment and try again.
		</SupportingText>
	{:else if preferences}
		<PreferenceGrid
			{preferences}
			disabled={busy}
			idPrefix="team-{team.key}"
			onchange={(next) => (draft = next)}
		/>

		{#if overridden}
			<div>
				<Button size="sm" variant="ghost" disabled={busy} onclick={clear}>
					Use my workspace settings
				</Button>
			</div>
		{/if}
		{#if !locked}
			<SaveBar bar={saveBarOf(dirty, dirty && working, false)} onsave={save} ondiscard={() => (draft = null)} />
		{/if}
	{/if}
</SectionPanel>
