<script lang="ts">
	import { untrack } from "svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { invalidate } from "#lib/api/invalidate.js";
	import ArrowLeft from "@lucide/svelte/icons/arrow-left";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import FolderTree from "@lucide/svelte/icons/folder-tree";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Sheet from "#lib/components/ui/sheet/index.js";
	import * as ToggleGroup from "#lib/components/ui/toggle-group/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Markdown from "#lib/issues/markdown.svelte";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { attempt, unknownLine, type ApiResult, type Outcome } from "#lib/api/attempt.js";
	import { Drafts } from "#lib/drafts.svelte.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import { useRealtime } from "#lib/realtime/connection.svelte.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { onDateAndTime } from "#lib/time.js";
	import RunState from "#lib/executions/run-state.svelte";
	import ReviewFile from "#lib/executions/review-file.svelte";
	import ReviewFiles from "#lib/executions/review-files.svelte";
	import ReviewSubmit from "#lib/executions/review-submit.svelte";
	import ReviewCommits from "#lib/executions/review-commits.svelte";
	import ReviewPreviews from "#lib/executions/review-previews.svelte";
	import ReviewRevisions from "#lib/executions/review-revisions.svelte";
	import {
		changeStatLine,
		readRunFailure,
		runFailureMessage,
		type Execution,
	} from "#lib/executions/executions.js";
	import type { DiffAnchor } from "#lib/executions/diff.js";
	import {
		decisionHold,
		draftCount,
		fileId,
		olderRevisionLine,
		readingLatest,
		repositoryNote,
		reviewClosedLine,
		reviewOpen,
		revisionLabel,
		moreFilesLabel,
		reviewFilesStep,
		snapshotTotals,
		submittedLine,
		unchangedLine,
		unchangedTitle,
		threadsOf,
		threadsOn,
		verdictLabel,
		viewedKey,
		type ListedRepository,
		type ReviewComment,
		type ReviewLayout,
		type ReviewVerdict,
		type ReviewView,
		type ReviewedRepository,
	} from "#lib/executions/review.js";
	import { reviewPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	type CommentChange = (held: ReviewComment[]) => ReviewComment[];

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? reviewPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const workspace = $derived(data.workspace);
	const base = $derived<ReviewView>(preview?.review ?? data.review);
	const changes = new Tentative<CommentChange>();
	const writing = new Drafts();

	let sought = $state.raw<ReviewView | null>(null);

	const view = $derived.by((): ReviewView => {
		if (base.kind !== "ready") return base;

		return {
			...base,
			review: {
				...base.review,
				comments: changes
					.over(base)
					.reduce((held, change) => change(held), base.review.comments),
			},
			repositories: base.repositories.map((repository) => {
				const diff = repository.artifactId ? data.diffs[repository.artifactId] : undefined;

				if (diff) return { ...repository, diff };

				return sought === base && repository.artifactId
					? { ...repository, diff: { kind: "failed" as const } }
					: repository;
			}),
		};
	});
	const ready = $derived(view.kind === "ready" ? view : undefined);
	const execution = $derived(ready?.execution);

	const layoutKey = "norn:review-layout";

	let layout = $state<ReviewLayout>("unified");
	let viewed = $state<Record<string, boolean>>({});
	let filesOpen = $state(false);

	const latest = $derived(ready ? readingLatest(ready.review) : true);
	const open = $derived(Boolean(execution) && reviewOpen(execution!) && latest);
	const threads = $derived(threadsOf(ready?.review.comments ?? []));
	const drafts = $derived(draftCount(ready?.review.comments ?? []));
	const locked = $derived(ready && decisionHold(ready));
	const runHref = $derived(
		execution ? workspacePath(workspace.slug, `/executions/${execution.id}`) : ""
	);
	const totals = $derived(snapshotTotals(ready?.review.repositories ?? []));

	let shownFiles = $state<Record<string, number>>({});

	function shownOf(repository: string): number {
		return shownFiles[repository] ?? reviewFilesStep;
	}

	function showMore(repository: string) {
		shownFiles[repository] = shownOf(repository) + reviewFilesStep;
	}

	function filesOf(repository: ReviewedRepository) {
		return repository.diff.kind === "ready" ? repository.diff.files.slice(0, shownOf(repository.repository)) : [];
	}

	function remainingOf(repository: ReviewedRepository): number {
		return repository.diff.kind === "ready"
			? Math.max(0, repository.diff.files.length - shownOf(repository.repository))
			: 0;
	}

	function nearEnd(repository: string) {
		return (node: HTMLElement) => {
			const observer = new IntersectionObserver(
				(entries) => {
					if (entries.some((entry) => entry.isIntersecting)) showMore(repository);
				},
				{ rootMargin: "800px 0px" }
			);

			observer.observe(node);

			return () => observer.disconnect();
		};
	}

	const listed = $derived<ListedRepository[]>(
		(ready?.repositories ?? []).map((repository, repositoryIndex) => ({
			repository: repository.repository,
			note: repositoryNote(repository),
			remaining: remainingOf(repository),
			files: filesOf(repository).map((file, index) => ({
				id: fileId(repositoryIndex, index),
				file,
				threads: threadsOn(threads, repository.repository, file.path).length,
				viewed: isViewed(repository, file.path),
			})),
		}))
	);

	function read(key: string): string | null {
		try {
			return localStorage.getItem(key);
		} catch {
			return null;
		}
	}

	function write(key: string, value: string | null) {
		try {
			if (value === null) localStorage.removeItem(key);
			else localStorage.setItem(key, value);
		} catch {
			return;
		}
	}

	$effect(() => {
		if (read(layoutKey) === "split") layout = "split";
	});

	function isViewed(repository: ReviewedRepository, path: string): boolean {
		if (!execution) return false;

		const key = viewedKey(execution.id, repository, path);

		return viewed[key] ?? read(key) === "1";
	}

	function markViewed(repository: ReviewedRepository, path: string, seen: boolean) {
		const key = viewedKey(execution!.id, repository, path);

		viewed = { ...viewed, [key]: seen };
		write(key, seen ? "1" : null);
	}

	function chooseLayout(chosen: string) {
		if (chosen !== "unified" && chosen !== "split") return;

		layout = chosen;
		write(layoutKey, chosen);
	}

	const realtime = useRealtime();

	const unread = $derived(
		!preview && (ready?.repositories.some(({ diff }) => diff.kind === "loading") ?? false)
	);

	$effect(() => {
		if (!unread) return;

		const source = untrack(() => base);

		void invalidate(keys.executionDiffs(untrack(() => execution!.id))).then(() => (sought = source));
	});

	$effect(() => {
		if (!realtime || !ready) return;

		const openRun = ready.execution.id;

		return realtime.on((event) => {
			if (
				event.kind !== "execution.review" &&
				event.kind !== "execution.changeset" &&
				event.kind !== "execution.updated"
			) {
				return;
			}

			const touched = event.payload as { id?: string; executionId?: string };

			if ((touched.id ?? touched.executionId) !== openRun) return;

			realtime.refetch(keys.executionReview(openRun));
		});
	});

	async function act<T>(
		run: () => Promise<ApiResult<T>>,
		answered: (value: T) => CommentChange,
		shown?: CommentChange
	): Promise<string | null> {
		const id = changes.begin(shown ?? ((held) => held));
		const outcome = await attempt({ run });

		if (outcome.kind !== "done") {
			changes.drop(id);

			return refusalLine(outcome);
		}

		changes.settle(id, base, answered(outcome.value));
		catchUp();

		return null;
	}

	function refusalLine(outcome: Outcome<unknown>): string {
		return outcome.kind === "refused"
			? runFailureMessage(readRunFailure(outcome.problem))
			: unknownLine;
	}

	function catchUp() {
		const key = keys.executionReview(execution!.id);

		if (realtime?.connected) realtime.refetch(key);
		else void invalidate(key);
	}

	function added(comment: ReviewComment): CommentChange {
		return (held) => [...held.filter((other) => other.id !== comment.id), comment];
	}

	function replaced(comment: ReviewComment): CommentChange {
		return (held) => held.map((other) => (other.id === comment.id ? comment : other));
	}

	function pathOf(current: Execution) {
		return { workspaceId: workspace.id, executionId: current.id };
	}

	function comment(
		repository: ReviewedRepository,
		path: string,
		anchor: DiffAnchor,
		hunk: string,
		body: string,
		publish: boolean
	): Promise<string | null> {
		return act(
			() =>
			api.POST("/workspaces/{workspaceId}/executions/{executionId}/review/comments", {
				params: { path: pathOf(execution!) },
				body: {
					repository: repository.repository,
					path,
					side: anchor.side,
					line: anchor.line,
					hunk,
					body,
					publish,
				},
			}),
			added
		);
	}

	function reply(parentId: string, body: string, publish: boolean): Promise<string | null> {
		return act(
			() =>
			api.POST("/workspaces/{workspaceId}/executions/{executionId}/review/comments", {
				params: { path: pathOf(execution!) },
				body: { parentId, body, publish },
			}),
			added
		);
	}

	function edit(reviewCommentId: string, body: string): Promise<string | null> {
		return act(
			() =>
			api.PATCH(
				"/workspaces/{workspaceId}/executions/{executionId}/review/comments/{reviewCommentId}",
				{ params: { path: { ...pathOf(execution!), reviewCommentId } }, body: { body } }
			),
			replaced
		);
	}

	function remove(reviewCommentId: string): Promise<string | null> {
		return act(
			() =>
			api.DELETE(
				"/workspaces/{workspaceId}/executions/{executionId}/review/comments/{reviewCommentId}",
				{ params: { path: { ...pathOf(execution!), reviewCommentId } } }
			),
			() => (held) =>
				held.filter(
					(other) => other.id !== reviewCommentId && other.parentId !== reviewCommentId
				)
		);
	}

	function resolve(reviewCommentId: string, resolved: boolean): Promise<string | null> {
		return act(
			() =>
			api.POST(
				"/workspaces/{workspaceId}/executions/{executionId}/review/comments/{reviewCommentId}/resolve",
				{ params: { path: { ...pathOf(execution!), reviewCommentId } }, body: { resolved } }
			),
			replaced,
			(held) =>
				held.map((other) =>
					other.id === reviewCommentId
						? { ...other, resolvedAt: resolved ? data.now : undefined }
						: other
				)
		);
	}

	async function submit(verdict: ReviewVerdict, summary: string): Promise<string | null> {
		const { id, reference } = execution!;
		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/executions/{executionId}/reviews", {
					params: { path: pathOf(execution!) },
					body: { verdict, summary, heads: ready!.review.heads },
				}),
		});

		if (outcome.kind !== "done") return refusalLine(outcome);

		await Promise.all([
			invalidate(keys.executionReview(id)),
			invalidate(keys.reviews(workspace.id)),
		]);
		showSuccess(submittedLine(verdict, reference));

		return null;
	}
</script>

<svelte:head>
	<title>
		{execution ? `Review ${execution.reference} · ` : "Review · "}{workspace.name} · Norn
	</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<a
				href={execution ? runHref : workspacePath(workspace.slug, "/reviews")}
				class="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
			>
				<ArrowLeft aria-hidden="true" class="size-3.5" />
				{execution ? `Run ${execution.reference}` : "Reviews"}
			</a>
		</PageBar>
	</div>

	<div class="flex-1 overflow-auto [--review-bar:--spacing(21)] sm:[--review-bar:--spacing(13)]">
		{#if view.kind === "loading"}
			<h1 class="sr-only">Review changes</h1>
			<p class="mx-auto my-10 w-full max-w-180 px-4 text-sm text-muted-foreground">Reading the changes…</p>
		{:else if view.kind === "not_found"}
			<div class="mx-auto my-10 flex w-full max-w-180 flex-col gap-2 px-4">
				<Heading as="h1">No such run</Heading>
				<SupportingText>
					This run is not here. It may have been on an issue you cannot see.
				</SupportingText>
				<a href={workspacePath(workspace.slug, "/reviews")} class="text-sm text-ink-900 underline underline-offset-2">
					Back to reviews
				</a>
			</div>
		{:else if view.kind === "revision_not_found"}
			<div class="mx-auto my-10 flex w-full max-w-180 flex-col gap-2 px-4">
				<Heading as="h1">No such revision</Heading>
				<SupportingText>
					This run never finished a pass with that number.
				</SupportingText>
				<a
					href={workspacePath(workspace.slug, `/executions/${view.executionId}/review`)}
					class="text-sm text-ink-900 underline underline-offset-2"
				>
					Read the latest revision
				</a>
			</div>
		{:else if view.kind === "unavailable"}
			<h1 class="sr-only">Review changes</h1>
			<div class="mx-auto my-10 w-full max-w-180 px-4">
				<LoadFailure resource="these changes" retry />
			</div>
		{:else if ready && execution}
			<div
				class="sticky top-0 z-20 flex h-(--review-bar) flex-wrap items-center justify-between gap-x-2 py-1 sm:flex-nowrap sm:py-0 border-b border-line-default bg-paper-3 px-3 sm:gap-3 sm:px-4"
			>
				<div class="flex min-w-0 basis-full items-baseline gap-x-2 overflow-hidden sm:flex-1 sm:gap-x-3">
					<Heading as="h1" size="label" class="shrink-0 tabular-nums">{execution.reference}</Heading>
					<RunState state={execution.state} />
					{#if ready.review.revision > 0}
						<span class="shrink-0 font-mono text-2xs text-muted-foreground">
							{revisionLabel(ready.review.revision)}
						</span>
					{/if}
					<span class="hidden truncate font-mono text-2xs text-muted-foreground sm:inline">
						{changeStatLine(totals)}
					</span>
				</div>

				<Button
					variant="outline"
					size="sm"
					class="lg:hidden"
					onclick={() => (filesOpen = true)}
					aria-label="Changed files"
				>
					<FolderTree aria-hidden="true" />
					<span class="hidden sm:inline">Files</span>
				</Button>

				<ToggleGroup.Root
					type="single"
					value={layout}
					onValueChange={chooseLayout}
					variant="outline"
					size="sm"
					class="hidden md:flex"
					aria-label="How the diff is laid out"
				>
					<ToggleGroup.Item value="unified">Unified</ToggleGroup.Item>
					<ToggleGroup.Item value="split">Split</ToggleGroup.Item>
				</ToggleGroup.Root>

				{#if open}
					<ReviewSubmit {drafts} {locked} onsubmit={submit} />
				{/if}
			</div>

			<div
				class="mx-auto grid w-full max-w-360 grid-cols-1 gap-4 px-2 py-4 sm:px-4 pb-[calc(--spacing(10)+env(safe-area-inset-bottom))] lg:grid-cols-[15rem_minmax(0,1fr)]"
			>
				<aside class="hidden lg:block">
					<div class="sticky top-[calc(var(--review-bar)+--spacing(4))] max-h-[calc(100dvh-var(--review-bar)-8rem)] overflow-y-auto rounded-lg bg-paper-3 p-3">
						<ReviewFiles repositories={listed} onmore={showMore} />
					</div>
				</aside>

				<div class="flex min-w-0 flex-col gap-4">
					{#if !latest}
						<p class="rounded-sm border border-line-default bg-paper-1 px-3 py-2 text-sm text-ink-900 text-pretty">
							{olderRevisionLine(ready.review)}
							<a href="?" class="underline underline-offset-2">Read the latest</a>
						</p>
					{:else if !open}
						<p class="rounded-sm border border-line-default bg-paper-1 px-3 py-2 text-sm text-ink-900 text-pretty">
							{reviewClosedLine(execution)}
							<a href={runHref} class="underline underline-offset-2">Follow the run</a>
						</p>
					{:else}
						<p class="max-w-prose text-sm leading-normal text-muted-foreground text-pretty">
							Nothing here has been pushed. Comment on any line; your comments stay drafts until you finish
							your review. Approving pushes the branch and opens the pull request.
						</p>
					{/if}

					{#if open && ready.questionsReach === "unavailable"}
						<LoadFailure
							resource="this run’s questions"
							detail="You can comment, but approving and sending back wait until they are read."
							retry
							source={keys.executionReview(execution.id)}
						/>
					{/if}

					{#if ready.review.revisions.length > 1}
						<ReviewRevisions
							revisions={ready.review.revisions}
							current={ready.review.revision}
							latest={ready.review.latestRevision}
							timezone={workspace.timezone}
						/>
					{/if}

					{#if ready.review.unchanged}
						<Alert.Root variant="warning">
							<CircleAlert aria-hidden="true" class="size-4" />
							<Alert.Title>{unchangedTitle(ready.review)}</Alert.Title>
							<Alert.Description>{unchangedLine}</Alert.Description>
						</Alert.Root>
					{/if}

					{#if ready.review.summary}
						<section class="flex min-w-0 flex-col gap-1.5" aria-label="What the coding agent said">
							<Eyebrow rule>What the coding agent said</Eyebrow>
							<p class="max-w-prose text-sm leading-normal break-words text-ink-900 text-pretty">
								{ready.review.summary}
							</p>
						</section>
					{/if}

					{#if ready.review.revision > 0}
						<ReviewPreviews
							review={ready.review}
							agentName={execution?.agentName}
							deciding={open && locked === undefined}
							onfix={(request) => submit("request_changes", request)}
						/>
					{/if}

					{#if ready.review.reviews.length > 0}
						<section class="flex min-w-0 flex-col gap-2" aria-label="Reviews so far">
							<Eyebrow rule>Reviews so far</Eyebrow>
							<ol class="flex min-w-0 flex-col gap-2">
								{#each ready.review.reviews as held (held.id)}
									<li class="flex min-w-0 flex-col gap-1 rounded-sm border border-line-default bg-card px-3 py-2">
										<div class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
											<span class="text-xs font-medium text-ink-900">{held.authorName || "Somebody"}</span>
											<Eyebrow
												tone={held.verdict === "approve" ? "success" : held.verdict === "request_changes" ? "attention" : "muted"}
											>
												{verdictLabel(held.verdict)}
											</Eyebrow>
											<Metadata size="micro" format="code">{revisionLabel(held.revision)}</Metadata>
											<time class="tabular-nums text-xs text-muted-foreground" datetime={held.submittedAt}>
												{onDateAndTime(held.submittedAt, workspace.timezone)}
											</time>
										</div>
										{#if held.summary}
											<Markdown source={held.summary} class="text-sm" />
										{/if}
									</li>
								{/each}
							</ol>
						</section>
					{/if}

					{#if ready.repositories.length === 0}
						<p class="py-6 text-sm text-muted-foreground">
							The run reported no repository it changed, so there is nothing to review line by line.
						</p>
					{/if}

					{#each ready.repositories as repository, repositoryIndex (repository.repository)}
						<section class="flex min-w-0 flex-col gap-3" aria-label={repository.repository}>
							<div class="flex min-w-0 flex-wrap items-baseline gap-x-3 gap-y-1">
								<Heading size="label">{repository.repository}</Heading>
								{#if repository.branch}
									<span class="inline-flex min-w-0 items-center gap-1 font-mono text-2xs break-all text-muted-foreground">
										<Chisel name="branch" aria-hidden="true" class="size-3 shrink-0" />
										{repository.branch}
									</span>
								{/if}
								<span class="font-mono text-2xs whitespace-nowrap">
									<span class="text-success">+{repository.additions}</span>
									<span class="text-destructive">−{repository.deletions}</span>
								</span>
							</div>

							{#if repository.commits.length > 0}
								<ReviewCommits {repository} />
							{/if}

							{#if repositoryNote(repository)}
								<SupportingText size="caption">
									{repositoryNote(repository)}
									{#if repository.artifactId}
										<a
											href={`/v1/workspaces/${workspace.id}/executions/${execution.id}/artifacts/${repository.artifactId}/content`}
											class="underline underline-offset-2 hover:text-foreground"
										>
											Download the full diff
										</a>
									{/if}
								</SupportingText>
							{/if}

							{#if repository.diff.kind === "ready"}
								{#each filesOf(repository) as file, index (fileId(repositoryIndex, index))}
									<ReviewFile
										id={fileId(repositoryIndex, index)}
										{file}
										origin={repository.artifactId
											? { workspaceId: workspace.id, executionId: execution.id, artifactId: repository.artifactId }
											: undefined}
										threads={threadsOn(threads, repository.repository, file.path)}
										drafts={writing}
										subject={`${execution.id}:${repository.repository}:${file.path}`}
										{layout}
										viewed={isViewed(repository, file.path)}
										{open}
										timezone={workspace.timezone}
										onviewed={(seen) => markViewed(repository, file.path, seen)}
										oncomment={(anchor, hunk, body, publish) =>
											comment(repository, file.path, anchor, hunk, body, publish)}
										onreply={reply}
										onedit={edit}
										ondelete={remove}
										onresolve={resolve}
									/>
								{/each}

								{#if remainingOf(repository) > 0}
									<div class="flex justify-center py-2" {@attach nearEnd(repository.repository)}>
										<Button variant="outline" size="sm" onclick={() => showMore(repository.repository)}>
											{moreFilesLabel(remainingOf(repository))}
										</Button>
									</div>
								{/if}
							{/if}
						</section>
					{/each}
				</div>
			</div>

			<Sheet.Root bind:open={filesOpen}>
				<Sheet.Content side="left" class="w-[min(20rem,85vw)] overflow-y-auto p-4">
					<Sheet.Header class="p-0">
						<Sheet.Title>Changed files</Sheet.Title>
					</Sheet.Header>
					<ReviewFiles repositories={listed} onpick={() => (filesOpen = false)} onmore={showMore} />
				</Sheet.Content>
			</Sheet.Root>
		{/if}
	</div>
</div>
