<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import * as RadioGroup from "#lib/components/ui/radio-group/index.js";
	import { agentScopeLabels, agentScopeHints, type AgentScope } from "./agents";

	let {
		options,
		scope = $bindable(),
		projectId = $bindable(),
		disabled,
		inline = false,
	}: {
		options: AgentScope[];
		scope: AgentScope;
		projectId: string;
		disabled: boolean;
		inline?: boolean;
	} = $props();

	function select(value: string) {
		const next = options.find((option) => option === value);
		if (!next) return;
		scope = next;
		if (next !== "project") projectId = "";
	}
</script>

{#snippet choices()}
	{#each options as option (option)}
		{@const id = `agent-reach-${option}`}
		<div class="flex items-start gap-2">
			{#if inline}
				<Input
					{id}
					type="radio"
					name="scope"
					variant="choice"
					value={option}
					checked={scope === option}
					{disabled}
					onchange={() => select(option)}
				/>
			{:else}
				<RadioGroup.Item {id} value={option} />
			{/if}
			<Label for={id} class="flex-col items-start gap-0.5">
				{agentScopeLabels[option]}
				<Metadata>{agentScopeHints[option]}</Metadata>
			</Label>
		</div>
	{/each}
{/snippet}

{#if inline}
	<div class="grid gap-3">
		{@render choices()}
	</div>
{:else}
	<RadioGroup.Root value={scope} onValueChange={select} {disabled} aria-label="Who can assign issues">
		{@render choices()}
	</RadioGroup.Root>
{/if}
