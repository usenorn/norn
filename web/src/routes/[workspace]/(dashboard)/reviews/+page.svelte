<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import { page } from "$app/state";
	import { invalidate } from "$app/navigation";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { api } from "#lib/api/index.js";
	import { attempt } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import ReviewQuestionRow from "#lib/executions/review-question.svelte";
	import ReviewRunRow from "#lib/executions/review-run.svelte";
	import { readRunFailure, runFailureMessage } from "#lib/executions/executions.js";
	import {
		implementationQuestions,
		noReviewsLine,
		planningQuestions,
		waitingCount,
		waitingTotal,
		type ReviewQueue,
	} from "#lib/executions/reviews.js";
	import type { IssueQuestion } from "#lib/questions/questions.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { reviewPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? reviewPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const workspace = $derived(data.workspace);
	const queue = $derived<ReviewQueue>(preview?.queue ?? data.queue);

	let working = $state(false);
	let failure = $state<string | null>(null);

	function issueHref(reference: string): string {
		return workspacePath(workspace.slug, `/issues/${reference}`);
	}

	async function settle(question: IssueQuestion, verb: "answer" | "dismiss", answer?: string): Promise<boolean> {
		working = true;
		failure = null;

		const path = { workspaceId: workspace.id, issueId: question.issueId, questionId: question.id };
		const outcome = await attempt({
			run: () =>
				verb === "answer"
					? api.POST("/workspaces/{workspaceId}/issues/{issueId}/questions/{questionId}/answer", {
							params: { path },
							body: { answer: answer ?? "" },
						})
					: api.POST("/workspaces/{workspaceId}/issues/{issueId}/questions/{questionId}/dismiss", {
							params: { path },
						}),
		});

		working = false;

		if (outcome.kind !== "done") {
			failure =
				outcome.kind === "refused"
					? runFailureMessage(readRunFailure(outcome.problem))
					: "Refresh the review queue to check the latest decision.";

			return false;
		}

		await invalidate(keys.reviews(workspace.id));

		return true;
	}

	const answer = (question: IssueQuestion, given: string) => settle(question, "answer", given);
	const dismiss = (question: IssueQuestion) => void settle(question, "dismiss");
</script>

<svelte:head>
	<title>Reviews · {workspace.name} · Norn</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<Heading as="h1">Reviews</Heading>
			{#if queue.kind === "ready" && waitingTotal(queue.waiting) > 0}
				<Metadata>{waitingCount(queue.waiting)}</Metadata>
			{/if}
		</PageBar>
	</div>

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "activity" })}
		>
			{#if queue.kind === "loading"}
				<p class="my-auto text-sm text-muted-foreground">Reading what is waiting…</p>
			{:else if queue.kind === "unavailable"}
				<div class="my-auto flex flex-col items-start gap-3">
					<LoadFailure resource="the review queue" retry />
				</div>
			{:else if waitingTotal(queue.waiting) === 0}
				<div class="flex flex-col items-center gap-3 py-12 text-center">
					<Illustration subject="review" />
					<Heading size="title">No reviews waiting</Heading>
					<p class="max-w-100 text-muted-foreground text-pretty">{noReviewsLine}</p>
				</div>
			{:else}
				{@const planning = planningQuestions(queue.waiting)}
				{@const implementing = implementationQuestions(queue.waiting)}

				{#if failure}
					<Alert.Root variant="destructive" aria-live="polite">
						<CircleAlert aria-hidden="true" class="size-4" />
						<Alert.Title>Couldn’t update the review</Alert.Title>
						<Alert.Description>{failure}</Alert.Description>
					</Alert.Root>
				{/if}

				{#if planning.length > 0 || queue.waiting.plans.length > 0}
					<section class="flex min-w-0 flex-col gap-3 border-b border-line-default pb-5 last:border-0" aria-label="Planning">
						<Eyebrow rule>Planning</Eyebrow>
						<div class="flex min-w-0 flex-col">
							{#each planning as item (item.question.id)}
								<ReviewQuestionRow
									{item}
									issueHref={issueHref(item.question.issueReference)}
									timezone={workspace.timezone}
									{working}
									onanswer={answer}
									ondismiss={dismiss}
								/>
							{/each}
							{#each queue.waiting.plans as item (item.run.execution.id)}
								<ReviewRunRow
									{item}
									href={workspacePath(workspace.slug, `/executions/${item.run.execution.id}#plan`)}
									timezone={workspace.timezone}
								/>
							{/each}
						</div>
					</section>
				{/if}

				{#if implementing.length > 0}
					<section class="flex min-w-0 flex-col gap-3 border-b border-line-default pb-5 last:border-0" aria-label="Implementation">
						<Eyebrow rule>Implementation</Eyebrow>
						<div class="flex min-w-0 flex-col">
							{#each implementing as item (item.question.id)}
								<ReviewQuestionRow
									{item}
									issueHref={issueHref(item.question.issueReference)}
									timezone={workspace.timezone}
									{working}
									onanswer={answer}
									ondismiss={dismiss}
								/>
							{/each}
						</div>
					</section>
				{/if}

				{#if queue.waiting.changes.length > 0}
					<section class="flex min-w-0 flex-col gap-3 border-b border-line-default pb-5 last:border-0" aria-label="Final review">
						<Eyebrow rule>Final review</Eyebrow>
						<div class="flex min-w-0 flex-col">
							{#each queue.waiting.changes as item (item.run.execution.id)}
								<ReviewRunRow
									{item}
									href={workspacePath(workspace.slug, `/executions/${item.run.execution.id}/review`)}
									timezone={workspace.timezone}
								/>
							{/each}
						</div>
					</section>
				{/if}
			{/if}
		</div>
	</div>
</div>
