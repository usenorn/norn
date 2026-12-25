<script lang="ts">
	import { untrack } from "svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import { Spinner } from "#lib/components/ui/spinner/index.js";
	import { attempt, outcomeLine } from "#lib/api/attempt.js";
	import { api } from "#lib/api/index.js";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import CommandSnippet from "#lib/components/norn/command-snippet.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import type { WorkspaceAgent } from "#lib/agents/agents.js";
	import { connectCommand, installCommand, tokenPlaceholder, type Runner } from "./runners";

	let {
		open = $bindable(false),
		workspaceId,
		agents,
		machines,
		tokens = $bindable({}),
	}: {
		open?: boolean;
		workspaceId: string;
		agents: WorkspaceAgent[];
		machines: Runner[];
		tokens?: Record<string, string>;
	} = $props();

	let chosenId = $state("");
	let confirming = $state(false);
	let known = $state.raw<string[]>([]);

	const chosen = $derived(agents.find((entry) => entry.agent.id === chosenId));
	const issued = $derived(tokens[chosenId] ?? "");
	const command = $derived(connectCommand(issued || tokenPlaceholder));
	const arrived = $derived(
		machines.find((machine) => machine.agentId === chosenId && !known.includes(machine.id))
	);

	$effect(() => {
		if (open) known = untrack(() => machines.map((machine) => machine.id));
	});

	async function issue(): Promise<string | null> {
		if (!chosen) return null;

		const agentId = chosen.agent.id;
		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/agents/{agentId}/credential", {
					params: { path: { workspaceId, agentId } },
				}),
		});

		if (outcome.kind !== "done") {
			return outcomeLine(
				outcome,
				outcome.kind === "refused" && outcome.status === 403
					? "You may not issue a token for this agent. Ask an administrator of this workspace."
					: "Norn could not issue a token. Wait a moment and try again."
			);
		}

		tokens = { ...tokens, [agentId]: outcome.value.value };

		return null;
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-140">
		<Dialog.Header>
			<Dialog.Title>Connect a machine</Dialog.Title>
			<Dialog.Description>
				A machine acts as one of your agents. Run these two commands on the computer you want the
				work to happen on — not here.
			</Dialog.Description>
		</Dialog.Header>

		{#if agents.length === 0}
			<SupportingText size="body">
				No agents are registered in this workspace yet. Register one first, and a machine can act
				as it.
			</SupportingText>
		{:else}
			<div class="flex min-w-0 flex-col gap-2">
				<Eyebrow class="text-ink-600">Which agent this machine acts as</Eyebrow>
				<Select.Root type="single" value={chosenId} onValueChange={(value) => (chosenId = value)}>
					<Select.Trigger>{chosen ? chosen.agent.name : "Choose an agent"}</Select.Trigger>
					<Select.Content>
						{#each agents as entry (entry.agent.id)}
							<Select.Item value={entry.agent.id} label={entry.agent.name}>
								<Chisel name="agents" class="size-3.5 text-muted-foreground" aria-hidden="true" />
								{entry.agent.name}
							</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
				<SupportingText>
					Everything this machine does arrives as that agent, bounded by the permissions it
					already has.
				</SupportingText>
			</div>

			<div class="flex min-w-0 flex-col gap-2 border-t border-line-subtle pt-4">
				<Eyebrow class="text-ink-600">1 · Install the runner</Eyebrow>
				<CommandSnippet command={installCommand} label="Copy command" />
			</div>

			<div class="flex min-w-0 flex-col gap-2 border-t border-line-subtle pt-4">
				<Eyebrow class="text-ink-600">2 · Bind it to {chosen?.agent.name ?? "the agent"}</Eyebrow>
				<SupportingText>
					The token is the agent's ordinary API token — the same one that goes into an MCP config.
					There is nothing else to mint. It is read once and thrown away: what the machine keeps
					afterwards is a credential of its own, bound to a key it generated, which never leaves
					that computer.
				</SupportingText>
				<CommandSnippet {command} label="Copy command" />
				{#if issued}
					<p class="text-sm leading-normal text-warning text-pretty" role="status">
						This is {chosen?.agent.name}'s new token, and Norn keeps only a hash of it — copy the
						command before you close this. The token it replaces has stopped working, so anything
						already using it needs the new one.
					</p>
				{:else}
					<ActionGroup>
						<Button variant="ghost" size="sm" disabled={!chosen} onclick={() => (confirming = true)}>
							Issue a new token
						</Button>
						<Metadata size="label">
							Only if you no longer have it — a new one stops the old one working.
						</Metadata>
					</ActionGroup>
				{/if}
			</div>

			{#if arrived}
				<Notice variant="success" title="{arrived.name} is connected">
					It can take work as {arrived.agentName} now.
				</Notice>
			{:else if chosen}
				<p class="flex items-center gap-2 text-sm text-muted-foreground" role="status">
					<Spinner size={14} aria-hidden="true" />
					Waiting for a machine to connect as {chosen.agent.name}…
				</p>
			{/if}

			<SupportingText>
				The machine appears here within a few seconds of connecting. Connect a folder to it
				separately, by running <span class="font-mono text-xs text-ink-900">norn runner inspect</span>
				inside the folder you want it to work in.
			</SupportingText>
		{/if}

		<Dialog.Footer>
			<Button onclick={() => (open = false)}>Done</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<ConfirmDialog
	bind:open={confirming}
	title="Issue a new token for {chosen?.agent.name}?"
	description="The token it has now stops working at once, so any AI client or script still using it needs the new one."
	action="Issue token"
	onconfirm={issue}
/>
