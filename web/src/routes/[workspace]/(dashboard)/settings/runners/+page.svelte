<script lang="ts">
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import Server from "@lucide/svelte/icons/server";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { LastGood } from "#lib/settings/last-good.js";
	import StaleNotice from "#lib/settings/stale-notice.svelte";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { attempt } from "#lib/api/attempt.js";
	import { pollWhileVisible } from "#lib/api/polling.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { agentsPath } from "#lib/agents/agents.js";
	import AgentGroup from "#lib/runners/agent-group.svelte";
	import ConnectDialog from "#lib/runners/connect-dialog.svelte";
	import {
		failureMessage,
		awaitedRefreshMs,
		liveRefreshMs,
		machineFailure,
		type Codebase,
		type Runner,
		type RunnersView,
		withFolder,
		withMachine,
	} from "#lib/runners/runners.js";
	import { runnersPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? runnersPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let connecting = $state(false);
	let tokens = $state.raw<Record<string, string>>({});

	const lastGood = new LastGood<RunnersView>();

	const workspace = $derived(page.data.workspace);
	const refresh = () => invalidate(keys.page(page.route.id));
	const edits = new SettingEdits<RunnersView>(refresh);
	const reading = $derived(lastGood.read(workspace.id, preview?.view ?? data.view));
	const loaded = $derived(reading.view);
	const view = $derived(edits.over(loaded));
	const groups = $derived(view.kind === "ready" || view.kind === "empty" ? view.groups : []);
	const agents = $derived(preview?.agents ?? data.agents);
	const machines = $derived(groups.flatMap((group) => group.machines));
	const tokenShown = $derived(connecting && Object.keys(tokens).length > 0);

	$effect(() => {
		if (preview || view.kind === "forbidden" || view.kind === "no_agents") return;

		return pollWhileVisible(
			tokenShown ? lookForArrival : refresh,
			connecting ? awaitedRefreshMs : liveRefreshMs
		);
	});

	async function lookForArrival() {
		const seen = await attempt({
			run: () =>
				api.GET("/workspaces/{workspaceId}/runners", {
					params: { path: { workspaceId: workspace.id } },
				}),
		});

		if (seen.kind !== "done") return;
		if (seen.value.some((runner) => !machines.some((held) => held.id === runner.id))) await refresh();
	}

	const refused = (problem: unknown) =>
		failureMessage(machineFailure(problem as { status?: number }));

	function pause(machine: Runner) {
		void edits.perform({
			control: machine.id,
			loaded: () => loaded,
			change: withMachine(machine.id, (held) => ({ ...held, pausedAt: new Date().toISOString() })),
			run: () =>
				api.POST("/workspaces/{workspaceId}/runners/{runnerId}/pause", {
					params: { path: { workspaceId: workspace.id, runnerId: machine.id } },
				}),
			confirmed: answered,
			refused,
		});
	}

	function resume(machine: Runner) {
		void edits.perform({
			control: machine.id,
			loaded: () => loaded,
			change: withMachine(machine.id, (held) => ({ ...held, pausedAt: undefined })),
			run: () =>
				api.POST("/workspaces/{workspaceId}/runners/{runnerId}/resume", {
					params: { path: { workspaceId: workspace.id, runnerId: machine.id } },
				}),
			confirmed: answered,
			refused,
		});
	}

	function answered(answer: Runner) {
		return withMachine(answer.id, (held) => ({ ...answer, load: answer.load ?? held.load }));
	}

	function revoke(machine: Runner) {
		return edits.perform({
			control: `revoke:${machine.id}`,
			loaded: () => loaded,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/runners/{runnerId}", {
					params: { path: { workspaceId: workspace.id, runnerId: machine.id } },
				}),
			confirmed: () =>
				withMachine(machine.id, (held) => ({
					...held,
					status: "revoked",
					revokedAt: new Date().toISOString(),
				})),
			refused,
		});
	}

	function disconnect(codebase: Codebase) {
		return edits.perform({
			control: codebase.id,
			loaded: () => loaded,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/agents/{agentId}/codebases/{codebaseId}", {
					params: {
						path: {
							workspaceId: workspace.id,
							agentId: codebase.agentId,
							codebaseId: codebase.id,
						},
					},
				}),
			confirmed: withFolder,
			refused,
		});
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

			{#if preview?.failure}
				<Notice variant="destructive" title="Couldn’t update the runner">
					{failureMessage(preview.failure)}
				</Notice>
			{:else if reading.missed}
				<StaleNotice />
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
				<LoadFailure resource="the machines" retry />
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
						now={data.now}
						timezone={workspace.timezone}
						saving={(id) => edits.saving(id)}
						failureOf={(id) => edits.failure(id)}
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
	{machines}
	bind:tokens
/>
