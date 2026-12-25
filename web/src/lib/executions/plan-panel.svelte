<script lang="ts">
	import { sectionPanel } from "#lib/components/norn/section-panel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import * as Tabs from "#lib/components/ui/tabs/index.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Markdown from "#lib/issues/markdown.svelte";
	import { onDateAndTime } from "#lib/time.js";
	import DecisionActions from "./decision-actions.svelte";
	import PlanCopy from "./plan-copy.svelte";
	import type { Execution, IssueQuestion, Reach } from "./executions";
	import { questionsMissingLine, reviewText, type ReviewLinks } from "./plan-review";
	import type { DecisionRight } from "./reviews";
	import {
		latestPlan,
		noPlanLine,
		planDecision,
		planFeedbackMaxLength,
		planStanding,
		revisionLabel,
		type ExecutionPlan,
		type PlanStanding,
	} from "./plans";

	let {
		execution,
		plans,
		plansReach,
		questions,
		questionsReach,
		right,
		timezone,
		links,
		onapprove,
		onrevise,
		onretry,
	}: {
		execution: Execution;
		plans: ExecutionPlan[];
		plansReach: Reach;
		questions: IssueQuestion[];
		questionsReach: Reach;
		right: DecisionRight;
		timezone: string;
		links: ReviewLinks;
		onapprove: (revision: number) => Promise<string | null>;
		onrevise: (revision: number, feedback: string) => Promise<string | null>;
		onretry: () => Promise<void>;
	} = $props();

	const retrying = new Pending();
	const latest = $derived(latestPlan(plans));

	let chosen = $state<string | null>(null);

	const shown = $derived(
		plans.find((plan) => String(plan.revision) === chosen) ?? latest
	);

	function standingTone(standing: PlanStanding) {
		switch (standing.kind) {
			case "approved":
				return "success";
			case "waiting":
				return "attention";
			default:
				return "muted";
		}
	}

	function standingLabel(standing: PlanStanding): string {
		switch (standing.kind) {
			case "approved":
				return `Approved by ${standing.by}`;
			case "revision_requested":
				return `${standing.by} asked for changes`;
			case "waiting":
				return "Waiting for approval";
			case "superseded":
				return "Replaced by a newer revision";
		}
	}

	function feedbackOn(plan: ExecutionPlan): ExecutionPlan | undefined {
		return plans.find((held) => held.revision === plan.revision - 1 && held.revisionFeedback);
	}

	function forReview(plan: ExecutionPlan): string {
		return reviewText({ execution, plan, plans, questions, timezone, links });
	}
</script>

{#snippet revision(plan: ExecutionPlan)}
	{@const standing = planStanding(plan, latest)}
	{@const answering = feedbackOn(plan)}
	{@const decision = planDecision(execution, plan, latest, questions, questionsReach, right)}

	<div class="flex min-w-0 flex-col gap-3">
		<div class="flex min-w-0 flex-wrap items-baseline gap-x-3 gap-y-1">
			<span class="font-mono text-xs text-ink-900">{revisionLabel(plan)}</span>
			<Metadata size="micro" format="number">
				proposed {onDateAndTime(plan.proposedAt, timezone)}
			</Metadata>
			<Eyebrow tone={standingTone(standing)}>{standingLabel(standing)}</Eyebrow>
		</div>

		<PlanCopy
			text={forReview(plan)}
			blocked={questionsReach === "unavailable" ? questionsMissingLine : undefined}
		/>

		{#if answering}
			<figure class={sectionPanel({ tone: "inset", class: "gap-1" })}>
				<figcaption class="text-2xs text-muted-foreground">
					This revision answers what {answering.revisionRequestedByName || "somebody"} asked of revision
					{answering.revision}
				</figcaption>
				<blockquote class="text-sm leading-normal break-words whitespace-pre-line text-ink-900">
					{answering.revisionFeedback}
				</blockquote>
			</figure>
		{/if}

		<article class="min-w-0 rounded-sm border border-line-default bg-card px-4 py-3">
			<Markdown source={plan.body} />
		</article>

		{#if standing.kind === "revision_requested"}
			<figure class={sectionPanel({ tone: "inset", class: "gap-1" })}>
				<figcaption class="text-2xs text-muted-foreground">
					{standing.by} asked for changes {onDateAndTime(standing.at, timezone)}
				</figcaption>
				<blockquote class="text-sm leading-normal break-words whitespace-pre-line text-ink-900">
					{standing.feedback}
				</blockquote>
			</figure>
		{/if}

		{#if decision.kind === "not_yours"}
			<SupportingText size="micro">{decision.reason}</SupportingText>
		{:else if decision.kind !== "closed"}
			<DecisionActions
				blocked={decision.kind === "blocked" ? decision.reason : undefined}
				approveLabel="Approve this plan"
				confirmPrompt={`Build ${revisionLabel(plan).toLowerCase()} as written?`}
				confirmLabel="Approve and build"
				requestLabel="Ask for changes"
				feedbackLabel="What should change in the plan"
				feedbackPlaceholder="Say what should change. It is handed to the coding agent word for word."
				sendLabel="Send the plan back"
				sendHint="The coding agent revises the plan in the same session. Nothing is built yet."
				feedbackMaxLength={planFeedbackMaxLength}
				onapprove={() => onapprove(plan.revision)}
				onrequest={(feedback) => onrevise(plan.revision, feedback)}
			/>
		{/if}
	</div>
{/snippet}

<section id="plan" class="flex min-w-0 scroll-mt-4 flex-col gap-3" aria-label="Plan">
	<Eyebrow rule>Plan</Eyebrow>

	{#if plansReach === "unavailable"}
		<div class="flex flex-wrap items-center gap-2 text-xs leading-normal text-muted-foreground">
			<span>The plan could not be loaded.</span>
			<Button
				variant="outline"
				size="xs"
				loading={retrying.busy("plan")}
				onclick={() => retrying.once("plan", onretry)}
			>
				Try again
			</Button>
		</div>
	{:else if !shown}
		<p class="max-w-prose text-xs leading-normal text-muted-foreground">{noPlanLine(execution)}</p>
	{:else if plans.length === 1}
		{@render revision(shown)}
	{:else}
		<Tabs.Root
			value={String(shown.revision)}
			onValueChange={(value) => (chosen = value)}
			class="gap-3"
		>
			<Tabs.List variant="line" class="w-full justify-start overflow-x-auto">
				{#each plans as plan (plan.revision)}
					<Tabs.Trigger value={String(plan.revision)} class="flex-none">
						{revisionLabel(plan)}
					</Tabs.Trigger>
				{/each}
			</Tabs.List>

			{#each plans as plan (plan.revision)}
				<Tabs.Content value={String(plan.revision)}>
					{@render revision(plan)}
				</Tabs.Content>
			{/each}
		</Tabs.Root>
	{/if}
</section>
