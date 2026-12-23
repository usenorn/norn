<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import X from "@lucide/svelte/icons/x";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { relationKinds, relationHeading, type IssueRelationGroup } from "#lib/issues/issues.js";
	import type { Issue, IssueCandidate, IssueRelation, IssueRelationKind } from "#lib/issues/issues.js";

	let {
		issue,
		groups,
		candidates,
		at,
		editable = true,
		adding = false,
		onadd,
		onremove,
	}: {
		issue: Issue;
		groups: IssueRelationGroup[];
		candidates: IssueCandidate[];
		at: (path: string) => string;
		editable?: boolean;
		adding?: boolean;
		onadd: (kind: IssueRelationKind, counterpartId: string, closeDuplicate: boolean) => void;
		onremove: (relation: IssueRelation) => void;
	} = $props();

	let chosen = $state<IssueRelationKind>("blocks");
	let closeDuplicate = $state(false);

	const related = $derived(
		new Set(groups.flatMap((group) => group.relations.map((relation) => relation.issue.id)))
	);
	const attachable = $derived(
		candidates.filter((candidate) => candidate.id !== issue.id && !related.has(candidate.id))
	);
</script>

<div class="flex flex-col gap-1.5">
	{#if groups.length > 0}
		<ul class="flex flex-col">
			{#each groups as group (group.kind)}
					{#each group.relations as relation (relation.id)}
							<li
								class="flex items-center gap-1 border-b border-line-subtle"
							>
								<a
									href={at(`/issues/${relation.issue.reference}`)}
									class="-mx-1 flex h-row min-w-0 flex-1 items-center gap-2.25 rounded-sm px-1 motion-control hover:bg-accent"
								>
									<span
										class="w-19 flex-none caption text-muted-foreground"
									>
										{relationHeading(group.kind)}
									</span>
									<StatusIcon
										category={relation.issue.state.category}
										name={relation.issue.state.name}
									/>
									<Metadata format="code">
										{relation.issue.reference}
									</Metadata>
									<span
										class="min-w-0 flex-1 truncate text-md {relation.issue.state.category ===
										'abandoned'
											? 'text-muted-foreground line-through decoration-line-strong'
											: 'text-ink-900'}"
									>
										{relation.issue.title}
									</span>
								</a>
								<Button
									variant="ghost"
									size="sm"
									disabled={!editable}
									aria-label="Unlink {relation.issue.reference}"
									onclick={() => onremove(relation)}
								>
									<X aria-hidden="true" />
								</Button>
							</li>
					{/each}
			{/each}
		</ul>
	{/if}

	{#if editable}
	<div class="flex flex-wrap items-center gap-1.5 pt-0.5">
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="ghost" size="sm" disabled={adding}>
						<Chisel name="link" />
						{relationKinds.find((entry) => entry.value === chosen)?.label ?? "Link"}
						<ChevronDown aria-hidden="true" />
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="start">
				<DropdownMenu.RadioGroup
					value={chosen}
					onValueChange={(value) => (chosen = value as IssueRelationKind)}
				>
					<DropdownMenu.GroupHeading>This issue…</DropdownMenu.GroupHeading>
					{#each relationKinds as entry (entry.value)}
						<DropdownMenu.RadioItem value={entry.value}>{entry.label}</DropdownMenu.RadioItem>
					{/each}
				</DropdownMenu.RadioGroup>
			</DropdownMenu.Content>
		</DropdownMenu.Root>

		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="ghost" size="sm" loading={adding}>
						Choose an issue
						<ChevronDown aria-hidden="true" />
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="start" class="max-h-80 overflow-auto">
				{#if attachable.length === 0}
					<DropdownMenu.Label>Nothing left to link to</DropdownMenu.Label>
				{:else}
					<DropdownMenu.Group>
						<DropdownMenu.GroupHeading>Link to</DropdownMenu.GroupHeading>
						{#each attachable as candidate (candidate.id)}
							<DropdownMenu.Item onSelect={() => onadd(chosen, candidate.id, closeDuplicate)}>
								<Metadata format="code">{candidate.reference}</Metadata>
								<span class="truncate">{candidate.title}</span>
							</DropdownMenu.Item>
						{/each}
					</DropdownMenu.Group>
				{/if}
			</DropdownMenu.Content>
		</DropdownMenu.Root>

		{#if chosen === "duplicates"}
			<label class="flex items-center gap-2 text-sm text-muted-foreground">
				<Checkbox bind:checked={closeDuplicate} disabled={adding} />
				Also close this issue
			</label>
		{/if}
	</div>
	{/if}

</div>
