<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import SaveBar from "#lib/settings/save-bar.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { browser } from "$app/env";
	import { page } from "$app/state";
	import DirectoryGroup from "#lib/settings/directory-group.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import DirectoryBack from "#lib/settings/directory-back.svelte";
	import { settingsDetailHref } from "#lib/settings/navigation.js";
	import { saveBarOf } from "#lib/workspace/settings.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine, retryLine } from "#lib/api/attempt.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import type { NotificationSettingsPanel } from "./+page.server";
	import PreferenceGrid from "#lib/notifications/preference-grid.svelte";
	import TelegramLinks from "#lib/agents/telegram-links.svelte";
	import DecisionChannelForm from "#lib/notifications/decision-channel-form.svelte";
	import { telegramLinked } from "#lib/notifications/decision-channel.js";
	import { deploymentPreview } from "#lib/auth/preview.js";
	import type { NotificationPreferences } from "#lib/notifications/notifications.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { notificationSettingsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import { showSuccess } from "#lib/toast/toasts.js";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? notificationSettingsPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let draft = $state.raw<NotificationPreferences | null>(null);
	let failure = $state<string | null>(null);
	let kept = $state.raw<{ over: NotificationSettingsPanel; panel: NotificationSettingsPanel } | null>(null);

	const pending = new Pending();
	const saving = $derived(pending.busy("save"));
	const panel = $derived(preview?.panel ?? (kept?.over === data.panel ? kept.panel : data.panel));
	const telegram = $derived(preview?.telegram ?? data.telegram);
	const selfHosted = $derived(deploymentPreview(page.url)?.selfHosted ?? data.selfHosted);
	const slug = $derived(data.workspace.slug);
	const section = $derived(page.url.searchParams.get("section"));
	const connections = $derived(
		section === "connections" || (browser && page.url.hash === "#telegram") || Boolean(preview?.telegramOutcome)
	);
	const stored = $derived(panel.kind === "ready" ? panel.settings.preferences : null);
	const preferences = $derived(draft ?? stored);
	const dirty = $derived(draft !== null && JSON.stringify(draft) !== JSON.stringify(stored));

	function save() {
		return pending.once("save", async () => {
			const wanted = draft;

			if (!wanted) return;

			failure = null;

			const outcome = await attempt({
				run: () =>
					api.PUT("/workspaces/{workspaceId}/notification-settings", {
						params: { path: { workspaceId: data.workspace.id } },
						body: wanted,
					}),
			});

			if (outcome.kind !== "done") {
				failure = outcomeLine(outcome, retryLine);

				return;
			}

			kept = { over: data.panel, panel: { kind: "ready", settings: outcome.value } };
			draft = null;
			showSuccess("Your notification settings are saved.");
		});
	}

	function discard() {
		draft = null;
		failure = null;
	}
</script>

<svelte:head><title>Notifications · {data.workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Notifications"
	description="Your delivery preferences for this workspace"
>
	{#snippet saveBar()}
		{#if !connections}
			<SaveBar bar={saveBarOf(dirty, saving, false)} {failure} onsave={save} ondiscard={discard} />
		{/if}
	{/snippet}
	{#if !connections}
		{#if panel.kind === "loading"}
			<LoadingStack label="Loading notification settings">
				<Skeleton class="h-7 w-48" />
				<Skeleton class="h-44 w-full" />
				<Skeleton class="h-8 w-28" />
			</LoadingStack>
		{:else if panel.kind === "unavailable"}
			<LoadFailure resource="your notification settings" retry />
		{:else if preferences}
			<PreferenceGrid
				{preferences}
				disabled={saving}
				idPrefix="workspace"
				onchange={(next) => (draft = next)}
			/>

			<SupportingText>
				You can override these defaults in each team's notification settings.
			</SupportingText>

			<SupportingText>
				Email arrives as one digest rather than one message per change, and never repeats
				something you already read in your <a
					href={workspacePath(slug, "/inbox")}
					class="underline underline-offset-2 hover:text-ink-900">inbox</a
				>.
			</SupportingText>
		{/if}

		{#if !section}
			<DirectoryGroup title="Decisions and connections">
				<DirectoryRow
					title="Decision requests and Telegram"
					description="Where agents ask for your input or approval."
					glyph="review"
					value={telegramLinked(telegram) ? "Linked" : undefined}
					href={settingsDetailHref(page.url, "connections")}
				/>
			</DirectoryGroup>
		{/if}
	{:else}
		<DirectoryBack label="Notifications" href={settingsDetailHref(page.url)} />
	{/if}

	<div hidden={!connections}>
		{#if data.decisionForm}
			<DecisionChannelForm
				data={data.decisionForm}
				workspaceId={data.workspace.id}
				telegramReady={telegramLinked(telegram)}
			/>
		{:else}
			<LoadFailure resource="where decision requests reach you" retry />
		{/if}
	</div>

	<div hidden={!connections}>
		{#key preview?.telegramOutcome}
			<TelegramLinks
				workspaceId={data.workspace.id}
				bots={telegram}
				{selfHosted}
				timezone={data.workspace.timezone}
				opened={preview?.telegramOutcome}
			/>
		{/key}
	</div>
</SettingsPage>
