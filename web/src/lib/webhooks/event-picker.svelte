<script lang="ts">
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import { Button } from "#lib/components/ui/button/index.js";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { eventGroups, eventLabel } from "./webhooks";

	let {
		name,
		events = $bindable(),
		disabled,
	}: { name: string; events: string[]; disabled: boolean } = $props();

	let collapsed = $state(eventGroups.slice(1).map((group) => group.subject));

	function toggle(subject: string) {
		collapsed = collapsed.includes(subject)
			? collapsed.filter((item) => item !== subject)
			: [...collapsed, subject];
	}

	function select(values: string[], checked: boolean) {
		const next = new Set(events);
		for (const value of values) {
			if (checked) next.add(value);
			else next.delete(value);
		}
		events = [...next];
	}
</script>

<div class="flex flex-col">
	{#each events as event (event)}
		<input type="hidden" {name} value={event} />
	{/each}
	{#each eventGroups as group (group.subject)}
		{@const count = group.events.filter((event) => events.includes(event)).length}
		<div class="min-w-0 border-b border-line-subtle py-1.5">
			<div class="flex items-center justify-between gap-2">
				<Label for={`event-group-${group.subject}`}>
					<Checkbox
						id={`event-group-${group.subject}`}
						{disabled}
						checked={count === group.events.length}
						indeterminate={count > 0 && count < group.events.length}
						onCheckedChange={(checked) => select(group.events, checked)}
					/>
					{group.label}
				</Label>
				<Button
					variant="ghost"
					size="sm"
					aria-expanded={!collapsed.includes(group.subject)}
					aria-label="{group.label}, {count} of {group.events.length} selected"
					aria-controls="events-{group.subject}"
					onclick={() => toggle(group.subject)}
				>
					{count} of {group.events.length}
					<ChevronDown class="motion-control {collapsed.includes(group.subject) ? '' : 'rotate-180'}" aria-hidden="true" />
				</Button>
			</div>
			<div id="events-{group.subject}" hidden={collapsed.includes(group.subject)}>
				<div class="flex flex-col gap-1 py-2 pl-6 motion-reveal">
					{#each group.events as event (event)}
						<Label for={`event-${event}`} class="min-h-7">
							<Checkbox
								id={`event-${event}`}
								{disabled}
								checked={events.includes(event)}
								onCheckedChange={(checked) => select([event], checked)}
							/>
							<span class="flex min-w-0 flex-wrap gap-x-1.5">
								{eventLabel(event)}
								<Metadata format="code" class="wrap-anywhere">{event}</Metadata>
							</span>
						</Label>
					{/each}
				</div>
			</div>
		</div>
	{/each}
</div>
