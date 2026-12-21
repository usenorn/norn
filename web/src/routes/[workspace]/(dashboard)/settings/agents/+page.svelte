<script lang="ts">
	import Illustration from "#lib/components/norn/illustration.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import { goto, invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import RotateCw from "@lucide/svelte/icons/rotate-cw";
	import ShieldCheck from "@lucide/svelte/icons/shield-check";
	import UserX from "@lucide/svelte/icons/user-x";
	import * as AlertDialog from "#lib/components/ui/alert-dialog/index.js";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as InputGroup from "#lib/components/ui/input-group/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import AgentIcon from "#lib/agents/agent-icon.svelte";
	import CredentialDialog from "#lib/agents/credential-dialog.svelte";
	import RegisterAgentDialog from "#lib/agents/register-agent-dialog.svelte";
	import WorkspaceAgentHolds from "#lib/agents/workspace-agent-holds.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import { bindShortcut, holdShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { onDate } from "#lib/time.js";
	import {
		agentExecutionLabels,
		agentPath,
		approvalsPath,
		failureMessage,
		reachSummary,
		type Agent,
		type AgentFailure,
		type AgentListing,
		type WorkspaceAgent,
	} from "#lib/agents/agents.js";
	import { runnersPath } from "#lib/runners/runners.js";
	import { agentsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	type StatusFilter = "all" | Agent["status"];
	type AgentConfirmation = {
		kind: "rotate" | "disable" | "enable";
		owned: WorkspaceAgent;
	};
	type AgentMutation =
		| { kind: "idle" }
		| { kind: "rotating"; agentId: string }
		| { kind: "disabling"; agentId: string }
		| { kind: "enabling"; agentId: string };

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
	let confirmation = $state.raw<AgentConfirmation | null>(null);
	let mutation = $state.raw<AgentMutation>({ kind: "idle" });
	let localFailure = $state<AgentFailure | null>(null);
	let issuedAgent = $state.raw<Agent | null>(null);
	let issuedValue = $state("");
	let issuedByRotation = $state(false);
	let announced = $state("");
	let deliveredPreview = $state("");

	const workspace = $derived(data.workspace);
	const listing = $derived<AgentListing>(preview?.listing ?? data.listing);
	const teams = $derived(preview?.teams ?? data.teams);
	const grantable = $derived(preview?.grantable ?? data.grantable);
	const projects = $derived(preview?.projects ?? data.projects);
	const mayOpenToWorkspace = $derived(preview?.mayOpenToWorkspace ?? data.mayOpenToWorkspace);
	const docHolds = $derived(preview?.docHolds !== undefined ? preview.docHolds : data.docHolds);
	const projectNames = $derived(new Map(projects.map((project) => [project.id, project.name])));
	const allAgents = $derived(
		listing.kind === "ready" || listing.kind === "registered" ? listing.agents : []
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
	const busy = $derived(preview?.busy || mutation.kind !== "idle");
	const failure = $derived(preview?.failure ?? localFailure);
	const activeCount = $derived(allAgents.filter((owned) => owned.agent.status === "active").length);

	const cursor = listCursor(() => ({
		rows: visibleAgents,
		keyOf: (owned) => owned.agent.id,
		open: (owned) => void goto(agentPath(workspace.slug, owned.agent.id)),
	}));

	bindShortcut("agent-register", () => {
		if (showRegister && !busy && !inlineRegistration) registerOpen = true;
	});
	holdShortcuts(
		() => inlineRegistration || registerOpen || confirmation !== null || issuedAgent !== null
	);

	$effect(() => {
		const registered = listing.kind === "registered" ? listing : null;

		if (!registered || registered.value === deliveredPreview) return;

		deliveredPreview = registered.value;
		issuedAgent = registered.agent;
		issuedValue = registered.value;
		issuedByRotation = false;
	});

	function chooseStatus(value: string) {
		if (value === "all" || value === "active" || value === "disabled") status = value;
	}

	function openRegister(event: MouseEvent) {
		event.preventDefault();

		if (!busy) registerOpen = true;
	}

	function mutationFailure(problem: unknown): AgentFailure {
		if (!problem || typeof problem !== "object") return { kind: "unavailable" };
		if ("status" in problem && problem.status === 403) return { kind: "forbidden" };
		if (!("code" in problem)) return { kind: "unavailable" };

		switch (problem.code) {
			case "agent_owner_invalid":
				return { kind: "lifecycle_owner_invalid" };
			case "agent_disabled":
				return { kind: "disabled" };
			case "agent_active":
				return { kind: "active" };
			case "agent_authority_missing":
				return { kind: "authority_missing" };
			default:
				return { kind: "unavailable" };
		}
	}

	async function refresh(agentId: string) {
		await Promise.all([
			invalidate(keys.agents(workspace.id)),
			invalidate(keys.agent(workspace.id, agentId)),
		]);
	}

	function refreshAfterMutation(agentId: string) {
		void refresh(agentId).catch(() => undefined);
	}

	async function rotate(owned: WorkspaceAgent) {
		mutation = { kind: "rotating", agentId: owned.agent.id };
		localFailure = null;

		try {
			const { data: issued, error } = await api.POST(
				"/workspaces/{workspaceId}/agents/{agentId}/credential",
				{ params: { path: { workspaceId: workspace.id, agentId: owned.agent.id } } }
			);

			if (error || !issued) {
				localFailure = mutationFailure(error);

				return;
			}

			confirmation = null;
			issuedAgent = issued.agent;
			issuedValue = issued.value;
			issuedByRotation = true;
			announced = `${issued.agent.name} has a new credential.`;
			refreshAfterMutation(owned.agent.id);
		} catch {
			localFailure = { kind: "unavailable" };
		} finally {
			mutation = { kind: "idle" };
			confirmation = null;
		}
	}

	async function disable(owned: WorkspaceAgent) {
		mutation = { kind: "disabling", agentId: owned.agent.id };
		localFailure = null;

		try {
			const { error } = await api.DELETE("/workspaces/{workspaceId}/agents/{agentId}", {
				params: { path: { workspaceId: workspace.id, agentId: owned.agent.id } },
			});

			if (error) {
				localFailure = mutationFailure(error);

				return;
			}

			confirmation = null;
			announced = `${owned.agent.name} is disabled.`;
			refreshAfterMutation(owned.agent.id);
		} catch {
			localFailure = { kind: "unavailable" };
		} finally {
			mutation = { kind: "idle" };
			confirmation = null;
		}
	}

	async function enable(owned: WorkspaceAgent) {
		mutation = { kind: "enabling", agentId: owned.agent.id };
		localFailure = null;

		try {
			const { data: issued, error } = await api.POST(
				"/workspaces/{workspaceId}/agents/{agentId}/enable",
				{ params: { path: { workspaceId: workspace.id, agentId: owned.agent.id } } }
			);

			if (error || !issued) {
				localFailure = mutationFailure(error);

				return;
			}

			confirmation = null;
			issuedAgent = issued.agent;
			issuedValue = issued.value;
			issuedByRotation = true;
			announced = `${issued.agent.name} is active with a new credential.`;
			refreshAfterMutation(owned.agent.id);
		} catch {
			localFailure = { kind: "unavailable" };
		} finally {
			mutation = { kind: "idle" };
			confirmation = null;
		}
	}

	async function registered(agent: Agent, value: string) {
		issuedAgent = agent;
		issuedValue = value;
		issuedByRotation = false;
		announced = `${agent.name} is registered.`;
		await invalidate(keys.agents(workspace.id));
	}

	function confirm() {
		const pending = confirmation;

		if (!pending) return;
		if (pending.kind === "rotate") void rotate(pending.owned);
		if (pending.kind === "disable") void disable(pending.owned);
		if (pending.kind === "enable") void enable(pending.owned);
	}

	function formatted(instant: string): string {
		return onDate(instant, workspace.timezone);
	}

	function closeCredential() {
		issuedAgent = null;
		issuedValue = "";
	}
</script>

{#snippet registration(inline: boolean)}
	<RegisterAgentDialog
		open={!inline && registerOpen}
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
		disabled={busy}
		onclose={() => (registerOpen = false)}
		onissued={registered}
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
				<Button href={registerHref} size="sm" disabled={busy} onclick={openRegister}>
					<Chisel name="add" />
					Register
				</Button>
			{/if}
		</div>
	{/snippet}

			<p class="sr-only" aria-live="polite" aria-atomic="true">{announced}</p>

			{#if inlineRegistration && showRegister}
				{@render registration(true)}
			{:else}
				{#if failure}
					<Notice variant="destructive" title="Agent action failed">
						{failureMessage(failure)}
					</Notice>
				{/if}

				{#if listing.kind === "forbidden"}
					<Notice variant="muted" title="You may not manage agents here">
						Ask an administrator of {workspace.name}.
					</Notice>
				{:else if listing.kind === "unavailable"}
					<Notice variant="destructive" title="Could not load the agents">
						Check your connection and reload.
					</Notice>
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
									disabled={busy}
								/>
							</InputGroup.Root>
							<div class="w-30 shrink-0 sm:w-40">
								<Select.Root
									type="single"
									value={status}
									onValueChange={chooseStatus}
									disabled={busy}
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
											<DropdownMenu.Trigger disabled={busy}>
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
														onSelect={() => (confirmation = { kind: "rotate", owned })}
													>
														<RotateCw aria-hidden="true" />
														Rotate credential
													</DropdownMenu.Item>
													<DropdownMenu.Item
														variant="destructive"
														onSelect={() => (confirmation = { kind: "disable", owned })}
													>
														<UserX aria-hidden="true" />
														Disable agent
													</DropdownMenu.Item>
												{:else}
													<DropdownMenu.Item
														onSelect={() => (confirmation = { kind: "enable", owned })}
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
	open={issuedAgent !== null}
	agent={issuedAgent}
	value={issuedValue}
	origin={page.url.origin}
	workspaceName={workspace.name}
	rotated={issuedByRotation}
	onclose={closeCredential}
/>

<AlertDialog.Root
	open={confirmation !== null}
	onOpenChange={(open) => {
		if (!open && mutation.kind === "idle") confirmation = null;
	}}
>
	<AlertDialog.Content size="sm">
		<AlertDialog.Header>
			<AlertDialog.Title>
				{#if confirmation?.kind === "rotate"}
					Rotate {confirmation.owned.agent.name}'s credential?
				{:else if confirmation?.kind === "disable"}
					Disable {confirmation.owned.agent.name}?
				{:else if confirmation?.kind === "enable"}
					Enable {confirmation.owned.agent.name}?
				{/if}
			</AlertDialog.Title>
			<AlertDialog.Description>
				{#if confirmation?.kind === "rotate"}
					The current credential stops working immediately. The replacement is shown once.
				{:else if confirmation?.kind === "disable"}
					Its credential stops working immediately. Its saved authority stays available if you
					enable it later.
				{:else if confirmation?.kind === "enable"}
					Its latest saved authority is restored and a fresh credential is shown once.
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			{#if busy}
				<Button variant="outline" disabled>Cancel</Button>
			{:else}
				<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			{/if}
			<AlertDialog.Action
				variant={confirmation?.kind === "disable" ? "destructive" : "default"}
				disabled={busy}
				onclick={confirm}
			>
				{#if mutation.kind === "rotating"}
					Rotating…
				{:else if mutation.kind === "disabling"}
					Disabling…
				{:else if mutation.kind === "enabling"}
					Enabling…
				{:else if confirmation?.kind === "rotate"}
					Rotate credential
				{:else if confirmation?.kind === "disable"}
					Disable agent
				{:else if confirmation?.kind === "enable"}
					Enable agent
				{/if}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
