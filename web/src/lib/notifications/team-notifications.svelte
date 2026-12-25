<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SaveBar from "#lib/settings/save-bar.svelte";
	import { saveBarOf } from "#lib/workspace/settings.js";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine, retryLine, type ApiResult } from "#lib/api/attempt.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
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

	const pending = new Pending();

	let draft = $state.raw<NotificationPreferences | null>(null);
	let failure = $state<string | null>(null);

	const ready = $derived(setting.kind === "ready" ? setting.settings : null);
	const preferences = $derived(draft ?? ready?.preferences ?? null);
	const overridden = $derived(ready?.overridden ?? false);
	const dirty = $derived(
		draft !== null && JSON.stringify(draft) !== JSON.stringify(ready?.preferences)
	);
	const path = $derived({ workspaceId: workspace.id, teamId: team.id });

	async function send(control: string, run: () => Promise<ApiResult<unknown>>): Promise<boolean> {
		return (
			(await pending.once(control, async () => {
				failure = null;

				const outcome = await attempt({ run });

				if (outcome.kind !== "done") {
					failure = outcomeLine(outcome, retryLine);

					return false;
				}

				await invalidate(keys.page(page.route.id));
				draft = null;

				return true;
			})) ?? false
		);
	}

	function store(preferences: NotificationPreferences): Promise<boolean> {
		return send("save", () =>
			api.PUT("/workspaces/{workspaceId}/teams/{teamId}/notification-settings", {
				params: { path },
				body: preferences,
			})
		);
	}

	async function save() {
		if (draft && (await store(draft))) showSuccess(`Saved your ${team.name} notifications`);
	}

	function discard() {
		draft = null;
		failure = null;
	}

	async function clear() {
		const dropped = ready?.preferences;
		const cleared = await send("clear", () =>
			api.DELETE("/workspaces/{workspaceId}/teams/{teamId}/notification-settings", {
				params: { path },
			})
		);

		if (!cleared || !dropped) return;

		showSuccess(`${team.name} follows your workspace settings`, {
			action: "Undo",
			onaction: () => void restore(dropped),
		});
	}

	async function restore(dropped: NotificationPreferences) {
		if (!(await store(dropped))) showFailure(failure ?? retryLine);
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

	{#if setting.kind === "loading"}
		<Skeleton class="h-40" aria-busy="true" />
	{:else if setting.kind === "unavailable"}
		<LoadFailure resource="these settings" retry />
	{:else if preferences}
		<PreferenceGrid
			{preferences}
			disabled={locked || pending.any}
			idPrefix="team-{team.key}"
			onchange={(next) => (draft = next)}
		/>

		{#if overridden}
			<div>
				<Button size="sm" variant="ghost" disabled={locked || pending.any} loading={pending.busy("clear")} onclick={clear}>
					Use my workspace settings
				</Button>
				<ControlFailure line={dirty ? null : failure} />
			</div>
		{/if}
		{#if !locked}
			<SaveBar bar={saveBarOf(dirty, pending.busy("save"), false)} failure={dirty ? failure : null} onsave={save} ondiscard={discard} />
		{/if}
	{/if}
</SectionPanel>
