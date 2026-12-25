<script lang="ts">
	import Illustration from "#lib/components/norn/illustration.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import CreateAction from "#lib/components/norn/create-action.svelte";
	import ConsoleBar from "#lib/components/norn/console-bar.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import ThreadIcon from "#lib/components/norn/thread-icon.svelte";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import { bindShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { nthState, sendStatus, statusIndexOf, statusMessage } from "#lib/issues/set-status.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import Retry from "#lib/components/norn/retry.svelte";
	import TaskRow from "#lib/components/norn/task-row.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { untrack } from "svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { navigating, page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import { attempt } from "#lib/api/attempt.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import { Turns } from "#lib/api/turns.js";
	import { offerUndo, withdrawUndo } from "#lib/issues/undo.js";
	import { edited, perIssue, type PendingEdit } from "#lib/issues/pending.js";
	import { useRealtime } from "#lib/realtime/connection.svelte.js";
	import { cursorOf, gather, joined, moreFailedLine, rowsOf, type Listed, type Page } from "#lib/api/listed.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { bucketsOf, groupsOf } from "#lib/tasks/tasks.js";
	import type { MyTasksPreview, TaskBucket } from "#lib/tasks/types.js";
	import { api } from "#lib/api/index.js";
	import DisplayMenu from "#lib/issues/display-menu.svelte";
	import FilterBar from "#lib/issues/filter-bar.svelte";
	import { clearedLink, dueEntries, type FacetCatalogue } from "#lib/issues/facet-options.js";
	import { priorities } from "#lib/issues/issues.js";
	import { linkTo, type Changes } from "#lib/issues/linking.js";
	import { withReturn } from "#lib/issues/return-to-list.js";
	import { handOver } from "#lib/issues/queue.js";
	import { rememberOrder } from "#lib/issues/visit-order.js";
	import {
		carriesDisplay,
		displayCookie,
		keepDisplay,
		presentationOf,
		readDisplay,
		surfaceDefaults,
		surfaceGroupings,
		surfaceOrderings,
		writeDisplay,
	} from "#lib/issues/display.js";
	import { announceCreated, answerRefusal } from "#lib/issues/created-toast.js";
	import { settledWith, unsettled, withDraft, type IssueCreation } from "#lib/issues/creating.js";
	import { pickableFacets, type FacetKind } from "#lib/issues/facets.js";
	import { registerNewIssue, useNewIssue } from "#lib/issues/new-issue.svelte.js";
	import type { ColumnPaging } from "#lib/issues/paging.js";
	import type { Issue } from "#lib/issues/issues.js";
	import type { TeamCycle } from "#lib/cycles/cycles.js";
	import type { MyTasksPageData } from "./listing.server.js";
	import type { IssuesListingScope } from "#lib/issues/listing.js";
	import type { Team } from "#lib/team/teams.js";
	import type { WorkflowState } from "#lib/team/states.js";
	import IssuePreview from "#lib/issues/issue-preview.svelte";

	let {
		data,
		current,
		preview,
	}: {
		data: IssuesListingScope & MyTasksPageData & { teams: Team[] | null; states: WorkflowState[] };
		current?: string;
		preview?: MyTasksPreview;
	} = $props();

	type Extra = Page<Issue> & { signature: string };

	let extra = $state.raw<Extra | null>(null);
	let creations = $state.raw<IssueCreation[]>([]);
	let localPaging = $state<ColumnPaging>({ kind: "idle" });
	const edits = new Tentative<PendingEdit>();
	const turns = new Turns();
	const realtime = useRealtime();

	const signature = $derived(JSON.stringify(data.query));
	const grown = $derived(extra?.signature === signature ? extra : null);
	const rows = $derived.by<Listed<Issue>>(() => {
		if (preview?.rows) return preview.rows;

		const first = data.rows;
		const drafts = creations.map((creation) => creation.issue);

		if (first.kind !== "ready") {
			return drafts.length > 0 && first.kind !== "unavailable"
				? { kind: "ready", rows: drafts }
				: first;
		}

		return {
			kind: "ready",
			rows: joined(joined(drafts, first.rows), grown?.rows ?? []),
			nextCursor: grown ? grown.nextCursor : first.nextCursor,
		};
	});

	$effect(() => {
		void data.rows;
		creations = unsettled(untrack(() => creations));
		untrack(() => void refreshExtra());
	});
	const loaded = $derived.by(() => {
		const waiting = perIssue(edits.over(data.rows));

		return rowsOf(rows).map((issue) => edited(issue, waiting));
	});
	const nextCursor = $derived(cursorOf(rows));
	const paging = $derived<ColumnPaging>(preview?.paging ?? localPaging);

	const raising = useNewIssue();

	registerNewIssue(() => ({
		seed: { assigneeId: data.assigneeId },
		onraising: (key, draft) => {
			if (draft.assigneeAccountId !== data.assigneeId) return false;

			creations = withDraft(creations, key, draft);

			return true;
		},
		onsettled: (outcome) => {
			creations = settledWith(creations, outcome);

			if (outcome.kind === "refused") {
				answerRefusal(outcome, (input) => raising.raise(input));

				return;
			}

			announceCreated(
				outcome.issue,
				workspacePath(data.workspace.slug, `/issues/${outcome.issue.reference}`),
				page.url.origin
			);
			catchUp();
		},
	}));

	const basePath = $derived(workspacePath(data.workspace.slug, "/my-tasks"));

	const facets = $derived(preview ? {} : data.facets);

	const inPlace = $derived(
		!current && page.shallow?.url.pathname === basePath ? page.shallow.url.searchParams : null
	);
	const display = $derived.by(() => {
		if (!inPlace) return data.display;

		const shown = readDisplay(inPlace, surfaceDefaults.tasks);

		return { ...data.display, ...presentationOf(shown), grouping: shown.grouping };
	});
	const arrivingAt = $derived(
		!current && navigating.to && !navigating.shallow && navigating.to.url.pathname === basePath
			? navigating.to.url.searchParams
			: null
	);
	const chosenDisplay = $derived(
		arrivingAt && carriesDisplay(arrivingAt) ? readDisplay(arrivingAt, surfaceDefaults.tasks) : display
	);

	$effect(() => {
		if (current || preview || !carriesDisplay(inPlace ?? page.url.searchParams)) return;

		keepDisplay(displayCookie("tasks", data.assigneeId, data.workspace.id), writeDisplay(display));
	});

	function present(changes: Changes) {
		void goto(linkWith(changes), { shallow: !current, replace: !current, reset: false });
	}

	const params = $derived.by(() => {
		const q = new URLSearchParams();

		for (const [kind, value] of Object.entries(facets)) if (value) q.set(kind, value);

		for (const [key, value] of writeDisplay(display)) q.set(key, value);

		return q;
	});

	const linkWith = $derived((changes: Record<string, string | null>) =>
		linkTo(basePath, params, changes)
	);

	const returnTo = $derived(linkWith({}));
	const issueHref = $derived((reference: string) =>
		withReturn(workspacePath(data.workspace.slug, `/issues/${reference}`), returnTo)
	);

	const cycles = $derived(
		(data.cycles ?? []).map((entry) => ({
			value: entry.cycle.id,
			label: cycleLabel(entry),
		}))
	);

	function cycleLabel(entry: TeamCycle): string {
		const key = (data.teams ?? []).find((team) => team.id === entry.teamId)?.key;

		return key ? `${entry.cycle.name} · ${key}` : entry.cycle.name;
	}

	const offered = $derived<FacetKind[]>([
		...pickableFacets.filter((kind) => kind !== "assignee"),
		...(cycles.length > 0 ? (["cycle"] as FacetKind[]) : []),
	]);

	const catalogue = $derived<FacetCatalogue>({
		state: data.states.map((state) => ({ value: state.id, label: state.name })),
		priority: priorities.map((entry) => ({ value: entry.value, label: entry.label })),
		label: (data.labels ?? []).map((label) => ({
			value: label.id,
			label: label.name,
			color: label.color,
		})),
		project: (data.projects ?? []).map((project) => ({ value: project.id, label: project.name })),
		due: dueEntries(),
		cycle: cycles,
	});

	const cleared = $derived(clearedLink(offered, linkWith));

	const buckets = $derived<TaskBucket[]>(
		preview?.buckets ??
			(display.grouping === "due"
				? bucketsOf(loaded, data.assignee, data.now, data.workspace.timezone)
				: groupsOf(loaded, data.assignee, display.grouping, {
						states: data.states,
						projects: data.projects ?? [],
					}))
	);
	const total = $derived(buckets.reduce((sum, bucket) => sum + bucket.tasks.length, 0));

	async function readRows(cursor: string): Promise<Page<Issue> | null> {
		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/issues/query", {
					params: { path: { workspaceId: data.workspace.id } },
					body: { ...data.query, cursor },
				}),
		});

		return outcome.kind === "done"
			? { rows: outcome.value.issues, nextCursor: outcome.value.nextCursor }
			: null;
	}

	async function refreshExtra() {
		const held = grown;
		const source = data.rows;

		if (!held || held.rows.length === 0) return;

		const fresh = await gather(readRows, cursorOf(source), held.rows.length);

		if (fresh && data.rows === source && extra === held) extra = { ...fresh, signature: held.signature };
	}

	async function loadMore() {
		if (!nextCursor || localPaging.kind === "loading") return;

		const from = signature;

		localPaging = { kind: "loading" };

		const next = await readRows(nextCursor);

		localPaging = next ? { kind: "idle" } : { kind: "unavailable" };

		if (!next || from !== signature) return;

		extra = {
			signature: from,
			rows: joined(grown?.rows ?? [], next.rows),
			nextCursor: next.nextCursor,
		};
	}

	const flat = $derived(buckets.flatMap((bucket) => bucket.tasks).filter((task) => !task.draftKey));
	const referenceWidth = $derived(Math.max(5, ...flat.map((task) => task.id.length)) + 1);

	$effect(() => {
		if (!current && !preview) handOver(returnTo, { kind: "tasks", listing: { ...data, display } });
	});

	$effect(() => {
		if (!current) rememberOrder(returnTo, flat.map((task) => task.id));
	});

	const cursor = listCursor(() => ({
		rows: flat,
		referenceOf: (task) => task.id,
		hrefOf: (task) => issueHref(task.id),
		open: (task) => void goto(issueHref(task.id)),
	}));

	$effect(() => {
		if (current) cursor.land(current);
	});

	const issueOf = $derived(new Map(loaded.map((issue) => [issue.reference, issue])));

	let filterOpen = $state(false);

	bindShortcuts({
		"issue-filter": () => (filterOpen = true),
		"status-set": (binding) => void moveStatus(statusIndexOf(binding)),
	});

	async function moveStatus(nth: number) {
		const task = cursor.row;
		const issue = task && issueOf.get(task.id);
		const state = issue && nthState(data.states, issue.teamId, nth);

		if (!issue || !state || issue.state.id === state.id) return;

		const before = issue.state;

		if (!(await move(issue, state))) return;

		offerUndo(
			issue.id,
			["state"],
			showSuccess(statusMessage({ kind: "changed", state }, issue.reference), {
				href: workspacePath(data.workspace.slug, `/issues/${issue.reference}`),
				onaction: () =>
					void move(issue, before).then((undone) => {
						if (undone) showSuccess(`Put ${issue.reference} back`);
					}),
			})
		);
	}

	async function move(issue: Issue, state: Issue["state"]): Promise<boolean> {
		withdrawUndo([issue.id], ["state"]);

		const id = edits.begin({ issueId: issue.id, fields: { state } });
		const outcome = await turns.take(issue.id, () =>
			sendStatus(data.workspace.id, rowsOf(rows).find((each) => each.id === issue.id) ?? issue, state)
		);

		if (outcome.kind === "changed") {
			edits.settle(id, data.rows);
		} else {
			edits.drop(id);
			showFailure(statusMessage(outcome, issue.reference), {
				href: workspacePath(data.workspace.slug, `/issues/${issue.reference}`),
			});
		}

		catchUp();

		return outcome.kind === "changed";
	}

	function catchUp() {
		if (realtime?.connected) realtime.refetch(keys.issues(data.workspace.id));
		else void invalidate(keys.issues(data.workspace.id));
	}
</script>

<div
	class="issue-register @container/register relative flex min-h-0 flex-1 flex-col"
	style="--reference-width: {referenceWidth}ch"
>
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<div class="flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
				<ThreadIcon name="my-issues" />
				<Heading as="h1" class="shrink-0">My tasks</Heading>
				{#if rows.kind === "ready"}
					<Metadata format="number">
						{total}{nextCursor ? "+" : ""}
					</Metadata>
				{/if}
			</div>
			<CreateAction class="hidden sm:inline-flex" onclick={() => raising.raise()}>New issue</CreateAction>
		</PageBar>
		<ConsoleBar label="Filters and display">
			<FilterBar {facets} {offered} {catalogue} {linkWith} bind:open={filterOpen} />

			<div class="min-w-2 flex-1"></div>

			<div class="flex shrink-0 items-center gap-1">
				<DisplayMenu
					display={chosenDisplay}
					onpresent={present}
					regroups={false}
					defaults={surfaceDefaults.tasks}
					groupings={surfaceGroupings.tasks}
					orderings={surfaceOrderings.tasks}
					{linkWith}
					emptyGroups={false}
				/>
			</div>
		</ConsoleBar>
	</div>


	<div aria-busy={arrivingAt !== null} class="flex-1 overflow-auto px-1.5 motion-stale">
		{#if rows.kind === "loading"}
			<div class="flex flex-col gap-1.5 p-3.5" aria-busy="true">
				{#each [0, 1, 2] as row (row)}
					<Skeleton class="h-7.5" />
				{/each}
			</div>
		{:else if rows.kind === "unavailable"}
			<div class="flex flex-col items-center gap-3 px-6 py-12 text-center">
				<p class="text-md font-medium tracking-snug text-ink-900">
					We could not read your tasks
				</p>
				<SupportingText size="body" class="max-w-75">
					Nothing has changed. This is a problem reaching Norn, not an empty workload.
				</SupportingText>
				<Retry />
			</div>
		{:else if rows.kind === "no_matches"}
			<div class="flex flex-col items-center gap-3 px-6 py-12 text-center">
				<p class="caption text-ink-600">
					No tasks match these filters
				</p>
				<Button href={cleared} variant="secondary" size="sm">Clear filters</Button>
			</div>
		{:else if rows.kind === "empty"}
			<div class="flex flex-col items-center gap-1.5 px-6 py-12 text-center">
				<Illustration subject="complete" />
				<Heading size="title">Nothing assigned to you</Heading>
				<SupportingText size="body" class="max-w-75">
					Work assigned to you lands here, grouped by when it is due.
				</SupportingText>
			</div>
		{:else}
			{#each buckets as bucket (bucket.key)}
				<section aria-label={bucket.label}>
					<div
						class="sticky top-0 z-2 flex h-9 items-center gap-2 bg-card px-3"
					>
						<span
							class="caption {bucket.emphasis
								? 'text-ink-900'
								: 'text-ink-600'}"
						>
							{bucket.label}
						</span>
						<Metadata size="micro" format="number">
							{bucket.tasks.length}
						</Metadata>
						<span class="h-px flex-1 bg-line-default" aria-hidden="true"></span>
					</div>
					{#each bucket.tasks as task (task.draftKey ?? task.id)}
						<TaskRow
							{task}
							href={issueHref(task.id)}
							cursor={current ? current === task.id : cursor.holds(task)}
							shown={display.shown}
							now={data.now}
							timezone={data.workspace.timezone}
							showAssignee={false}
						/>
					{/each}
				</section>
			{/each}
		{/if}

		{#if nextCursor || paging.kind === "unavailable"}
			<div class="flex flex-col items-center gap-2 border-t border-line-subtle px-4 py-4">
				{#if paging.kind === "unavailable"}
					<p role="status" class="text-sm text-muted-foreground">{moreFailedLine}</p>
				{/if}
				{#if nextCursor}
					<Button
						variant="secondary"
						size="sm"
						onclick={loadMore}
						disabled={paging.kind === "loading"}
					>
						{paging.kind === "loading" ? "Loading" : "Load more"}
					</Button>
				{/if}
			</div>
		{/if}
	</div>

	<ShortcutBar ids={current ? [] : ["cursor-down", "cursor-open", "issue-preview", "status-set", "issue-new", "issue-filter", "help"]} />
</div>

{#if !current && cursor.row}
	<IssuePreview
		issue={issueOf.get(cursor.row.id)}
		assignee={data.assignee}
		href={issueHref(cursor.row.id)}
		index={cursor.at}
		total={flat.length}
		onstep={(delta) => cursor.move(delta)}
	/>
{/if}
