<script lang="ts">
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Cable from "@lucide/svelte/icons/cable";
	import Puzzle from "@lucide/svelte/icons/puzzle";
	import { keys } from "#lib/api/keys.js";
	import { api } from "#lib/api/index.js";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import {
		agentLibraryPath,
		capabilityFailure,
		capabilityFailureMessage,
		mcpServerSummary,
		type AgentCapabilityFailure,
		type AgentCapabilityKind,
		type AgentLibraryListing,
		type AgentMcpServer,
		type AgentSkill,
	} from "./agent-capabilities";

	let {
		open = $bindable(false),
		kind,
		listing,
		workspaceId,
		workspaceSlug,
		agentId,
		skills,
		servers,
		onskill,
		onserver,
	}: {
		open?: boolean;
		kind: AgentCapabilityKind;
		listing: AgentLibraryListing["kind"];
		workspaceId: string;
		workspaceSlug: string;
		agentId: string;
		skills: AgentSkill[];
		servers: AgentMcpServer[];
		onskill: (skill: AgentSkill) => void;
		onserver: (server: AgentMcpServer) => void;
	} = $props();

	let attaching = $state<string | null>(null);
	let failure = $state<AgentCapabilityFailure | null>(null);

	const items = $derived(
		kind === "skill"
			? skills.map((skill) => ({ id: skill.id, name: skill.name, line: skill.description }))
			: servers.map((server) => ({ id: server.id, name: server.name, line: mcpServerSummary(server) }))
	);

	$effect(() => {
		if (open) failure = null;
	});

	async function attach(id: string) {
		attaching = id;
		failure = null;

		try {
			const { error, response } =
				kind === "skill"
					? await api.PUT("/workspaces/{workspaceId}/agents/{agentId}/library-skills/{skillId}", {
							params: { path: { workspaceId, agentId, skillId: id } },
						})
					: await api.PUT("/workspaces/{workspaceId}/agents/{agentId}/library-mcp-servers/{serverId}", {
							params: { path: { workspaceId, agentId, serverId: id } },
						});

			if (error) {
				failure = capabilityFailure(error, response.status);

				return;
			}

			const skill = kind === "skill" ? skills.find((item) => item.id === id) : undefined;
			const server = kind === "mcp" ? servers.find((item) => item.id === id) : undefined;

			if (skill) onskill(skill);
			if (server) onserver(server);
			open = false;
		} catch {
			failure = { kind: "unavailable" };
		} finally {
			attaching = null;
		}
	}
</script>

<Dialog.Root
	{open}
	onOpenChange={(next) => {
		if (attaching === null) open = next;
	}}
>
	<Dialog.Content variant="scrollable" class="sm:max-w-120">
		<Dialog.Header>
			<Dialog.Title>{kind === "skill" ? "Use a library skill" : "Use a library MCP server"}</Dialog.Title>
			<Dialog.Description>
				The agent uses the library copy, so a change made in the library reaches every agent that uses it.
			</Dialog.Description>
		</Dialog.Header>

		{#if failure}
			<Notice variant="destructive" title="Couldn’t add the library item">
				{capabilityFailureMessage(failure)}
			</Notice>
		{/if}

		{#if listing === "unavailable" || listing === "forbidden"}
			{#if listing === "forbidden"}
				<SupportingText>You may not read the agent library. Ask an administrator.</SupportingText>
			{:else}
				<LoadFailure resource="the agent library" retry source={keys.agentLibrary(workspaceId)} />
			{/if}
		{:else if items.length === 0}
			<SupportingText>
				{kind === "skill"
					? "Every library skill is already in use here, or the library has none."
					: "Every library MCP server is already in use here, or the library has none."}
			</SupportingText>
			<Button href={agentLibraryPath(workspaceSlug)} variant="link" size="inline" class="w-fit">
				Open the agent library
			</Button>
		{:else}
			<RowGroup as="ul">
				{#each items as item (item.id)}
					<li class="flex items-start gap-3 p-3">
						{#if kind === "skill"}
							<Puzzle class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
						{:else}
							<Cable class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
						{/if}
						<div class="min-w-0 flex-1">
							<p class="text-sm text-ink-900">{item.name}</p>
							<p class="mt-0.5 line-clamp-2 text-xs text-muted-foreground">{item.line}</p>
						</div>
						<Button
							variant="secondary"
							size="sm"
							disabled={attaching !== null}
							loading={attaching === item.id}
							onclick={() => attach(item.id)}
						>
							Use
						</Button>
					</li>
				{/each}
			</RowGroup>
		{/if}

		<Dialog.Footer>
			<Button variant="secondary" disabled={attaching !== null} onclick={() => (open = false)}>Close</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
