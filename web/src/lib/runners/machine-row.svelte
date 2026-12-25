<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import MachineState from "./machine-state.svelte";
	import {
		hostLine,
		machineStanding,
		seenLine,
		slotLine,
		standingDetail,
		versionLine,
		type Runner,
	} from "./runners";

	let {
		machine,
		now,
		timezone,
		saving,
		failure,
		onpause,
		onresume,
		onrevoke,
	}: {
		machine: Runner;
		now: string;
		timezone: string;
		saving: boolean;
		failure: string | null;
		onpause: (machine: Runner) => void;
		onresume: (machine: Runner) => void;
		onrevoke: (machine: Runner) => Promise<string | null>;
	} = $props();

	let confirming = $state(false);

	const standing = $derived(machineStanding(machine));
	const detail = $derived(standingDetail(machine));
	const revoked = $derived(machine.status === "revoked");

	const facts = $derived([
		{ label: "Host", value: machine.host.hostname },
		{ label: "Platform", value: hostLine(machine.host) },
		{ label: "Version", value: versionLine(machine.host) },
	]);
</script>

<li class="flex min-w-0 flex-col gap-3 border-b border-line-subtle p-4 last:border-b-0">
	<div class="flex min-w-0 flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
		<Heading as="h3" size="small" class="min-w-0 truncate">{machine.name}</Heading>
		<MachineState {machine} class="flex-none" />
		<SupportingText size="caption">Slots · {slotLine(machine)}</SupportingText>
		<SupportingText size="caption">
			{seenLine(machine, now, timezone)}{detail ? ` · ${detail}` : ""}
		</SupportingText>
	</div>

	<dl class="grid grid-cols-2 gap-x-4 gap-y-2.5 sm:grid-cols-3">
		{#each facts as fact (fact.label)}
			<div class="flex min-w-0 flex-col gap-0.5">
				<dt><Eyebrow>{fact.label}</Eyebrow></dt>
				<dd class="truncate text-xs text-ink-900" title={fact.value}>{fact.value}</dd>
			</div>
		{/each}
	</dl>

	{#if !revoked}
		<div class="flex flex-wrap gap-2">
			{#if standing === "paused"}
				<Button variant="secondary" size="sm" loading={saving} onclick={() => onresume(machine)}>
					Take work again
				</Button>
			{:else}
				<Button variant="secondary" size="sm" loading={saving} onclick={() => onpause(machine)}>
					Stop taking work
				</Button>
			{/if}
			<Button variant="ghost" size="sm" disabled={saving} onclick={() => (confirming = true)}>
				Revoke
			</Button>
		</div>
		<ControlFailure line={failure} />
	{/if}
</li>

<ConfirmDialog
	bind:open={confirming}
	title="Revoke {machine.name}?"
	description="This cuts {machine.name} off and cannot be undone — the machine has to be connected again from scratch. It does not disable {machine.agentName}: the agent keeps working on its other machines and over MCP. To stop this machine taking work for a while instead, pause it."
	action="Revoke this machine"
	onconfirm={() => onrevoke(machine)}
/>
