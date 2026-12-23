<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { onDateAndTime } from "#lib/time.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import AgentReasoning from "./agent-reasoning.svelte";
	import ProposalComparison from "./proposal-comparison.svelte";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { priorityLabel } from "#lib/issues/issues.js";
	import { docAudienceLabels } from "#lib/docs/docs.js";
	import {
		actionLabels,
		changePartLabels,
		proposalSummary,
		type AgentProposal,
		type ChangePart,
	} from "./agents";

	let {
		proposal,
		slug,
		timezone,
		busy = false,
		cursor = false,
		ondecide,
	}: {
		proposal: AgentProposal;
		slug: string;
		timezone: string;
		busy?: boolean;
		cursor?: boolean;
		ondecide: (verdict: "approve" | "reject", accept?: ChangePart[]) => Promise<string | null>;
	} = $props();

	const id = $props.id();
	const pending = new Pending();
	const waiting = $derived(busy || pending.any);

	let failure = $state<string | null>(null);
	let rejecting = $state(false);

	const questions = $derived(proposal.questions ?? []);
	const parts = $derived(proposal.parts ?? []);
	const held = $derived(proposal.held);

	let refused = $state.raw<ChangePart[]>([]);

	const accepted = $derived(parts.filter((part) => !refused.includes(part)));

	function keep(part: ChangePart, on: boolean) {
		refused = on ? refused.filter((held) => held !== part) : [...refused, part];
	}

	async function approve() {
		await pending.once("approve", async () => {
			failure = null;
			failure = await ondecide("approve", parts.length > 0 ? accepted : undefined);
		});
	}

	const cleared = $derived(proposal.cleared ?? []);

	function proposed(part: ChangePart): string {
		if (cleared.includes(part)) return "left empty";

		switch (part) {
			case "title":
				return proposal.title ?? "";
			case "description":
				return proposal.description ?? "";
			case "state":
				return proposal.stateName ?? "";
			case "priority":
				return proposal.priority ? priorityLabel(proposal.priority) : "";
			case "estimate":
				return proposal.estimate === undefined ? "" : `${proposal.estimate} points`;
			case "dueOn":
				return proposal.dueOn ?? "";
			default:
				return "a different one";
		}
	}

	function standing(part: ChangePart): string {
		switch (part) {
			case "title":
				return held?.title ?? "";
			case "description":
				return held?.description ?? "";
			case "state":
				return held?.stateName ?? "";
			case "priority":
				return held?.priority ? priorityLabel(held.priority) : "";
			default:
				return "";
		}
	}
</script>

<li
	data-cursor={cursor}
	aria-current={cursor ? "true" : undefined}
	class="flex min-w-0 flex-col gap-4 rounded-lg border border-line-subtle bg-card p-4 motion-control data-[cursor=true]:border-line-strong sm:p-5"
>
	<div class="flex flex-col gap-1.5">
		<ActionGroup>
			<Chisel name="agents" class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
			<span class="text-sm font-medium text-ink-900">{proposal.agentName}</span>
			<Tag name="Agent" />
			<Metadata>
				{onDateAndTime(proposal.createdAt, timezone)}
			</Metadata>
		</ActionGroup>

		<p class="text-md font-medium leading-normal wrap-anywhere text-ink-900 text-pretty">
			{actionLabels[proposal.action]} — {proposalSummary(proposal)}
		</p>

		{#if proposal.issueReference}
			<a
				href={workspacePath(slug, `/issues/${proposal.issueReference}`)}
				class="min-w-0 text-xs text-muted-foreground underline-offset-2 motion-control hover:text-ink-900 hover:underline"
			>
				<span class="tabular-nums">{proposal.issueReference}</span>
				{#if proposal.issueTitle}
					· {proposal.issueTitle}
				{/if}
			</a>
		{/if}
	</div>

	<AgentReasoning reasoning={proposal.reasoning} />

	{#if questions.length > 0}
		<div class="flex flex-col gap-1.5 rounded-md border border-warning/40 p-2.5">
			<Eyebrow class="text-warning">Asked, never answered</Eyebrow>
			<ol class="flex flex-col gap-1.5">
				{#each questions as question (question.id)}
					<li class="flex flex-col gap-0.5">
						<span class="text-sm leading-normal text-ink-900 text-pretty">{question.question}</span>
						<span class="text-xs text-muted-foreground text-pretty">
							Worked on: {question.default}
						</span>
					</li>
				{/each}
			</ol>
			<SupportingText size="caption">
				Approving this also ratifies {questions.length === 1 ? "that default" : "those defaults"}, and
				Norn records that you did.
			</SupportingText>
		</div>
	{/if}

	{#if proposal.markdown !== undefined}
		<div class="flex flex-col gap-2">
			<Eyebrow class="text-ink-600">What it would write</Eyebrow>
			<ProposalComparison
				now={held?.markdown ?? ""}
				proposed={proposal.markdown}
				empty={proposal.action === "doc_create" ? "No doc yet." : "Nothing written."}
			/>
			{#if proposal.docAudience}
				<SupportingText size="caption">
					{docAudienceLabels[proposal.docAudience.visibility]}
				</SupportingText>
			{/if}
		</div>
	{/if}

	{#if parts.length > 0}
		<div class="flex flex-col gap-2">
			<Eyebrow class="text-ink-600">What it would change</Eyebrow>
			<ul class="flex flex-col gap-2">
				{#each parts as part (part)}
					<li class="flex flex-col gap-2 rounded-md border border-line-default bg-card p-3">
						<div class="flex items-center gap-1.5">
							<Checkbox
								id="{id}-{part}"
								checked={!refused.includes(part)}
								disabled={waiting}
								onCheckedChange={(on) => keep(part, on === true)}
							/>
							<Label for="{id}-{part}" class="font-normal">{changePartLabels[part]}</Label>
						</div>

						{#if part === "description"}
							<ProposalComparison
								now={standing(part)}
								proposed={proposed(part)}
								empty="No description."
							/>
						{:else if proposed(part)}
							<p class="text-sm leading-normal text-ink-900 text-pretty">
								{#if standing(part)}
									<span class="text-muted-foreground line-through">{standing(part)}</span>
									<span aria-hidden="true">→</span>
								{/if}
								{proposed(part)}
							</p>
						{/if}
					</li>
				{/each}
			</ul>
		</div>
	{/if}

	<div class="flex flex-wrap items-center justify-end gap-2 border-t border-line-default pt-3">
		{#if failure}
			<p role="alert" class="min-w-0 flex-1 basis-full text-xs text-destructive sm:basis-0">
				{failure}
			</p>
		{/if}
		<Button
			size="sm"
			loading={pending.busy("approve")}
			disabled={waiting || (parts.length > 0 && accepted.length === 0)}
			onclick={approve}
		>
			{#if refused.length > 0}
				Approve {accepted.length} of {parts.length}
			{:else}
				Approve
			{/if}
		</Button>
		<Button variant="secondary" size="sm" disabled={waiting} onclick={() => (rejecting = true)}>
			Reject
		</Button>
	</div>
</li>

<ConfirmDialog
	bind:open={rejecting}
	title="Reject what {proposal.agentName} asked for?"
	description="Nothing is applied, and the agent has to ask again if it is still needed."
	action="Reject"
	onconfirm={() => ondecide("reject")}
/>
