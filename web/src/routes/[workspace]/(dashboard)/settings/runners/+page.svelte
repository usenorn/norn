<script lang="ts">
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import Server from "@lucide/svelte/icons/server";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { agentsPath } from "#lib/agents/agents.js";
	import AgentGroup from "#lib/runners/agent-group.svelte";
	import ConnectDialog from "#lib/runners/connect-dialog.svelte";
	import {
		failureMessage,
		liveRefreshMs,
		machineFailure,
		type Codebase,
		type Runner,
		type RunnerFailure,
		type RunnersView,
	} from "#lib/runners/runners.js";
	import { runnersPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? runnersPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let failure = $state.raw<RunnerFailure | null>(null);
	let busyMachine = $state("");
	let busyCodebase = $state("");
	let copied = $state("");
	let connecting = $state(false);

	const workspace = $derived(page.data.workspace);
	const view = $derived<RunnersView>(preview?.view ?? data.view);
	const shown = $derived(preview?.failure ?? failure);
	const groups = $derived(view.kind === "ready" || view.kind === "empty" ? view.groups : []);
	const agents = $derived(preview?.agents ?? data.agents);

	$effect(() => {
		if (view.kind !== "ready") return;

		const timer = setInterval(() => {
			void invalidate(keys.page(page.route.id));
		}, liveRefreshMs);

		return () => clearInterval(timer);
	});

	async function copy(text: string) {
		try {
			await navigator.clipboard.writeText(text);
			copied = text;
		} catch {
			copied = "";
		}
	}

	async function settle(work: () => Promise<{ error?: unknown }>, machineId: string, codebaseId: string) {
		busyMachine = machineId;
		busyCodebase = codebaseId;
		failure = null;

		try {
			const { error } = await work();

			if (error) {
				failure = machineFailure(error as { status?: number });

				return;
			}

			await invalidate(keys.page(page.route.id));
		} catch {
			failure = { kind: "unavailable" };
		} finally {
			busyMachine = "";
			busyCodebase = "";
		}
	}

	function pause(machine: Runner) {
		void settle(
			() =>
				api.POST("/workspaces/{workspaceId}/runners/{runnerId}/pause", {
					params: { path: { workspaceId: workspace.id, runnerId: machine.id } },
				}),
			machine.id,
			""
		);
	}

	function resume(machine: Runner) {
		void settle(
			() =>
				api.POST("/workspaces/{workspaceId}/runners/{runnerId}/resume", {
					params: { path: { workspaceId: workspace.id, runnerId: machine.id } },
				}),
			machine.id,
			""
		);
	}

	function revoke(machine: Runner) {
		void settle(
			() =>
				api.DELETE("/workspaces/{workspaceId}/runners/{runnerId}", {
					params: { path: { workspaceId: workspace.id, runnerId: machine.id } },
				}),
			machine.id,
			""
		);
	}

	function disconnect(codebase: Codebase) {
		void settle(
			() =>
				api.DELETE("/workspaces/{workspaceId}/agents/{agentId}/codebases/{codebaseId}", {
					params: {
						path: {
							workspaceId: workspace.id,
							agentId: codebase.agentId,
							codebaseId: codebase.id,
						},
					},
				}),
			"",
			codebase.id
		);
	}
</script>

<svelte:head><title>Runners · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Runners"
	description="Machines that execute delegated work on behalf of an agent."
	Icon={Server}
	meta={`${groups.length} agent groups`}
>
	{#snippet actions()}
		{#if view.kind === "ready" || view.kind === "empty"}
			<Button size="sm" onclick={() => (connecting = true)}>Connect a machine</Button>
		{/if}
	{/snippet}
			<SupportingText>
				A runner is one computer bound to one of your agents. It is where delegated work actually
				runs: it holds the folders, starts the coding agent and puts the change up for review.
				Machines are grouped by the agent they act as, because a runner is not an identity of its
				own.
			</SupportingText>

			{#if shown}
				<Notice variant="destructive" title="Couldn’t update the runner">
					{failureMessage(shown)}
				</Notice>
			{/if}

			{#if view.kind === "loading"}
				<LoadingStack label="Loading runners">
					<Skeleton class="h-20 w-full" />
					<Skeleton class="h-20 w-full" />
				</LoadingStack>
			{:else if view.kind === "forbidden"}
				<Notice variant="muted" title="You may not read the machines here">
					You see the machines of agents you own, and an administrator of {workspace.name} sees
					every machine. Ask one of them if a machine you expected is missing.
				</Notice>
			{:else if view.kind === "unavailable"}
				<Notice variant="destructive" title="Could not load the machines">
					Check your connection and reload.
				</Notice>
			{:else if view.kind === "no_agents"}
				<Empty.Root>
					<Empty.Media variant="icon"><Server aria-hidden="true" /></Empty.Media>
					<Empty.Header>
						<Empty.Title>No agents available</Empty.Title>
						<Empty.Description>
						A machine acts as an agent, and this workspace has none yet. Register an agent first;
						a computer can then be bound to it, and delegated work runs there.
						</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<Button variant="secondary" size="sm" href={agentsPath(workspace.slug)}>
							Register an agent
						</Button>
					</Empty.Content>
				</Empty.Root>
			{:else}
				{#each groups as group (group.agent.id)}
					<AgentGroup
						{group}
						workspaceSlug={workspace.slug}
						now={page.data.now}
						timezone={workspace.timezone}
						{busyMachine}
						{busyCodebase}
						{copied}
						oncopy={copy}
						onconnect={() => (connecting = true)}
						onpause={pause}
						onresume={resume}
						onrevoke={revoke}
						ondisconnect={disconnect}
					/>
				{/each}
			{/if}
</SettingsPage>

<ConnectDialog
	bind:open={connecting}
	workspaceId={workspace.id}
	{agents}
	{copied}
	oncopy={copy}
/>
