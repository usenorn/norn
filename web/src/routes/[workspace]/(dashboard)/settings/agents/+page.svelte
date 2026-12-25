<script lang="ts">
	import Illustration from "#lib/components/norn/illustration.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import RotateCw from "@lucide/svelte/icons/rotate-cw";
	import ShieldCheck from "@lucide/svelte/icons/shield-check";
	import UserX from "@lucide/svelte/icons/user-x";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as InputGroup from "#lib/components/ui/input-group/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import AgentLifecycle from "#lib/agents/agent-lifecycle.svelte";
	import type { AgentLifecycleAction } from "#lib/agents/agent-record.js";
	import AgentIcon from "#lib/agents/agent-icon.svelte";
	import CredentialDialog from "#lib/agents/credential-dialog.svelte";
	import RegisterAgentDialog from "#lib/agents/register-agent-dialog.svelte";
	import WorkspaceAgentHolds from "#lib/agents/workspace-agent-holds.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import { keys } from "#lib/api/keys.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import { bindShortcut, holdShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { onDate } from "#lib/time.js";
	import {
		agentExecutionLabels,
		agentPath,
		approvalsPath,
		reachSummary,
		type Agent,
		type AgentListing,
		type WorkspaceAgent,
	} from "#lib/agents/agents.js";
	import { runnersPath } from "#lib/runners/runners.js";
	import { agentsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	type StatusFilter = "all" | Agent["status"];
	const statusLabels: Record<StatusFilter, string> = {
		all: "All agents",
		active: "Active",
		disabled: "Disabled",
	};
	const statusFilters = ["all", "active", "disabled"] as const satisfies readonly StatusFilter[];

	let { data, form: submitted }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? agentsPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);
	const inlineRegistration = $derived(page.url.searchParams.get("register") === "1");
	const registerHref = $derived.by(() => {
		const search = new URLSearchParams(page.url.search);
		search.set("register", "1");

		return `${page.url.pathname}?${search}`;
	});

	let query = $state("");
	let status = $state<StatusFilter>("all");
	let registerOpen = $state(false);
	let issued = $state.raw<{ agent: Agent; value: string } | null>(null);
	let asked = $state.raw<{ action: AgentLifecycleAction; agent: Agent } | null>(null);
	let confirming = $state(false);
	let changed = $state.raw<{ over: AgentListing; agents: WorkspaceAgent[] } | null>(null);
	let deliveredPreview = $state("");

	const workspace = $derived(data.workspace);
	const listing = $derived<AgentListing>(preview?.listing ?? data.listing);
	const teams = $derived(preview?.teams ?? data.teams);
	const grantable = $derived(preview?.grantable ?? data.grantable);
	const projects = $derived(preview?.projects ?? data.projects);
	const mayOpenToWorkspace = $derived(preview?.mayOpenToWorkspace ?? data.members.some((joined) => joined.accountId === data.member.id && joined.role === "admin"));
	const docHolds = $derived(preview?.docHolds !== undefined ? preview.docHolds : data.docHolds);
	const projectNames = $derived(new Map(projects.map((project) => [project.id, project.name])));
	const allAgents = $derived(
		changed?.over === listing
			? changed.agents
			: listing.kind === "ready" || listing.kind === "registered"
				? listing.agents
				: []
	);
	const normalizedQuery = $derived(query.trim().toLowerCase());
	const visibleAgents = $derived(
		allAgents.filter((owned) => {
			if (status !== "all" && owned.agent.status !== status) return false;
			if (!normalizedQuery) return true;

			return [owned.agent.name, owned.ownerName, owned.ownerEmail].some((value) =>
				value.toLowerCase().includes(normalizedQuery)
			);
		})
	);
	const showRegister = $derived(listing.kind !== "forbidden" && listing.kind !== "unavailable");
	const activeCount = $derived(allAgents.filter((owned) => owned.agent.status === "active").length);

	const cursor = listCursor(() => ({
		rows: visibleAgents,
		keyOf: (owned) => owned.agent.id,
		open: (owned) => void goto(agentPath(workspace.slug, owned.agent.id)),
	}));

	bindShortcut("agent-register", () => {
		if (showRegister && !inlineRegistration) registerOpen = true;
	});
	holdShortcuts(
		() => inlineRegistration || registerOpen || confirming || issued !== null
	);

	$effect(() => {
		const registered = listing.kind === "registered" ? listing : null;

		if (!registered || registered.value === deliveredPreview) return;

		deliveredPreview = registered.value;
		issued = { agent: registered.agent, value: registered.value };
	});

	function chooseStatus(value: string) {
		if (value === "all" || value === "active" || value === "disabled") status = value;
	}

	function openRegister(event: MouseEvent) {
		event.preventDefault();
		registerOpen = true;
	}

	function ask(action: AgentLifecycleAction, agent: Agent) {
		asked = { action, agent };
		confirming = true;
	}

	function apply(agent: Agent) {
		changed = {
			over: listing,
			agents: allAgents.map((owned) => (owned.agent.id === agent.id ? { ...owned, agent } : owned)),
		};
	}

	function registered(agent: Agent, value: string) {
		issued = { agent, value };
	}

	function relist() {
		void invalidate(keys.agents(workspace.id));
		void invalidate(keys.members(workspace.id));
	}

	function formatted(instant: string): string {
		return onDate(instant, workspace.timezone);
	}
</script>

{#snippet registration(inline: boolean)}
	<RegisterAgentDialog
		open={!inline && (registerOpen || preview?.busy === true || preview?.failure !== undefined)}
		workspaceId={workspace.id}
		workspaceName={workspace.name}
		origin={page.url.origin}
		{teams}
		{projects}
		{mayOpenToWorkspace}
		{grantable}
		initial={submitted?.form ?? data.form}
		{inline}
		closeHref={page.url.pathname}
		disabled={preview?.busy}
		refusal={preview?.failure}
		onclose={() => (registerOpen = false)}
		onissued={registered}
		onregistered={relist}
	/>
{/snippet}

<svelte:head><title>Agents · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Agents"
	description="Agent identities and owners"
	meta={listing.kind === "loading" ? "loading" : `${activeCount} active / ${allAgents.length} total`}
>
	{#snippet actions()}
		<div class="flex items-center gap-3">
			<a
				href={runnersPath(workspace.slug)}
				class="text-xs text-muted-foreground motion-control hover:text-ink-900"
			>
				Runners
			</a>
			<a
				href={approvalsPath(workspace.slug)}
				class="text-xs text-muted-foreground motion-control hover:text-ink-900"
			>
				Approvals
			</a>
			{#if showRegister}
				<Button href={registerHref} size="sm" onclick={openRegister}>
					<Chisel name="add" />
					Register
				</Button>
			{/if}
		</div>
	{/snippet}

			{#if inlineRegistration && showRegister}
				{@render registration(true)}
			{:else}
				{#if listing.kind === "forbidden"}
					<Notice variant="muted" title="You may not manage agents here">
						Ask an administrator of {workspace.name}.
					</Notice>
				{:else if listing.kind === "unavailable"}
					<LoadFailure resource="the agents" retry />
				{:else}
					<section class="flex flex-col gap-4" aria-label="Agent roster">
						<div class="flex items-center gap-2" role="search">
							<InputGroup.Root>
								<InputGroup.Addon><Chisel name="search" aria-hidden="true" /></InputGroup.Addon>
								<InputGroup.Input
									id="agent-search"
									type="search"
									bind:value={query}
									aria-label="Search agents"
									placeholder="Agent or owner"
									autocapitalize="none"
									spellcheck="false"
								/>
							</InputGroup.Root>
							<div class="w-30 shrink-0 sm:w-40">
								<Select.Root
									type="single"
									value={status}
									onValueChange={chooseStatus}
								>
									<Select.Trigger id="agent-status" aria-label="Status">{statusLabels[status]}</Select.Trigger>
									<Select.Content>
										{#each statusFilters as option (option)}
											<Select.Item value={option}>{statusLabels[option]}</Select.Item>
										{/each}
									</Select.Content>
								</Select.Root>
							</div>
						</div>

						{#if listing.kind === "loading"}
							<ul class="flex flex-col gap-px" aria-busy="true" aria-label="Loading agents">
								{#each [0, 1, 2, 3] as row (row)}
									<li class="flex min-h-15 items-center gap-3 border-b border-line-subtle px-3 py-2">
										<Skeleton class="size-8 shrink-0" />
										<div class="flex flex-1 flex-col gap-2">
											<Skeleton class="h-3 w-36" />
											<Skeleton class="h-2.5 w-52 max-w-full" />
										</div>
									</li>
								{/each}
							</ul>
						{:else if allAgents.length === 0}
							<Empty.Root>
								<Illustration subject="waiting" />
								<Empty.Header>
									<Empty.Title>No agents registered</Empty.Title>
									<Empty.Description>
										Register an agent when a workflow needs its own identity and bounded authority.
									</Empty.Description>
								</Empty.Header>
								{#if showRegister}
									<Empty.Content>
										<Button href={registerHref} size="sm" onclick={openRegister}>
											<Chisel name="add" />
											Register agent
										</Button>
									</Empty.Content>
								{/if}
							</Empty.Root>
						{:else if visibleAgents.length === 0}
							<Empty.Root>
								<Illustration subject="waiting" />
								<Empty.Header>
									<Empty.Title>No matching agents</Empty.Title>
									<Empty.Description>Try another name, owner, or status.</Empty.Description>
								</Empty.Header>
								<Empty.Content>
									<Button
										variant="secondary"
										size="sm"
										onclick={() => {
											query = "";
											status = "all";
										}}
									>
										Clear filters
									</Button>
								</Empty.Content>
							</Empty.Root>
						{:else}
							<RowGroup as="ul">
								{#each visibleAgents as owned (owned.agent.id)}
									<li
										{...cursor.props(owned)}
										class="cursor-row grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-1 pr-3"
									>
										<DirectoryRow
											title={owned.agent.name}
											href={agentPath(workspace.slug, owned.agent.id)}
											compactDescription
											description={`Acts for ${owned.ownerName || owned.ownerEmail || "a former member"}`}
											value={owned.agent.status === "active" ? "Active" : "Disabled"}
										>
											{#snippet mark()}<AgentIcon icon={owned.agent.icon} class="size-4" />{/snippet}
											{#snippet detail()}
												{#if owned.authorityMissing}
													<Tag name="No authority" />
												{/if}
												<span class="hidden flex-wrap items-center gap-x-3 gap-y-1 whitespace-normal sm:flex">
													<Metadata>{agentExecutionLabels[owned.agent.execution]}</Metadata>
													{#if owned.authorityMissing}
														<Metadata>Register a replacement</Metadata>
													{:else}
														<Metadata>{owned.authority.scopes.length} permissions</Metadata>
														<Metadata>{owned.authority.allTeams ? "All reachable teams" : `${owned.authority.teamIds.length} teams`}</Metadata>
													{/if}
													<Metadata>{owned.agent.actionLimit}/min</Metadata>
													<Metadata>{reachSummary(owned.agent, projectNames.get(owned.agent.projectId ?? ""))}</Metadata>
													<Metadata>Registered {formatted(owned.agent.createdAt)}</Metadata>
												</span>
											{/snippet}
										</DirectoryRow>
										<DropdownMenu.Root>
											<DropdownMenu.Trigger>
												{#snippet child({ props })}
													<Button
														{...props}
														variant="ghost"
														size="icon-sm"
														aria-label={`Actions for ${owned.agent.name}`}
													>
														<Chisel name="more" />
													</Button>
												{/snippet}
											</DropdownMenu.Trigger>
											<DropdownMenu.Content align="end">
												{#if owned.agent.status === "active"}
													<DropdownMenu.Item
														onSelect={() => ask("rotate", owned.agent)}
													>
														<RotateCw aria-hidden="true" />
														Rotate credential
													</DropdownMenu.Item>
													<DropdownMenu.Item
														variant="destructive"
														onSelect={() => ask("disable", owned.agent)}
													>
														<UserX aria-hidden="true" />
														Disable agent
													</DropdownMenu.Item>
												{:else}
													<DropdownMenu.Item
														onSelect={() => ask("enable", owned.agent)}
													>
														<ShieldCheck aria-hidden="true" />
														Enable agent
													</DropdownMenu.Item>
												{/if}
											</DropdownMenu.Content>
										</DropdownMenu.Root>
									</li>
								{/each}
							</RowGroup>
						{/if}
					</section>
				{/if}

				<WorkspaceAgentHolds {workspace} settings={docHolds} locked={!mayOpenToWorkspace} />
			{/if}
</SettingsPage>

<ShortcutBar ids={["cursor-down", "cursor-open", "agent-register", "search", "help"]} />

{#if showRegister && !inlineRegistration}
	{@render registration(false)}
{/if}

<CredentialDialog
	open={issued !== null}
	agent={issued?.agent ?? null}
	value={issued?.value ?? ""}
	origin={page.url.origin}
	workspaceName={workspace.name}
	onclose={() => (issued = null)}
/>

<AgentLifecycle
	bind:open={confirming}
	action={asked?.action ?? "rotate"}
	agent={asked?.agent ?? null}
	{workspace}
	onchanged={apply}
/>
