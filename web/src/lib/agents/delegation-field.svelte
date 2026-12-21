<script lang="ts">
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { onDateAndTime } from "#lib/time.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import type { DelegationPanel } from "./delegation";

	let {
		panel,
		editable,
		assigned,
		working,
		timezone,
		ondelegate,
		onrecall,
	}: {
		panel: DelegationPanel;
		editable: boolean;
		assigned: boolean;
		working: boolean;
		timezone: string;
		ondelegate: () => void;
		onrecall: () => void;
	} = $props();
</script>

<div class="relative flex min-h-7 items-start gap-1.5">
	<span
		class="mt-1.5 w-19.5 flex-none caption text-muted-foreground"
	>
		Delegated
	</span>
	<div class="flex min-h-7 min-w-0 flex-1 flex-col justify-center gap-0.5">
		{#if panel.kind === "loading"}
			<Skeleton as="span" class="mt-1 h-3 w-24" aria-hidden="true" />
		{:else if panel.kind === "unavailable"}
			<span class="py-0.5 text-md text-muted-foreground">Not available</span>
		{:else if panel.kind === "held"}
			<span class="flex min-w-0 items-center gap-1.75 py-0.5 text-md text-ink-900">
				<Chisel name="agents" class="size-icon-row flex-none text-muted-foreground" aria-hidden="true" />
				<span class="truncate">{panel.delegation.agentName}</span>
			</span>
			<Metadata size="micro">
				Since {onDateAndTime(panel.delegation.delegatedAt, timezone)}
			</Metadata>
			{#if editable}
				<Button
					variant="ghost"
					size="sm"
					class="-ml-1.75 w-max px-1.75 text-2xs text-muted-foreground"
					disabled={working}
					onclick={onrecall}
				>
					Take it back
				</Button>
			{/if}
		{:else if editable && !assigned}
			<span class="py-0.5 text-md text-muted-foreground" title="An agent works on behalf of the assignee.">
				Assign someone first<span class="sr-only">. An agent works on behalf of the assignee.</span>
			</span>
		{:else if editable}
			<Button variant="row" size="field" disabled={working} onclick={ondelegate}>
				<Chisel name="agents" class="size-icon-row flex-none text-muted-foreground" aria-hidden="true" />
				<span class="truncate text-muted-foreground">Hand it to an agent</span>
			</Button>
		{:else}
			<span class="py-0.5 text-md text-muted-foreground">Nobody</span>
		{/if}
	</div>
</div>
