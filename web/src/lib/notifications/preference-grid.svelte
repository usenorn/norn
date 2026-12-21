<script lang="ts">
	import { page } from "$app/state";
	import { settingsControlsReady } from "#lib/settings/controls.svelte.js";
	import Mail from "@lucide/svelte/icons/mail";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Switch } from "#lib/components/ui/switch/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import DirectoryBack from "#lib/settings/directory-back.svelte";
	import DirectoryGroup from "#lib/settings/directory-group.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import { settingsDetailHref } from "#lib/settings/navigation.js";
	import { preferenceRows, type NotificationPreferences } from "./notifications";

	let {
		preferences,
		disabled = false,
		idPrefix,
		onchange,
	}: {
		preferences: NotificationPreferences;
		disabled?: boolean;
		idPrefix: string;
		onchange: (next: NotificationPreferences) => void;
	} = $props();

	const ready = settingsControlsReady();

	function toggle(key: keyof NotificationPreferences, channel: "inbox" | "email", on: boolean) {
		onchange({
			...preferences,
			[key]: { ...preferences[key], [channel]: on },
		});
	}

	const channels = ["inbox", "email"] as const;
	const selected = $derived(channels.find((key) => key === page.url.searchParams.get("section")));
	const titles = { inbox: "Inbox", email: "Email" };
	const rows = [
		...preferenceRows,
		{
			key: "agents",
			label: "Agent activity",
			description: "Turn this off to stop hearing about changes an agent made, without silencing anyone else.",
		},
	] as const;

	function enabled(channel: (typeof channels)[number]) {
		return rows.filter((row) => preferences[row.key][channel]);
	}
</script>

{#if selected}
	<DirectoryBack label="Delivery channels" href={settingsDetailHref(page.url)} />
	<SectionPanel>
		<div class="flex items-center justify-between gap-2">
			<Heading>{titles[selected]}</Heading>
			<Metadata size="label" format="number">{enabled(selected).length} of {rows.length}</Metadata>
		</div>
		<div class="flex flex-col divide-y divide-line-default border-t border-line-default">
			{#each rows as row (row.key)}
				{@const id = `${idPrefix}-${row.key}-${selected}`}
				<div class="flex min-h-14 items-center justify-between gap-5 py-3 last:pb-0">
					<div class="flex min-w-0 flex-col gap-1">
						<Label for={id}>{row.label}</Label>
						<SupportingText id={id + "-help"}>{row.description}</SupportingText>
					</div>
					<Switch
						{id}
						disabled={!ready() || disabled}
						checked={preferences[row.key][selected]}
						onCheckedChange={(on) => toggle(row.key, selected, on)}
						aria-describedby={id + "-help"}
						aria-label="{row.label} {selected === 'inbox' ? 'in your inbox' : 'by email'}"
					/>
				</div>
			{/each}
		</div>
	</SectionPanel>
{:else}
	<DirectoryGroup title="Delivery channels">
		{#each channels as channel (channel)}
			{@const active = enabled(channel)}
			<DirectoryRow
				title={titles[channel]}
				icon={channel === "email" ? Mail : undefined}
				glyph={channel === "inbox" ? "inbox" : undefined}
				description={active.slice(0, 2).map((row) => row.label).join(", ") || "No events"}
				value={`${active.length} of ${rows.length}`}
				href={settingsDetailHref(page.url, channel)}
			/>
		{/each}
	</DirectoryGroup>
{/if}
