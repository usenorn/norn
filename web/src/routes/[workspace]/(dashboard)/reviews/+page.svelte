<script lang="ts">
	import { keepsFocus } from "#lib/keep-focus.js";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import { page } from "$app/state";
	import { invalidate } from "#lib/api/invalidate.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine, type ApiResult } from "#lib/api/attempt.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import { showSuccess } from "#lib/toast/toasts.js";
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
	const base = $derived<ReviewQueue>(preview?.queue ?? data.queue);
	const settled = new Tentative<string>();
	const queue = $derived.by((): ReviewQueue => {
		if (base.kind !== "ready") return base;

		const gone = settled.over(base);

		return {
			kind: "ready",
			waiting: {
				...base.waiting,
				questions: base.waiting.questions.filter((item) => !gone.includes(item.question.id)),
			},
		};
	});

	function issueHref(reference: string): string {
		return workspacePath(workspace.slug, `/issues/${reference}`);
	}

	async function settle(
		question: IssueQuestion,
		run: () => Promise<ApiResult<unknown>>,
		said: string
	): Promise<string | null> {
		const outcome = await attempt({ run });

		if (outcome.kind !== "done") {
			return outcomeLine(
				outcome,
				outcome.kind === "refused" ? runFailureMessage(readRunFailure(outcome.problem)) : ""
			);
		}

		settled.settle(settled.begin(question.id), base);
		showSuccess(said, { href: issueHref(question.issueReference) });
		void invalidate(keys.reviews(workspace.id));

		return null;
	}

	function answer(question: IssueQuestion, given: string): Promise<string | null> {
		return settle(
			question,
			() =>
				api.POST("/workspaces/{workspaceId}/issues/{issueId}/questions/{questionId}/answer", {
					params: { path: pathOf(question) },
					body: { answer: given },
				}),
			`Answered the question on ${question.issueReference}`
		);
	}

	function dismiss(question: IssueQuestion): Promise<string | null> {
		return settle(
			question,
			() =>
				api.POST("/workspaces/{workspaceId}/issues/{issueId}/questions/{questionId}/dismiss", {
					params: { path: pathOf(question) },
				}),
			`Dismissed the question on ${question.issueReference}`
		);
	}

	function pathOf(question: IssueQuestion) {
		return { workspaceId: workspace.id, issueId: question.issueId, questionId: question.id };
	}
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
			{@attach keepsFocus}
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

				{#if planning.length > 0 || queue.waiting.plans.length > 0}
					<section class="flex min-w-0 flex-col gap-3 border-b border-line-default pb-5 last:border-0" aria-label="Planning">
						<Eyebrow rule>Planning</Eyebrow>
						<div class="flex min-w-0 flex-col">
							{#each planning as item (item.question.id)}
								<ReviewQuestionRow
									{item}
									issueHref={issueHref(item.question.issueReference)}
									timezone={workspace.timezone}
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
