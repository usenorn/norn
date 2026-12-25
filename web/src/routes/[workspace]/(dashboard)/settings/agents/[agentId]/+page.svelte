<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { navigating, page } from "$app/state";
	import Gauge from "@lucide/svelte/icons/gauge";
	import Power from "@lucide/svelte/icons/power";
	import RotateCw from "@lucide/svelte/icons/rotate-cw";
	import * as Tabs from "#lib/components/ui/tabs/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Tag from "#lib/components/norn/tag.svelte";
	import ActivityFeedView from "#lib/activity/activity-feed.svelte";
	import AgentCapabilitiesManager from "#lib/agents/agent-capabilities-manager.svelte";
	import AgentExecutionForm from "#lib/agents/agent-execution-form.svelte";
	import AgentIcon from "#lib/agents/agent-icon.svelte";
	import AgentInstructionsForm from "#lib/agents/agent-instructions-form.svelte";
	import AgentAuthorityForm from "#lib/agents/agent-authority-form.svelte";
	import AgentScopeForm from "#lib/agents/agent-scope-form.svelte";
	import AgentTelegramPanel from "#lib/agents/agent-telegram-panel.svelte";
	import AgentTestConversation from "#lib/agents/agent-test-conversation.svelte";
	import AgentLifecycle from "#lib/agents/agent-lifecycle.svelte";
	import { agentTab, agentTabs } from "#lib/agents/agent-tabs.js";
	import { api } from "#lib/api/index.js";
	import { attempt, unknownLine, type ApiResult } from "#lib/api/attempt.js";
	import { Further } from "#lib/api/further.svelte.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import { keys } from "#lib/api/keys.js";
	import { holdShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { onDate, onDateAndTime } from "#lib/time.js";
	import {
		agentExecutionLabels,
		permissionLabel,
		beyondGrant,
		reachSummary,
		type AgentExecution,
		type AgentScope,
		agentsPath,
		type Agent,
		type WorkspaceAgent,
	} from "#lib/agents/agents.js";
	import {
		agentLibraryPath,
		agentRows,
		connectOutcome,
		fieldProblems,
		type AgentCapabilities,
		type AgentLibraryListing,
	} from "#lib/agents/agent-capabilities.js";
	import type { AgentAuthority } from "#lib/agents/agent-authority-schema.js";
	import { agentInstructionsMessage } from "#lib/agents/instructions.js";
	import { deploymentPreview } from "#lib/auth/preview.js";
	import {
		agentAuthorityFailureMessage,
		agentActivityPage,
		agentAuthorityFailure,
		agentLifecycleFailure,
		agentLifecycleFailureMessage,
		type AgentRecord,
		type AgentSaveRefusal,
		type AgentLifecycleAction,
	} from "#lib/agents/agent-record.js";
	import { runnersPath } from "#lib/runners/runners.js";
	import type { ActivityEvent, ActivityFeed } from "#lib/activity/activity.js";
	import type { TelegramPanel } from "#lib/agents/telegram.js";
	import { agentRecordPreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import SettingsBody from "#lib/settings/settings-body.svelte";
	import SettingsBackBar from "#lib/settings/settings-back-bar.svelte";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? agentRecordPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let changed = $state.raw<{ over: AgentRecord; value: WorkspaceAgent } | null>(null);
	let lifecycle = $state<AgentLifecycleAction>("rotate");
	let confirming = $state(false);

	const workspace = $derived(data.workspace);
	const record = $derived<AgentRecord>(
		preview?.record ??
			(changed?.over === data.record ? { kind: "ready", value: changed.value } : data.record)
	);
	const agent = $derived(record.kind === "ready" ? record.value : null);
	const arriving = $derived(
		navigating.to && !navigating.shallow && navigating.to.url.pathname === page.url.pathname
			? navigating.to.url.searchParams
			: null
	);
	const tab = $derived(preview?.tab ?? agentTab(arriving ?? page.url.searchParams));
	const panel = $derived(data.panel);
	const capabilities = $derived<AgentCapabilities>(
		preview?.capabilities ??
			(panel.kind === "capabilities" ? panel.capabilities : { kind: "loading" })
	);
	const library = $derived<AgentLibraryListing>(
		preview?.library ?? (panel.kind === "capabilities" ? panel.library : { kind: "loading" })
	);
	const telegram = $derived<TelegramPanel>(
		preview?.telegram ?? (panel.kind === "telegram" ? panel.telegram : { kind: "loading" })
	);
	const feed = $derived<ActivityFeed>(
		preview?.activity ?? (panel.kind === "activity" ? panel.feed : { kind: "loading" })
	);
	const history = new Further<ActivityEvent>(() => ({
		source: feed,
		scope: page.params.agentId ?? "",
		nextCursor: feed.kind === "ready" ? feed.nextCursor : undefined,
		read: readHistory,
		keyOf: (event) => event.id,
	}));
	const activity = $derived<ActivityFeed>(
		feed.kind === "ready"
			? { kind: "ready", events: history.after(feed.events), nextCursor: history.nextCursor }
			: feed
	);
	const outcome = $derived(preview?.outcome ?? connectOutcome(page.url));
	const selfHosted = $derived(deploymentPreview(page.url)?.selfHosted ?? data.selfHosted);
	const administrator = $derived(
		(preview?.role ?? data.members.find((member) => member.accountId === data.member.id)?.role) === "admin"
	);
	const teams = $derived(data.teams ?? []);
	const activeTeams = $derived(teams.filter((team) => team.status === "active"));
	const grantable = $derived(preview?.grantable !== undefined ? preview.grantable : data.grantable);
	const projects = $derived(
		preview?.projects ?? data.projects.filter((project) => !project.archived)
	);

	holdShortcuts(() => confirming);

	function openTab(value: string) {
		const next = new URL(page.url.href);

		next.search = "";
		if (value !== "overview") next.searchParams.set("tab", value);

		void goto(next, { replace: true, reset: false });
	}

	async function readHistory(cursor: string) {
		const outcome = await attempt({
			run: () =>
				api.GET("/workspaces/{workspaceId}/agents/{agentId}/activity", {
					params: {
						path: { workspaceId: workspace.id, agentId: page.params.agentId ?? "" },
						query: { limit: agentActivityPage, cursor },
					},
				}),
		});

		return outcome.kind === "done"
			? { rows: outcome.value.events, nextCursor: outcome.value.nextCursor }
			: null;
	}

	function ask(action: AgentLifecycleAction) {
		lifecycle = action;
		confirming = true;
	}

	function apply(value: WorkspaceAgent) {
		changed = { over: data.record, value };
	}

	function lifecycleChanged(next: Agent) {
		if (!agent) return;

		apply({ ...agent, agent: next });
		void invalidate(keys.agent(workspace.id, next.id));
		void invalidate(keys.members(workspace.id));
	}

	async function save(
		said: string,
		run: (path: { workspaceId: string; agentId: string }) => Promise<ApiResult<WorkspaceAgent>>,
		refused: (problem: unknown, status: number) => AgentSaveRefusal = (problem, status) => ({
			line: agentLifecycleFailureMessage(agentLifecycleFailure(problem, status)),
		})
	): Promise<AgentSaveRefusal | null> {
		if (!agent) return null;

		const path = { workspaceId: workspace.id, agentId: agent.agent.id };
		const outcome = await attempt({ run: () => run(path) });

		if (outcome.kind === "unknown") return { line: unknownLine };
		if (outcome.kind === "refused") return refused(outcome.problem, outcome.status);

		apply(outcome.value);
		showSuccess(said);

		return null;
	}

	function fieldCode(problem: unknown, field: string): string | undefined {
		return fieldProblems(problem).find((entry) => entry.field === field)?.code;
	}

	function saveInstructions(body: { instructions: string }) {
		return save(
			"Instructions saved.",
			(path) =>
				api.PUT("/workspaces/{workspaceId}/agents/{agentId}/instructions", {
					params: { path },
					body,
				}),
			(problem, status) => {
				const code = fieldCode(problem, "instructions");

				return code
					? { line: agentInstructionsMessage(code), onField: true }
					: { line: agentLifecycleFailureMessage(agentLifecycleFailure(problem, status)) };
			}
		);
	}

	function saveScope({ scope, projectId }: { scope: AgentScope; projectId: string }) {
		return save(
			"Scope saved.",
			(path) =>
				api.PUT("/workspaces/{workspaceId}/agents/{agentId}/scope", {
					params: { path },
					body: { scope, projectId: scope === "project" ? projectId : undefined },
				}),
			(problem, status) =>
				fieldCode(problem, "projectId")
					? {
							line: "Choose the project whose members may hand this agent work.",
							onField: true,
						}
					: { line: agentLifecycleFailureMessage(agentLifecycleFailure(problem, status)) }
		);
	}

	function saveAuthority({ scopes, allTeams, teamIds }: AgentAuthority) {
		return save(
			"Permissions saved.",
			(path) =>
				api.PUT("/workspaces/{workspaceId}/agents/{agentId}/authority", {
					params: { path },
					body: { scopes, allTeams, teamIds: allTeams ? undefined : teamIds },
				}),
			(problem, status) => ({
				line: agentAuthorityFailureMessage(
					agentAuthorityFailure(problem, status, beyondGrant(scopes, grantable))
				),
			})
		);
	}

	function saveExecution(body: { execution: AgentExecution }) {
		return save("Execution saved.", (path) =>
			api.PUT("/workspaces/{workspaceId}/agents/{agentId}/execution", { params: { path }, body })
		);
	}

	function when(instant: string): string {
		return onDateAndTime(instant, workspace.timezone);
	}

	function teamName(teamId: string): string {
		const team = teams.find((candidate) => candidate.id === teamId);

		return team ? `${team.key} · ${team.name}` : "Team unavailable";
	}
</script>

<svelte:head>
	<title>{agent?.agent.name ?? "Agent"} · {workspace.name} · Norn</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<SettingsBody>
		{#snippet header()}
			<SettingsBackBar href={agentsPath(workspace.slug)} label="Agents">
				{#snippet trailing()}
					<a
						href={runnersPath(workspace.slug)}
						class="text-sm text-muted-foreground motion-control hover:text-ink-900"
					>
						Runners
					</a>
				{/snippet}
			</SettingsBackBar>
			{#if !agent}<h1 class="sr-only">Agent details</h1>{/if}
		{/snippet}
		{#if record.kind === "loading"}
			<div class="flex flex-col gap-5" role="status" aria-busy="true" aria-label="Loading agent">
				<div class="flex items-start gap-3">
					<Skeleton class="size-9" />
					<div class="flex flex-1 flex-col gap-2">
						<Skeleton class="h-5 w-44" />
						<Skeleton class="h-3 w-full max-w-96" />
					</div>
				</div>
				<Skeleton class="h-9 w-full" />
				<div class="grid gap-4 md:grid-cols-2">
					<Skeleton class="h-56 w-full" />
					<Skeleton class="h-56 w-full" />
				</div>
			</div>
		{:else if record.kind === "missing"}
			<Notice variant="muted" title="Agent unavailable">
				It may have been removed with its workspace.
			</Notice>
		{:else if record.kind === "forbidden"}
			<Notice variant="muted" title="You need access to view this agent">
				Ask a workspace administrator for access.
			</Notice>
		{:else if record.kind === "authority_missing"}
			<Notice variant="warning" title="This agent has no authority to restore">
				Return to the roster and register a replacement agent.
				{#snippet actions()}
					<Button href={agentsPath(workspace.slug)} variant="secondary" size="sm">
						Return to agents
					</Button>
				{/snippet}
			</Notice>
		{:else if record.kind === "unavailable"}
			<LoadFailure
				resource="the agent"
				retry
				source={keys.agent(workspace.id, page.params.agentId ?? "")}
			/>
		{:else if agent}
			<section class="flex flex-col gap-4 border-b border-line-subtle pb-5 sm:flex-row sm:items-start sm:justify-between">
				<div class="flex min-w-0 items-start gap-3">
					<AgentIcon icon={agent.agent.icon} class="size-9" />
					<div class="min-w-0">
						<ActionGroup>
							<Heading as="h1" size="subtitle" class="truncate">{agent.agent.name}</Heading>
							<Tag name={agent.agent.status === "active" ? "Active" : "Disabled"} />
						</ActionGroup>
						<p class="mt-1 text-sm text-muted-foreground">
							Acts for {agent.ownerName || agent.ownerEmail || "somebody who has left"}
						</p>
					</div>
				</div>
				<div class="flex flex-none flex-wrap gap-2">
					{#if agent.agent.status === "active"}
						<Button
							variant="secondary"
							size="sm"
							onclick={() => ask("rotate")}
						>
							<RotateCw aria-hidden="true" />
							New credential
						</Button>
						<Button
							variant="ghost"
							size="sm"
							onclick={() => ask("disable")}
						>
							<Power aria-hidden="true" />
							Disable
						</Button>
					{:else}
						<Button
							size="sm"
							onclick={() => ask("enable")}
						>
							<Power aria-hidden="true" />
							Enable agent
						</Button>
					{/if}
				</div>
			</section>

			{#key agent.agent.id}
				<Tabs.Root value={tab} onValueChange={openTab} class="gap-0">
					<Tabs.List variant="line" class="w-full justify-start overflow-x-auto">
						{#each agentTabs as { value, label } (value)}
							<Tabs.Trigger {value} class="flex-none">{label}</Tabs.Trigger>
						{/each}
					</Tabs.List>

					<Tabs.Content value="overview" class="pt-5">
						<div class="grid gap-5 lg:grid-cols-[minmax(0,3fr)_minmax(16rem,2fr)]">
							<section class="min-w-0">
								<Heading>Authority</Heading>
								<p class="mt-1 text-sm leading-normal text-muted-foreground text-pretty">
									Read-only summary of what the latest credential permits.
								</p>

								<div class="mt-3 border border-line-subtle bg-paper-0">
									<div class="border-b border-line-subtle p-4">
										<div class="flex items-center gap-2 text-sm font-medium text-ink-900">
											<Chisel name="api-key" />
											Permissions
										</div>
										<ul class="mt-3 divide-y divide-line-subtle border border-line-subtle bg-paper-1">
											{#each agent.authority.scopes as scope (scope)}
												<li class="flex flex-col gap-0.5 p-2.5 sm:flex-row sm:items-center sm:justify-between sm:gap-3">
													<span class="text-sm text-ink-900">{permissionLabel(scope)}</span>
													<code class="font-mono text-xs text-muted-foreground">{scope}</code>
												</li>
											{/each}
										</ul>
									</div>

									<div class="p-4">
										<div class="flex items-center gap-2 text-sm font-medium text-ink-900">
											<Chisel name="teams" />
											Team reach
										</div>
										{#if agent.authority.allTeams}
											<p class="mt-2 text-sm text-muted-foreground">Every team its owner may reach.</p>
										{:else}
											<ul class="mt-2 flex flex-col gap-1">
												{#each agent.authority.teamIds as teamId (teamId)}
													<li class="text-sm text-muted-foreground" title={teamId}>{teamName(teamId)}</li>
												{/each}
											</ul>
										{/if}
									</div>
								</div>
							</section>

							<div class="flex min-w-0 flex-col gap-4">
								<section class="border border-line-subtle bg-paper-0 p-4">
									<div class="flex items-center gap-2 text-sm font-medium text-ink-900">
										<Gauge aria-hidden="true" />
										Action allowance
									</div>
									<p class="mt-2 text-2xl font-medium tracking-snug text-ink-900">{agent.agent.actionLimit}</p>
									<SupportingText size="caption">changes each minute</SupportingText>
								</section>

								<section class="border border-line-subtle bg-paper-0 p-4">
									<Heading size="small">Record</Heading>
									<dl class="mt-3 grid gap-3 text-sm">
										<div>
											<dt class="text-xs text-muted-foreground">Owner</dt>
											<dd class="mt-0.5 text-ink-900">{agent.ownerName || agent.ownerEmail}</dd>
										</div>
										<div>
											<dt class="text-xs text-muted-foreground">Execution</dt>
											<dd class="mt-0.5 text-ink-900">{agentExecutionLabels[agent.agent.execution]}</dd>
										</div>
										<div>
											<dt class="text-xs text-muted-foreground">Registered</dt>
											<dd class="mt-0.5 text-ink-900">{onDate(agent.agent.createdAt, workspace.timezone)}</dd>
										</div>
										{#if agent.agent.disabledAt}
											<div>
												<dt class="text-xs text-muted-foreground">Disabled</dt>
												<dd class="mt-0.5 text-ink-900">{onDate(agent.agent.disabledAt, workspace.timezone)}</dd>
											</div>
										{/if}
									</dl>
								</section>
							</div>
						</div>
					</Tabs.Content>

					<Tabs.Content value="execution" class="pt-5">
						<div class="flex flex-col gap-4">
							<SupportingText>
								{agent.agent.execution === "hosted"
									? "Norn runs this agent itself, so it needs no runner. It cannot be handed issues while it is hosted."
									: "This agent works on a runner its owner enrolled. Its computers are listed on the"}
								{#if agent.agent.execution === "runner"}
									<Button href={runnersPath(workspace.slug)} variant="link" size="inline">runners screen</Button>.
								{/if}
							</SupportingText>

							<AgentExecutionForm
								execution={agent.agent.execution}
								onsave={saveExecution}
							/>

							{#if agent.agent.execution === "hosted"}
								{#if agent.agent.status === "active"}
									{#key preview?.conversation ?? agent.agent.id}
										<AgentTestConversation
											workspace={{ id: workspace.id, slug: workspace.slug }}
											agentId={agent.agent.id}
											{administrator}
											{selfHosted}
											opened={preview?.conversation}
										/>
									{/key}
								{:else}
									<Notice variant="muted" title="This agent is disabled">
										Enable it to test it here.
									</Notice>
								{/if}
							{/if}
						</div>
					</Tabs.Content>

					<Tabs.Content value="capabilities" class="pt-5">
						<div class="flex flex-col gap-4">
							<SupportingText>
								What this agent's runs start with. Skills and servers shared across agents live in the
								<Button href={agentLibraryPath(workspace.slug)} variant="link" size="inline">agent library</Button>.
							</SupportingText>
							{#if panel.kind === "capabilities"}
								<AgentCapabilitiesManager
									workspace={{ id: workspace.id, slug: workspace.slug }}
									agentId={agent.agent.id}
									rows={agentRows(capabilities)}
									{library}
									canManage
									canManageLibrary={administrator}
									{selfHosted}
									connectForm={panel.connectForm}
									{outcome}
									dialog={preview?.dialog}
								/>
							{:else}
								{@render arrivingPanel()}
							{/if}
						</div>
					</Tabs.Content>

					<Tabs.Content value="telegram" class="pt-5">
						{#if panel.kind === "telegram"}
							{#key preview?.telegramOutcome ?? agent.agent.id}
								<AgentTelegramPanel
									workspace={{ id: workspace.id, slug: workspace.slug }}
									agentId={agent.agent.id}
									agentName={agent.agent.name}
									hosted={agent.agent.execution === "hosted"}
									active={agent.agent.status === "active"}
									panel={telegram}
									connectForm={panel.connectForm}
									{selfHosted}
									timezone={workspace.timezone}
									opened={preview?.telegramOutcome}
								/>
							{/key}
						{:else}
							{@render arrivingPanel()}
						{/if}
					</Tabs.Content>

					<Tabs.Content value="scope" class="pt-5">
						<div class="flex flex-col gap-4">
							<SupportingText>
								{reachSummary(
									agent.agent,
									projects.find((project) => project.id === agent.agent.projectId)?.name
								)}. Seeing this page, disabling the agent and rotating its credential stay with
								its owner and the workspace's administrators whatever this says.
							</SupportingText>

							<AgentScopeForm
								scope={agent.agent.scope}
								projectId={agent.agent.projectId ?? ""}
								{projects}
								mayOpenToWorkspace={administrator}
								onsave={saveScope}
							/>

							<section class="flex flex-col gap-4" aria-labelledby="agent-authority-title">
								<div>
									<Heading id="agent-authority-title">
										Authority
									</Heading>
									<p class="mt-1 text-sm leading-normal text-muted-foreground text-pretty">
										What the agent may do and which teams it reaches. It keeps its credential, and its
										next request is checked against what you save.
									</p>
								</div>

								{#if agent.agent.status !== "active"}
									<SupportingText>
										This agent is disabled. Enable it before changing what it may do.
									</SupportingText>
								{/if}

								<AgentAuthorityForm
										scopes={agent.authority.scopes}
										allTeams={agent.authority.allTeams}
										teamIds={agent.authority.teamIds}
										teams={activeTeams}
										{grantable}
										locked={agent.agent.status !== "active"}
										refusal={preview?.authorityFailure
											? agentAuthorityFailureMessage(preview.authorityFailure)
											: null}
										onsave={saveAuthority}
									/>
							</section>
						</div>
					</Tabs.Content>

					<Tabs.Content value="instructions" class="pt-5">
						<div class="flex flex-col gap-4">
							<SupportingText>
								Kept against this agent, alongside the workspace's instructions and a project's.
								Nothing hands them to the agent when it runs yet.
							</SupportingText>

							<AgentInstructionsForm
								instructions={agent.agent.agentInstructions ?? ""}
								onsave={saveInstructions}
							/>
						</div>
					</Tabs.Content>

					<Tabs.Content value="activity" class="pt-5">
						<div class="flex flex-col gap-4">
							<SupportingText>
								Everything this agent has done across the work it could reach. The computers it
								acts on are listed on the
								<Button href={runnersPath(workspace.slug)} variant="link" size="inline">runners screen</Button>.
							</SupportingText>
							{#if activity.kind === "unavailable"}
								<LoadFailure resource="the activity history" retry />
							{:else}
								<ActivityFeedView
									feed={activity}
									{when}
									paging={{ kind: history.loading ? "loading" : history.failed ? "unavailable" : "idle" }}
									emptyLine="This agent has not done anything yet."
									onmore={() => history.more()}
								/>
							{/if}
						</div>
					</Tabs.Content>
				</Tabs.Root>
			{/key}
		{/if}
	</SettingsBody>
</div>

{#snippet arrivingPanel()}
	<div class="flex flex-col gap-3" aria-busy="true" aria-label="Loading">
		<Skeleton class="h-28 w-full" />
		<Skeleton class="h-28 w-full" />
	</div>
{/snippet}

<AgentLifecycle
	bind:open={confirming}
	action={lifecycle}
	agent={agent?.agent ?? null}
	{workspace}
	onchanged={lifecycleChanged}
/>
