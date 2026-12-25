<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import ArrowLeft from "@lucide/svelte/icons/arrow-left";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { useRealtime } from "#lib/realtime/connection.svelte.js";
	import { waitingOnLine, waitingTitle, type DecisionRight } from "#lib/executions/reviews.js";
	import QuestionList from "#lib/questions/question-list.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import AttentionPanel from "#lib/components/norn/attention-panel.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import RunHeader from "#lib/executions/run-header.svelte";
	import RunActions from "#lib/executions/run-actions.svelte";
	import RunTimeline from "#lib/executions/run-timeline.svelte";
	import PlanPanel from "#lib/executions/plan-panel.svelte";
	import ChangesetPanel from "#lib/executions/changeset-panel.svelte";
	import ServicesPanel from "#lib/executions/services-panel.svelte";
	import PreviewsPanel from "#lib/executions/previews-panel.svelte";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import {
		blockingQuestion,
		changeStatLine,
		changeTotals,
		isSettled,
		mergeTimeline,
		publicationIncomplete,
		readRunFailure,
		retainLongerSeconds,
		runFailureMessage,
		timelinePageSize,
		timelinePreviewSize,
		type Execution,
		type ExecutionChangeSet,
		type ExecutionEvent,
		type IssueQuestion,
		type PreviewShareLinkMinted,
		type RunView,
	} from "#lib/executions/executions.js";
	import { runPreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import { attempt, unknownLine, type ApiResult, type Outcome } from "#lib/api/attempt.js";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? runPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const workspace = $derived(data.workspace);
	const run = $derived<RunView>(preview?.run ?? data.run);
	const ready = $derived(run.kind === "ready" ? run : undefined);

	let pushedRun = $state.raw<{ source: unknown; execution: Execution } | null>(null);
	let pushedTimeline = $state.raw<{ source: unknown; events: ExecutionEvent[] }>({
		source: null,
		events: [],
	});
	let readMore = $state.raw<{ source: unknown; events: ExecutionEvent[]; full: boolean }>({
		source: null,
		events: [],
		full: false,
	});
	let pushedChangeset = $state.raw<{ source: unknown; changeset: ExecutionChangeSet } | null>(null);
	let minted = $state.raw<{ run: string; held: Record<string, PreviewShareLinkMinted> }>({ run: "", held: {} });

	const publishing = new Pending();
	const reading = new Pending();

	let publicationFailure = $state<string | null>(null);
	let givingUp = $state(false);
	let readingFailed = $state(false);
	let ticked = $state<string | null>(null);

	const execution = $derived(
		ready && pushedRun?.source === ready ? pushedRun.execution : ready?.execution
	);

	const timeline = $derived.by(() => {
		if (!ready) return [];

		const pushed = pushedTimeline.source === ready ? pushedTimeline.events : [];
		const read = readMore.source === ready ? readMore.events : [];

		return mergeTimeline(ready.timeline, [...read, ...pushed]);
	});

	const changeset = $derived(
		ready && pushedChangeset?.source === ready ? pushedChangeset.changeset : ready?.changeset
	);
	const reviewHref = $derived(
		execution ? workspacePath(workspace.slug, `/executions/${execution.id}/review`) : ""
	);
	const plans = $derived(ready?.plans ?? []);
	const plansReach = $derived(ready?.plansReach ?? "loaded");
	const questionsReach = $derived(ready?.questionsReach ?? "loaded");
	const reviewLinks = $derived(
		execution
			? {
					issue: new URL(
						workspacePath(workspace.slug, `/issues/${execution.issueReference}`),
						page.url.origin
					).href,
					run: new URL(workspacePath(workspace.slug, `/executions/${execution.id}`), page.url.origin)
						.href,
				}
			: { issue: "", run: "" }
	);
	const shownMinted = $derived(minted.run === execution?.id ? minted.held : {});
	const mintedUrls = $derived(
		Object.fromEntries(Object.entries(shownMinted).map(([name, held]) => [name, held.url]))
	);

	const questions = $derived(ready?.questions ?? []);
	const right = $derived<DecisionRight>(ready?.right ?? { canDecide: false });
	const asking = $derived(blockingQuestion(questions));
	const stalled = $derived(execution ? publicationIncomplete(execution, changeset) : false);
	const now = $derived(ticked ?? data.now);
	const live = $derived(Boolean(execution) && !isSettled(execution!.state));
	const moreTimeline = $derived.by(() => {
		if (!ready) return false;
		if (readMore.source === ready) return readMore.full;

		return ready.timeline.length >= timelinePreviewSize;
	});

	const realtime = useRealtime();

	$effect(() => {
		if (!realtime || !ready) return;

		const openRun = ready.execution.id;
		const source = ready;

		return realtime.on((event) => {
			if (event.kind === "execution.updated") {
				const moved = event.payload as Execution;

				if (moved.id !== openRun) return;

				pushedRun = { source, execution: moved };

				return;
			}

			if (event.kind === "execution.changeset") {
				const reported = event.payload as ExecutionChangeSet;

				if (reported.executionId !== openRun) return;

				pushedChangeset = { source, changeset: reported };

				return;
			}

			if (event.kind === "execution.event") {
				const entry = event.payload as ExecutionEvent;

				if (entry.executionId !== openRun) return;

				const held = pushedTimeline.source === source ? pushedTimeline.events : [];

				pushedTimeline = { source, events: [...held, entry] };

				return;
			}

			if (event.kind === "execution.plan") {
				const planned = event.payload as Execution;

				if (planned.id !== openRun) return;

				realtime.refetch(keys.execution(openRun));

				return;
			}

			if (event.kind === "question.asked" || event.kind === "question.settled") {
				const asked = event.payload as IssueQuestion;

				if (asked.executionId !== openRun) return;

				realtime.refetch(keys.execution(openRun));
			}
		});
	});

	$effect(() => {
		if (!live) return;

		const timer = setInterval(() => (ticked = new Date().toISOString()), 1000);

		return () => clearInterval(timer);
	});

	function failureLine(outcome: Outcome<unknown>): string {
		return outcome.kind === "refused"
			? runFailureMessage(readRunFailure(outcome.problem))
			: unknownLine;
	}

	async function act(
		run: () => Promise<ApiResult<Execution>>,
		said: string
	): Promise<string | null> {
		const source = ready;
		const before = pushedRun;
		const outcome = await attempt({ run });

		if (outcome.kind !== "done") return failureLine(outcome);
		if (source && pushedRun === before) pushedRun = { source, execution: outcome.value };

		showSuccess(said);
		catchUp(outcome.value.id);

		return null;
	}

	function catchUp(executionId: string) {
		if (realtime?.connected) realtime.refetch(keys.execution(executionId));
		else void invalidate(keys.execution(executionId));
	}

	function pathOf(executionId: string) {
		return { workspaceId: workspace.id, executionId };
	}

	function cancel() {
		return act(
			() =>
				api.POST("/workspaces/{workspaceId}/executions/{executionId}/cancel", {
					params: { path: pathOf(execution!.id) },
					body: {},
				}),
			execution!.state === "watching"
				? `No longer watching ${execution!.reference}`
				: `Stopping ${execution!.reference}`
		);
	}

	async function retryPublication() {
		await publishing.once("retry", async () => {
			publicationFailure = null;
			publicationFailure = await act(
				() =>
					api.POST("/workspaces/{workspaceId}/executions/{executionId}/publication/retry", {
						params: { path: pathOf(execution!.id) },
					}),
				`Publishing the rest of ${execution!.reference}`
			);
		});
	}

	function abandonPublication() {
		return act(
			() =>
				api.POST("/workspaces/{workspaceId}/executions/{executionId}/publication/abandon", {
					params: { path: pathOf(execution!.id) },
				}),
			`Gave up on publishing ${execution!.reference}`
		);
	}

	function retain() {
		return act(
			() =>
				api.POST("/workspaces/{workspaceId}/executions/{executionId}/retain", {
					params: { path: pathOf(execution!.id) },
					body: { longerSeconds: retainLongerSeconds },
				}),
			`Keeping ${execution!.reference} an hour longer`
		);
	}

	function approvePlan(revision: number) {
		return act(
			() =>
				api.POST("/workspaces/{workspaceId}/executions/{executionId}/plans/{revision}/approve", {
					params: { path: { ...pathOf(execution!.id), revision } },
				}),
			`Approved the plan for ${execution!.reference}`
		);
	}

	function revisePlan(revision: number, feedback: string) {
		return act(
			() =>
				api.POST("/workspaces/{workspaceId}/executions/{executionId}/plans/{revision}/revise", {
					params: { path: { ...pathOf(execution!.id), revision } },
					body: { feedback },
				}),
			`Sent the plan for ${execution!.reference} back`
		);
	}

	async function share(
		previewName: string,
		lifetimeSeconds: number,
		passcode: string
	): Promise<string | null> {
		const { id } = execution!;
		const outcome = await attempt({
			run: () =>
				api.POST(
					"/workspaces/{workspaceId}/executions/{executionId}/previews/{previewName}/share",
					{
						params: { path: { ...pathOf(id), previewName } },
						body: { lifetimeSeconds, ...(passcode === "" ? {} : { passcode }) },
					}
				),
		});

		if (outcome.kind !== "done") return failureLine(outcome);

		minted = { run: id, held: { ...shownMinted, [previewName]: outcome.value } };
		void invalidate(keys.execution(id));

		return null;
	}

	async function revoke(previewName: string, shareLinkId: string): Promise<string | null> {
		const { id } = execution!;
		const outcome = await attempt({
			run: () =>
				api.DELETE(
					"/workspaces/{workspaceId}/executions/{executionId}/previews/{previewName}/share/{shareLinkId}",
					{ params: { path: { ...pathOf(id), previewName, shareLinkId } } }
				),
		});

		if (outcome.kind !== "done") return failureLine(outcome);

		if (shownMinted[previewName]?.link.id === shareLinkId) {
			const held = { ...shownMinted };

			delete held[previewName];
			minted = { run: id, held };
		}

		showSuccess("Preview link revoked");
		await invalidate(keys.execution(id));

		return null;
	}

	function downloadOf(artifactId: string) {
		return `/v1/workspaces/${workspace.id}/executions/${execution!.id}/artifacts/${artifactId}/content`;
	}

	async function restart(): Promise<string | null> {
		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/executions/{executionId}/restart", {
					params: { path: pathOf(execution!.id) },
				}),
		});

		if (outcome.kind !== "done") return failureLine(outcome);

		await goto(workspacePath(workspace.slug, `/executions/${outcome.value.id}`));

		return null;
	}

	async function settleQuestion(run: () => Promise<ApiResult<unknown>>): Promise<string | null> {
		const outcome = await attempt({ run });

		if (outcome.kind !== "done") return failureLine(outcome);

		await invalidate(keys.execution(execution!.id));

		return null;
	}

	function answer(question: IssueQuestion, given: string): Promise<string | null> {
		return settleQuestion(() =>
			api.POST("/workspaces/{workspaceId}/issues/{issueId}/questions/{questionId}/answer", {
				params: {
					path: {
						workspaceId: workspace.id,
						issueId: question.issueId,
						questionId: question.id,
					},
				},
				body: { answer: given },
			})
		);
	}

	function dismiss(question: IssueQuestion): Promise<string | null> {
		return settleQuestion(() =>
			api.POST("/workspaces/{workspaceId}/issues/{issueId}/questions/{questionId}/dismiss", {
				params: {
					path: {
						workspaceId: workspace.id,
						issueId: question.issueId,
						questionId: question.id,
					},
				},
			})
		);
	}

	async function readOnTimeline() {
		const source = ready;

		if (!source) return;

		await reading.once("timeline", async () => {
			readingFailed = false;

			const outcome = await attempt({
				run: () =>
					api.GET("/workspaces/{workspaceId}/executions/{executionId}/timeline", {
						params: {
							path: pathOf(source.execution.id),
							query: { after: timeline.at(-1)?.sequence, limit: timelinePageSize },
						},
					}),
			});

			if (outcome.kind !== "done") {
				readingFailed = true;

				return;
			}

			const held = readMore.source === source ? readMore.events : [];

			readMore = {
				source,
				events: [...held, ...outcome.value],
				full: outcome.value.length >= timelinePageSize,
			};
		});
	}
</script>

<svelte:head>
	<title>
		{execution ? `${execution.reference} · ` : ""}Run · {workspace.name} · Norn
	</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			{#if execution}
				<a
					href={workspacePath(workspace.slug, `/issues/${execution.issueReference}`)}
					class="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
				>
					<ArrowLeft aria-hidden="true" class="size-3.5" />
					{execution.issueReference}
				</a>
			{:else}
				<a
					href={workspacePath(workspace.slug, "/issues")}
					class="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
				>
					<ArrowLeft aria-hidden="true" class="size-3.5" />
					Issues
				</a>
			{/if}
		</PageBar>
	</div>

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "activity" })}
		>
			{#if run.kind === "loading"}
				<h1 class="sr-only">Run details</h1>
				<p class="my-auto text-sm text-muted-foreground">Reading this run…</p>
			{:else if run.kind === "not_found"}
				<div class="my-auto flex flex-col gap-2">
					<Heading as="h1">No such run</Heading>
					<SupportingText>
						This run is not here. It may have been on an issue you cannot see.
					</SupportingText>
					<a
						href={workspacePath(workspace.slug, "/issues")}
						class="text-sm text-ink-900 underline underline-offset-2"
					>
						Back to issues
					</a>
				</div>
			{:else if run.kind === "unavailable"}
				<h1 class="sr-only">Run details</h1>
				<div class="my-auto">
					<LoadFailure resource="this run" retry />
				</div>
			{:else if execution}
				<RunHeader {execution} runner={run.runner} {now} />

				{#if asking}
					<AttentionPanel label="A question is waiting" title="The run is waiting on you">
						<QuestionList
							questions={[asking]}
							timezone={workspace.timezone}
							canAnswer={right.canDecide}
							refusal={waitingOnLine(right)}
							onanswer={answer}
							ondismiss={dismiss}
						/>
					</AttentionPanel>
				{:else if execution.state === "awaiting_plan_approval"}
					<AttentionPanel label="A plan is waiting" title={waitingTitle("plan", right)}>
						<p class="max-w-prose text-sm leading-normal text-ink-900 text-pretty">
							Read the plan and approve it, or ask for changes. The coding agent builds nothing until
							somebody approves it.
						</p>
						<div>
							<Button href="#plan" size="sm">Read the plan</Button>
						</div>
					</AttentionPanel>
				{:else if execution.state === "awaiting_review"}
					<AttentionPanel label="Changes are waiting" title={waitingTitle("changes", right)}>
						<p class="max-w-prose text-sm leading-normal text-ink-900 text-pretty">
							Review what the run changed, comment on any line, then approve it or send it back.
							Nothing is pushed until somebody approves.
						</p>
						{#if changeset && changeset.repositories.length > 0}
							<p class="font-mono text-xs text-muted-foreground">
								{changeStatLine(changeTotals(changeset.repositories))}
							</p>
						{/if}
						<div>
							<Button href={reviewHref} size="sm">Review the changes</Button>
						</div>
					</AttentionPanel>
				{:else if stalled}
					<AttentionPanel label="Publication is incomplete" title={waitingTitle("publication", right)}>
						<p class="max-w-prose text-sm leading-normal text-ink-900 text-pretty">
							Some repositories were not published. Retry publishes only what is left of the approved
							changes. Give up leaves the run failed.
						</p>
						{#if right.canDecide}
							<ActionGroup>
								<Button size="sm" loading={publishing.busy("retry")} onclick={retryPublication}>
									Retry publication
								</Button>
								<Button
									variant="secondary"
									size="sm"
									disabled={publishing.any}
									onclick={() => (givingUp = true)}
								>
									Give up
								</Button>
							</ActionGroup>
							<ControlFailure line={publicationFailure} />
						{:else}
							<SupportingText size="caption">{waitingOnLine(right)}</SupportingText>
						{/if}
					</AttentionPanel>
				{/if}

				{#if execution.stage === "planning" || plans.length > 0 || plansReach === "unavailable"}
					<PlanPanel
						{execution}
						{plans}
						{plansReach}
						{questions}
						{questionsReach}
						{right}
						timezone={workspace.timezone}
						links={reviewLinks}
						onapprove={approvePlan}
						onrevise={revisePlan}
						onretry={() => invalidate(keys.execution(execution.id))}
					/>
				{/if}

				<RunActions
					{execution}
					{now}
					timezone={workspace.timezone}
					oncancel={cancel}
					onrestart={restart}
					onretain={retain}
				/>

				<ChangesetPanel
					{execution}
					{changeset}
					links={run.codeLinks}
					review={reviewHref}
					{downloadOf}
				/>

				<RunTimeline
					{timeline}
					timezone={workspace.timezone}
					more={moreTimeline}
					loading={reading.busy("timeline")}
					failed={readingFailed}
					onmore={readOnTimeline}
				/>

				<ServicesPanel
					{execution}
					services={run.services}
				/>

				<PreviewsPanel
					{execution}
					previews={run.previews}
					runner={run.runner}
					minted={mintedUrls}
					{now}
					timezone={workspace.timezone}
					onshare={share}
					onrevoke={revoke}
				/>

				{#if questions.length > (asking ? 1 : 0)}
					<section class="flex min-w-0 flex-col gap-2" aria-label="Questions">
						<Eyebrow rule>Questions</Eyebrow>
						<QuestionList
							questions={questions.filter((question) => question.id !== asking?.id)}
							timezone={workspace.timezone}
							canAnswer={right.canDecide}
							refusal={waitingOnLine(right)}
							onanswer={answer}
							ondismiss={dismiss}
						/>
					</section>
				{/if}
			{/if}
		</div>
	</div>
</div>

<ConfirmDialog
	bind:open={givingUp}
	title="Give up on publishing?"
	description="The run ends as failed. What was already published stays, and the rest is never pushed."
	action="Give up"
	onconfirm={abandonPublication}
/>
