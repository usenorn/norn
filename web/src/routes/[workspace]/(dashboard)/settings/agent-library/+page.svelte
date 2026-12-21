<script lang="ts">
	import { Button } from "#lib/components/ui/button/index.js";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import Library from "@lucide/svelte/icons/library";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import AgentCapabilitiesManager from "#lib/agents/agent-capabilities-manager.svelte";
	import { agentsPath } from "#lib/agents/agents.js";
	import { connectOutcome, libraryRows, type AgentLibraryListing } from "#lib/agents/agent-capabilities.js";
	import { deploymentPreview } from "#lib/auth/preview.js";
	import { agentLibraryPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? agentLibraryPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const workspace = $derived(data.workspace);
	const listing = $derived<AgentLibraryListing>(preview?.listing ?? data.listing);
	const agentNames = $derived(preview?.agentNames ?? data.agentNames);
	const outcome = $derived(preview?.outcome ?? connectOutcome(page.url));
	const selfHosted = $derived(deploymentPreview(page.url)?.selfHosted ?? data.selfHosted);
	const administrator = $derived(
		(preview?.role ?? data.members.find((member) => member.accountId === data.member.id)?.role) === "admin"
	);
	const rows = $derived(libraryRows(listing, (id) => agentNames[id] ?? "an agent you do not manage"));
</script>

<svelte:head>
	<title>Agent library · {workspace.name} · Norn</title>
</svelte:head>

<SettingsPage
	title="Agent library"
	description="Skills and MCP servers any agent in this workspace can be given."
	Icon={Library}
>
	<SupportingText>
		Add a skill or server here once, then give it to agents from their
		<Button href={agentsPath(workspace.slug)} variant="link" size="inline">settings</Button>.
		A change made here reaches every agent that uses it on its next run.
	</SupportingText>

	{#if !administrator && listing.kind !== "forbidden"}
		<Notice variant="muted" title="Only workspace administrators change the library">
			You can still give library items to the agents you own.
		</Notice>
	{/if}

	<AgentCapabilitiesManager
		workspace={{ id: workspace.id, slug: workspace.slug }}
		{rows}
		canManage={administrator}
		canManageLibrary={administrator}
		{selfHosted}
		connectForm={data.connectForm}
		{outcome}
		dialog={preview?.dialog}
	/>
</SettingsPage>
