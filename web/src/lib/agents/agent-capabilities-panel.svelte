<script lang="ts">
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import Library from "@lucide/svelte/icons/library";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import AgentCapabilitySection from "./agent-capability-section.svelte";
	import McpServerRow from "./mcp-server-row.svelte";
	import SkillRow from "./skill-row.svelte";
	import type {
		CapabilityRows,
		McpServerAction,
		McpServerEntry,
		SkillAction,
		SkillEntry,
	} from "./agent-capabilities";

	let {
		rows,
		scope,
		canManage,
		canManageLibrary,
		pulling,
		failureOf,
		connecting,
		connectingId,
		source,
		connectForm,
		onaddskill,
		onaddserver,
		onattach,
		onskill,
		onserver,
		onconnect,
	}: {
		rows: CapabilityRows;
		scope: "agent" | "library";
		canManage: boolean;
		canManageLibrary: boolean;
		pulling: (id: string) => boolean;
		failureOf: (id: string) => string | null;
		connecting: boolean;
		connectingId: string | null;
		source: string;
		connectForm: string;
		onaddskill: () => void;
		onaddserver: () => void;
		onattach?: (kind: "skill" | "mcp") => void;
		onskill: (entry: SkillEntry, action: SkillAction) => void;
		onserver: (entry: McpServerEntry, action: McpServerAction) => void;
		onconnect: (serverId: string) => void;
	} = $props();

	const agentScope = $derived(scope === "agent");
</script>

{#if rows.kind === "loading"}
	<div class="flex flex-col gap-3" role="status" aria-busy="true" aria-label="Loading skills and MCP servers">
		{#each Array(2) as _}
			<div class="flex min-h-28 flex-col justify-between gap-4 border border-line-subtle p-4">
				<div class="flex flex-col gap-2">
					<Skeleton class="h-4 w-28" />
					<Skeleton class="h-3 w-full max-w-100" />
				</div>
				<Skeleton class="h-3 w-40" />
			</div>
		{/each}
	</div>
{:else if rows.kind === "forbidden"}
	<Notice variant="muted" title="You may not see these">
		Ask the agent's owner or a workspace administrator.
	</Notice>
{:else if rows.kind === "unavailable"}
	<LoadFailure resource="skills and MCP servers" retry {source} />
{:else}
	<div class="flex min-w-0 flex-col gap-6">
		<AgentCapabilitySection
			title="Skills"
			description={agentScope
				? "Instructions and scripts the agent loads when a task calls for them."
				: "Skills any agent in this workspace can be given."}
			emptyLine={agentScope ? "This agent has no skills yet." : "The library has no skills yet."}
			empty={rows.skills.length === 0}
		>
			{#snippet actions()}
				{#if canManage}
					{#if onattach}
						<Button variant="ghost" size="sm" onclick={() => onattach("skill")}>
							<Library aria-hidden="true" />
							From library
						</Button>
					{/if}
					<Button variant="secondary" size="sm" onclick={onaddskill}>
						<Chisel name="add" />
						Add skill
					</Button>
				{/if}
			{/snippet}
			<RowGroup as="ul">
				{#each rows.skills as entry (entry.skill.id)}
					<SkillRow
						skill={entry.skill}
						shared={entry.shared}
						usedBy={entry.usedBy}
						busy={pulling(entry.skill.id)}
						failure={failureOf(entry.skill.id)}
						canManage={entry.shared ? canManageLibrary : canManage}
						canDetach={canManage}
						onaction={(action) => onskill(entry, action)}
					/>
				{/each}
			</RowGroup>
		</AgentCapabilitySection>

		<AgentCapabilitySection
			title="MCP servers"
			description={agentScope
				? "Tools the agent can call during a run, from a command on its runner or a remote server."
				: "MCP servers any agent in this workspace can be given."}
			emptyLine={agentScope ? "This agent has no MCP servers yet." : "The library has no MCP servers yet."}
			empty={rows.servers.length === 0}
		>
			{#snippet actions()}
				{#if canManage}
					{#if onattach}
						<Button variant="ghost" size="sm" onclick={() => onattach("mcp")}>
							<Library aria-hidden="true" />
							From library
						</Button>
					{/if}
					<Button variant="secondary" size="sm" onclick={onaddserver}>
						<Chisel name="add" />
						Add MCP server
					</Button>
				{/if}
			{/snippet}
			<RowGroup as="ul">
				{#each rows.servers as entry (entry.server.id)}
					<McpServerRow
						server={entry.server}
						shared={entry.shared}
						usedBy={entry.usedBy}
						busy={connecting}
						signingIn={connecting && connectingId === entry.server.id}
						canManage={entry.shared ? canManageLibrary : canManage}
						canDetach={canManage}
						{connectForm}
						{onconnect}
						onaction={(action) => onserver(entry, action)}
					/>
				{/each}
			</RowGroup>
		</AgentCapabilitySection>
	</div>
{/if}
