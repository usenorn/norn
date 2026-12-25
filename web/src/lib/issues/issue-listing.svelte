<script lang="ts">
	import { referenceColumns } from "#lib/components/norn/work-row.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import IssuePreview from "./issue-preview.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import CreateAction from "#lib/components/norn/create-action.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import ConsoleBar from "#lib/components/norn/console-bar.svelte";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import { tick, untrack } from "svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { keys } from "#lib/api/keys.js";
	import { navigating, page } from "$app/state";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import CircleHelp from "@lucide/svelte/icons/circle-help";
	import Folder from "@lucide/svelte/icons/folder";
	import Layers from "@lucide/svelte/icons/layers";
	import List from "@lucide/svelte/icons/list";
	import { SvelteSet } from "svelte/reactivity";
	import UnassignedAvatar from "#lib/components/norn/unassigned-avatar.svelte";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import IssueRow from "#lib/components/norn/issue-row.svelte";
	import PriorityIcon from "#lib/components/norn/priority-icon.svelte";
	import ProgressBar from "#lib/components/norn/progress-bar.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import { setIssueLabels } from "#lib/labels/set-issue-labels.js";
	import type { IssueLabel, Label } from "#lib/labels/labels.js";
	import BulkBar, { type BulkPicker } from "#lib/issues/bulk-bar.svelte";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { bindShortcuts, useShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import { offerUndo, withdrawUndo } from "#lib/issues/undo.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import { announceCreated, answerRefusal } from "./created-toast";
	import { attempt, outcomeLine, unknownLine, type Outcome } from "#lib/api/attempt.js";
	import { statusIndexOf } from "#lib/issues/set-status.js";
	import BulkResult from "#lib/issues/bulk-result.svelte";
	import IssueCard from "#lib/issues/issue-card.svelte";
	import { registerNewIssue, useNewIssue } from "#lib/issues/new-issue.svelte.js";
	import { registerCommandTargets } from "#lib/command/scope.svelte.js";
	import RepeatedIconSource from "#lib/components/norn/repeated-icon-source.svelte";
	import { blankLabels } from "#lib/labels/row-labels.svelte";
	import { admitted } from "#lib/layout/first-rows.js";
	import { RowBudget } from "#lib/layout/row-budget.svelte.js";
	import RowPicker from "#lib/issues/row-picker.svelte";
	import type { RowEditable } from "#lib/issues/row-editing.js";
	import DisplayMenu from "#lib/issues/display-menu.svelte";
	import FilterBar from "#lib/issues/filter-bar.svelte";
	import {
		clearedLink,
		dueEntries,
		unassignedEntry,
		type FacetCatalogue,
	} from "#lib/issues/facet-options.js";
	import { linkTo } from "#lib/issues/linking.js";
	import { withReturn } from "#lib/issues/return-to-list.js";
	import { edgeScroll, type TouchDragHandlers } from "#lib/issues/touch-drag.js";
	import { handOver } from "#lib/issues/queue.js";
	import { rememberOrder } from "#lib/issues/visit-order.js";
	import { failures, rangeBetween, settled, type BulkActionResult } from "#lib/issues/bulk.js";
	import { api } from "#lib/api/index.js";
	import { flash } from "#lib/motion.js";
	import {
		backlogStates,
		boardFor,
		tabCounts,
		type ColumnSource,
		type Issue,
		type IssueColumn,
	} from "#lib/issues/board.js";
	import ColumnMore from "#lib/issues/column-more.svelte";
	import {
		boardGroupings,
		surfaceDefaults,
		atDefaults,
		surfaceOrderings,
		groupings,
		issueTabs,
		orderings,
		tabLabels,
		carriesDisplay,
		displayCookie,
		keepDisplay,
		presentationOf,
		readDisplay,
		readLayout,
		readTab,
		writeDisplay,
	} from "#lib/issues/display.js";
	import {
		noPages,
		pagesOf,
		withFailure,
		withLoading,
		withAnswer,
		withPage,
		withRefreshed,
		type BoardPages,
	} from "#lib/issues/paging.js";
	import { columnQuery, tallyTotal } from "#lib/issues/filter.js";
	import { bulkFields, lastPerIssue, perIssue, type PendingEdit } from "#lib/issues/pending.js";
	import type { components } from "#lib/api/dashboard.gen.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import { Turns } from "#lib/api/turns.js";
	import { useRealtime } from "#lib/realtime/connection.svelte.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import SaveViewForm from "#lib/views/save-view-form.svelte";
	import type { NewIssuePrefill } from "#lib/issues/new-issue-schema.js";
	import {
		settledWith,
		unsettled,
		withDraft,
		type CreationOutcome,
		type IssueCreation,
	} from "#lib/issues/creating.js";
	import {
		changedProperty,
		insertionIndex,
		landing,
		movedInto,
		stayedPut,
		type DropTarget,
		type PendingMove,
		keyOf,
		type IssueMove,
	} from "#lib/issues/drop.js";
	import type { IssueChange } from "#lib/issues/issue-edits.svelte.js";
	import { expectedVersion, remember } from "#lib/issues/versions.js";
	import {
		columnFilter,
		facetCount,
		pickableFacets,
		unassigned,
	} from "#lib/issues/facets.js";
	import { issueFailureMessage, priorities, priorityLabel, readIssueFailure } from "#lib/issues/issues.js";
	import type { IssuePriority } from "#lib/issues/issues.js";
	import { brokenIn } from "#lib/views/applied.js";
	import { referenceLabel, scopeOf, viewsPath } from "#lib/views/views.js";
	import type { WorkflowState } from "#lib/team/states.js";
	import { assignees } from "#lib/workspace/members.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { cycleWindow, onCalendarDate } from "#lib/time.js";
	import { cyclingTeams, openCycles, type TeamCyclesRead } from "#lib/cycles/cycles.js";
	import type { IssuesListingData, IssuesListingScope, IssuesPreview } from "./listing";
	import { gather } from "#lib/api/listed.js";
	import type { Changes } from "#lib/issues/linking.js";
	import Retry from "#lib/components/norn/retry.svelte";
	import { Watch } from "#lib/api/watch.svelte.js";

	let {
		data,
		basePath,
		current,
		preview,
	}: {
		data: IssuesListingData & IssuesListingScope;
		basePath: string;
		current?: string;
		preview?: IssuesPreview;
	} = $props();


	const slug = $derived(data.workspace.slug);
	const at = $derived((path: string) => workspacePath(slug, path));

	let pages = $state.raw<BoardPages>(noPages);
	const moves = new Tentative<PendingMove>();
	const edits = new Tentative<PendingEdit>();
	const turns = new Turns();
	const realtime = useRealtime();
	let creations = $state.raw<IssueCreation[]>([]);

	let dragging = $state<string | null>(null);
	let dropTarget = $state<DropTarget | null>(null);

	const team = $derived(preview?.team ?? data.team);
	const states = $derived(preview?.states ?? data.states ?? []);
	const progress = $derived(preview?.progress ?? data.progress);
	const members = $derived(preview?.members ?? data.members ?? []);
	const people = $derived(assignees(members));
	const labels = $derived(preview?.labels ?? data.labels ?? []);
	const inPlace = $derived(
		!current && page.shallow?.url.pathname === basePath ? page.shallow.url.searchParams : null
	);
	const display = $derived.by(() => {
		const loaded = preview?.display ?? data.display;

		return inPlace
			? { ...loaded, ...presentationOf(readDisplay(inPlace, surfaceDefaults.issues)) }
			: loaded;
	});
	const layout = $derived(inPlace ? readLayout(inPlace) : data.layout);
	const arrivingAt = $derived(
		!current && navigating.to && !navigating.shallow && navigating.to.url.pathname === basePath
			? navigating.to.url.searchParams
			: null
	);
	const chosen = $derived(arrivingAt && carriesDisplay(arrivingAt) ? arrivingAt : null);
	const chosenDisplay = $derived(chosen ? readDisplay(chosen, surfaceDefaults.issues) : display);
	const chosenTab = $derived(chosen ? readTab(chosen) : data.tab);

	$effect(() => {
		if (current || preview || !carriesDisplay(inPlace ?? page.url.searchParams)) return;

		keepDisplay(
			displayCookie("issues", page.data.member?.id ?? "", data.workspace.id),
			writeDisplay(display, layout, data.tab)
		);
	});

	function present(changes: Changes) {
		void goto(linkWith(changes), { shallow: !current, replace: !current, reset: false });
	}
	const facets = $derived(preview?.facets ?? data.facets);

	const base = $derived(preview?.issues ?? data.issues);
	const tallies = $derived(preview?.groups ?? data.groups);

	const source = $derived<ColumnSource | undefined>(
		base && {
			issues: base,
			tallies,
			nextCursor: preview?.nextCursor ?? data.nextCursor,
		}
	);

	const signature = $derived(JSON.stringify(data.query));
	const held = $derived(preview?.pages ?? pagesOf(pages, signature));

	$effect(() => {
		base;
		creations = unsettled(untrack(() => creations));
		untrack(() => void refreshPages());
	});

	async function refreshPages() {
		const loaded = base;
		const from = signature;
		const extra = Object.entries(pagesOf(pages, from)).filter(([, held]) => held.issues.length > 0);

		await Promise.all(
			extra.map(async ([key, held]) => {
				const first =
					display.grouping === "none"
						? data.nextCursor
						: tallies?.find((tally) => tally.key === key)?.nextCursor;
				const fresh = await gather(
					(cursor) => readColumn(key, cursor),
					first ?? undefined,
					held.issues.length
				);

				if (!fresh || base !== loaded || pagesOf(pages, from)[key] !== held) return;

				pages = withRefreshed(pages, from, key, fresh.rows, fresh.nextCursor);
			})
		);
	}

	async function readColumn(key: string, cursor: string) {
		const read = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/issues/query", {
					params: { path: { workspaceId: data.workspace.id } },
					body: columnQuery(data.query, columnFilter(display.grouping, key), cursor),
				}),
		});

		return read.kind === "done"
			? { rows: read.value.issues, nextCursor: read.value.nextCursor }
			: null;
	}

	const arriving = $derived(creations.map((creation) => creation.issue));
	const draftIDs = $derived(new Set(unsettled(creations).map((creation) => creation.issue.id)));

	const applied = $derived(preview?.applied ?? data.applied);
	const teams = $derived(preview?.teams ?? data.teams);
	const broken = $derived(brokenIn(applied));
	const scopeName = $derived(
		applied.kind === "applied" ? applied.view.name : (team?.name ?? data.workspace.name)
	);

	const teamCycles = $derived(
		(data.cycles ?? []).filter((entry) => !team || entry.teamId === team.id).map((entry) => entry.cycle)
	);
	const openCycle = $derived(teamCycles.find((cycle) => cycle.id === facets.cycle));
	const chosenProject = $derived(
		(data.projects ?? []).find((project) => project.id === facets.project)
	);

	const backlog = $derived(backlogStates(states));

	const board = $derived(
		boardFor(
			source,
			display.grouping,
			{
				states,
				members: people,
				projects: data.projects ?? [],
				tab: data.tab,
				backlogStateIds: backlog.map((state) => state.id),
			},
			held,
			{ name: scopeName, teams: teams.length },
			{
				showEmpty: display.showEmpty,
				moves: lastPerIssue(moves.over(base)),
				edits: perIssue(edits.over(base)),
				creations: arriving,
			}
		)
	);
	const columns = $derived(board.kind === "ready" ? board.columns : []);
	const nameOfPerson = $derived(
		(accountId: string | undefined) =>
			members.find((member) => member.accountId === accountId)?.displayName
	);
	const flat = $derived(columns.flatMap((column) => column.issues));
	const referenceWidth = $derived(referenceColumns(flat));
	const offsets = $derived.by(() => {
		const at = new Map<string, number>();
		let seen = 0;

		for (const column of columns) {
			at.set(column.key, seen);
			seen += column.issues.length;
		}

		return at;
	});
	const statesByTeam = $derived.by(() => {
		const byTeam: Record<string, WorkflowState[]> = {};

		for (const state of states) byTeam[state.teamId] = [...(byTeam[state.teamId] ?? []), state];

		return byTeam;
	});
	const statesOfTeam = $derived((teamId: string) => statesByTeam[teamId] ?? []);
	const keyOfTeam = $derived((teamId: string) => teams.find((each) => each.id === teamId)?.key);
	const ambiguous = $derived(new Set(states.map((state) => state.teamId)).size > 1);
	const nameOfTeam = $derived(
		(teamId: string) => teams.find((each) => each.id === teamId)?.name ?? keyOfTeam(teamId)
	);
	const stateLabel = $derived((state: WorkflowState) => {
		const team = ambiguous ? nameOfTeam(state.teamId) : undefined;

		return team ? `${state.name} · ${team}` : state.name;
	});
	const columnName = $derived((column: (typeof columns)[number]) =>
		ambiguous && column.mark.kind === "state" ? stateLabel(column.mark.state) : column.name
	);
	const counts = $derived(tabCounts(preview?.totals ?? data.totals, states, backlog, arriving));
	const counted = $derived(tallyTotal(tallies));
	const total = $derived(counted === undefined ? flat.length : counted + arriving.length);

	const params = $derived.by(() => {
		const q = new URLSearchParams();

		if (applied.kind === "applied") q.set("view", applied.view.id);
		else if (applied.kind === "gone") q.set("view", applied.id);

		for (const [kind, value] of Object.entries(facets)) if (value) q.set(kind, value);

		for (const [key, value] of writeDisplay(display, layout, data.tab)) q.set(key, value);

		return q;
	});

	const linkWith = $derived((changes: Record<string, string | null>) =>
		linkTo(basePath, params, changes)
	);

	function switchLayout(event: MouseEvent, layout: "board" | null) {
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;

		event.preventDefault();
		present({ layout });
	}

	const cleared = $derived(clearedLink(pickableFacets, linkWith));

	const returnTo = $derived(linkWith({}));
	const issueHref = $derived((reference: string) =>
		withReturn(at(`/issues/${reference}`), returnTo)
	);

	$effect(() => {
		if (current || preview) return;

		handOver(returnTo, { kind: "issues", basePath, listing: { ...data, display, layout } });
	});

	$effect(() => {
		if (current) return;

		rememberOrder(
			returnTo,
			flat.filter((issue) => !draftIDs.has(issue.id)).map((issue) => issue.reference)
		);
	});

	const catalogue = $derived<FacetCatalogue>({
		state: states.map((state) => ({ value: state.id, label: stateLabel(state) })),
		assignee: [
			...people.map((member) => ({
				value: member.accountId,
				label: member.displayName ?? "Someone",
			})),
			unassignedEntry(),
		],
		priority: priorities.map((entry) => ({ value: entry.value, label: entry.label })),
		label: labels.map((label) => ({ value: label.id, label: label.name, color: label.color })),
		project: (data.projects ?? []).map((project) => ({ value: project.id, label: project.name })),
		cycle: teamCycles.map((cycle) => ({ value: cycle.id, label: cycle.name })),
		due: dueEntries(),
	});

	function announce(message: string, undo: () => Promise<void>, href: string) {
		return showSuccess(message, { href, onaction: () => void undo() });
	}

	function refusedLine(outcome: Outcome<unknown>): string {
		return outcome.kind === "refused"
			? issueFailureMessage(readIssueFailure(outcome.problem))
			: unknownLine;
	}

	function catchUp() {
		if (realtime?.connected) realtime.refetch(keys.issues(data.workspace.id));
		else void invalidate(keys.issues(data.workspace.id));
	}

	async function patch(
		issue: Issue,
		body: IssueChange,
		regroups = true
	): Promise<Outcome<unknown>> {
		const outcome = await attempt<unknown>({
			run: () =>
				api.PATCH("/workspaces/{workspaceId}/issues/{issueId}", {
					params: { path: { workspaceId: data.workspace.id, issueId: issue.id } },
					body: { expectedVersion: expectedVersion(issue), ...body },
				}),
		});

		if (outcome.kind === "done") {
			remember(outcome.value);
			pages = withAnswer(pages, outcome.value);
		} else {
			showFailure(refusedLine(outcome), { href: at(`/issues/${issue.reference}`) });
		}

		if (regroups || outcome.kind !== "done") catchUp();

		return outcome;
	}

	function asLoaded(issue: Issue): Issue {
		return flat.find((candidate) => candidate.id === issue.id) ?? issue;
	}

	async function edit(issue: Issue, body: IssueChange, fields: Partial<Issue>): Promise<boolean> {
		withdrawUndo([issue.id], Object.keys(fields));

		const id = edits.begin({ issueId: issue.id, fields });
		const outcome = await turns.take(issue.id, () => patch(asLoaded(issue), body));

		if (outcome.kind === "done") edits.settle(id, base);
		else edits.drop(id);

		return outcome.kind === "done";
	}

	async function change(
		issue: Issue,
		body: IssueChange,
		previous: IssueChange,
		message: string,
		optimistic: Partial<Issue>
	) {
		const before = Object.fromEntries(
			Object.keys(optimistic).map((field) => [field, issue[field as keyof Issue]])
		) as Partial<Issue>;

		if (!(await edit(issue, body, optimistic))) return;

		offerUndo(
			issue.id,
			Object.keys(optimistic),
			announce(
				message,
				async () => {
					if (await edit(issue, previous, before)) showSuccess(`Put ${issue.reference} back`);
				},
				at(`/issues/${issue.reference}`)
			)
		);
	}

	async function setState(issue: Issue, stateId: string) {
		if (issue.state.id === stateId) return;

		const target = states.find((state) => state.id === stateId);

		await change(
			issue,
			{ stateId },
			{ stateId: issue.state.id },
			`Moved ${issue.reference} to ${target?.name ?? "another status"}`,
			target ? { state: target } : {}
		);
	}

	async function setPriority(issue: Issue, priority: IssuePriority) {
		if (issue.priority === priority) return;

		await change(
			issue,
			{ priority },
			{ priority: issue.priority },
			`Set ${issue.reference} to ${priorityLabel(priority).toLowerCase()}`,
			{ priority }
		);
	}

	async function setAssignee(issue: Issue, accountId: string, name: string) {
		if ((issue.assigneeAccountId ?? "") === accountId) return;

		const held = issue.assigneeAccountId;

		await change(
			issue,
			accountId === "" ? { clear: ["assignee"] } : { assigneeId: accountId },
			held ? { assigneeId: held } : { clear: ["assignee"] },
			accountId === ""
				? `Unassigned ${issue.reference}`
				: `Assigned ${issue.reference} to ${name}`,
			{ assigneeAccountId: accountId || undefined, assigneeName: name || undefined }
		);
	}

	async function changeLabels(issue: Issue, labelIds: string[], picked: Label) {
		const adding = labelIds.includes(picked.id);
		const known = [picked, ...labels];

		const changed = await setLabels(
			issue,
			labelIds.flatMap((id) => known.find((label) => label.id === id) ?? [])
		);

		if (!changed) return;

		announce(
			adding
				? `Added ${picked.name} to ${issue.reference}`
				: `Removed ${picked.name} from ${issue.reference}`,
			async () => {
				const others = asLoaded(issue).labels.filter((label) => label.id !== picked.id);

				if (await setLabels(issue, adding ? others : [...others, picked])) showSuccess(`Put ${issue.reference} back`);
			},
			at(`/issues/${issue.reference}`)
		);
	}

	async function setLabels(issue: Issue, wanted: IssueLabel[]): Promise<boolean> {
		const id = edits.begin({ issueId: issue.id, fields: { labels: wanted } });

		const outcome = await setIssueLabels({
			workspaceId: data.workspace.id,
			issue: asLoaded(issue),
			labelIds: wanted.map((label) => label.id),
		});

		if (outcome.kind === "changed") {
			edits.settle(id, base);
			pages = withAnswer(pages, outcome.issue);
			catchUp();

			return true;
		}

		edits.drop(id);

		if (outcome.kind !== "superseded") {
			showFailure(
				outcome.kind === "refused"
					? issueFailureMessage(readIssueFailure(outcome.problem))
					: unknownLine,
				{ href: at(`/issues/${issue.reference}`) }
			);
			catchUp();
		}

		return false;
	}

	async function loadColumn(column: IssueColumn) {
		if (column.load.kind === "complete" || column.load.kind === "loading") return;

		const from = signature;

		pages = withLoading(pages, from, column.key);

		const next = column.load.cursor ? await readColumn(column.key, column.load.cursor) : null;

		pages = next
			? withPage(pages, from, column.key, next.rows, next.nextCursor)
			: withFailure(pages, from, column.key);
	}

	function onDragStart(event: DragEvent, id: string) {
		dragging = id;
		event.dataTransfer?.setData("text/plain", id);
		if (event.dataTransfer) event.dataTransfer.effectAllowed = "move";
	}

	function onDragEnd() {
		dragging = null;
		dropTarget = null;
	}

	let dragScroller = $state<HTMLElement>();
	let gliding = 0;

	function touchMove(x: number, y: number) {
		const zone = document.elementFromPoint(x, y)?.closest<HTMLElement>("[data-drop-key]");
		const key = zone?.dataset.dropKey;

		dropTarget = zone && key && dragging ? { key, index: insertionIndex(zone, y) } : null;

		cancelAnimationFrame(gliding);

		const glide = () => {
			if (dragging && edgeScroll(dragScroller, x, y) > 0) gliding = requestAnimationFrame(glide);
		};

		glide();
	}

	function touchDrop() {
		const id = dragging;
		const target = dropTarget;

		cancelAnimationFrame(gliding);
		onDragEnd();

		if (id && target) void settleDrop(id, target);
	}

	function touchCancel() {
		cancelAnimationFrame(gliding);
		onDragEnd();
	}

	function touchHandlers(issue: Issue): TouchDragHandlers {
		return {
			start: () => {
				if (draftIDs.has(issue.id)) return false;

				dragging = issue.id;

				return true;
			},
			move: touchMove,
			drop: touchDrop,
			cancel: touchCancel,
		};
	}

	function landsIn(id: string | null, key: string): boolean {
		const issue = flat.find((candidate) => candidate.id === id);

		if (!issue) return false;
		if (display.grouping !== "state") return true;

		const target = states.find((state) => state.id === key);

		return !target || target.teamId === issue.teamId;
	}

	function onDragOver(event: DragEvent, key: string) {
		event.preventDefault();

		if (!dragging) {
			if (event.dataTransfer) event.dataTransfer.dropEffect = "none";

			return;
		}

		if (event.dataTransfer) event.dataTransfer.dropEffect = "move";

		dropTarget = {
			key,
			index: insertionIndex(event.currentTarget as Element, event.clientY),
		};
	}

	function onDragLeave(event: DragEvent, key: string) {
		const leaving = event.currentTarget as Element;

		if (leaving.contains(event.relatedTarget as Node)) return;
		if (dropTarget?.key === key) dropTarget = null;
	}

	async function onDrop(event: DragEvent, key: string) {
		event.preventDefault();

		const id = event.dataTransfer?.getData("text/plain") || dragging;
		const target = dropTarget ?? {
			key,
			index: insertionIndex(event.currentTarget as Element, event.clientY),
		};

		onDragEnd();
		await settleDrop(id, target);
	}

	async function settleDrop(id: string | null, target: DropTarget) {
		const issue = flat.find((candidate) => candidate.id === id);
		if (!issue) return;

		if (!landsIn(id, target.key)) {
			showFailure(
				`${issue.reference} belongs to ${nameOfTeam(issue.teamId) ?? "another team"}, which does not have this status. Nothing moved.`,
				{ href: at(`/issues/${issue.reference}`) }
			);

			return;
		}

		const into = columns.find((candidate) => candidate.key === target.key);
		const held = into?.issues ?? [];

		if (stayedPut(issue, held, target, display.grouping)) return;

		const placed = landing(issue, held, target, display.grouping, display.ordering, into?.name ?? "");

		if (!movedInto(placed.move)) return;

		const home = display.ordering === "manual" ? neighboursOf(issue) : {};

		withdrawUndo([issue.id], Object.keys(placed.pending.fields));

		const dropped = moves.begin(placed.pending);
		const outcome = await turns.take(issue.id, () =>
			patch(asLoaded(issue), placed.move as IssueChange, changedProperty(placed.move))
		);

		if (outcome.kind !== "done") {
			moves.drop(dropped);

			return;
		}

		moves.settle(dropped, base);

		if (!changedProperty(placed.move)) return;

		const toast = announce(
			[movedMessage(issue, target.key), ...carriedLines(issue, placed.move)]
				.filter(Boolean)
				.join(" · "),
			async () => {
				withdrawUndo([issue.id], Object.keys(placed.pending.fields));
				moves.drop(dropped);

				const undoing = edits.begin({ issueId: issue.id, fields: issue });
				const undone = await turns.take(issue.id, () =>
					patch(asLoaded(issue), { ...returning(issue, placed), ...home } as IssueChange)
				);

				if (undone.kind === "done") {
					edits.settle(undoing, base);
					showSuccess(`Put ${issue.reference} back`);

					return;
				}

				edits.drop(undoing);
				moves.settle(moves.begin(placed.pending), base);
			},
			at(`/issues/${issue.reference}`)
		);

		offerUndo(issue.id, Object.keys(placed.pending.fields), toast);
	}

	function neighboursOf(issue: Issue): Pick<IssueMove, "afterIssueId" | "beforeIssueId"> {
		const column = columns.find(({ issues }) => issues.some((each) => each.id === issue.id));
		const around = (column?.issues ?? []).filter((each) => !draftIDs.has(each.id));
		const place = around.findIndex((each) => each.id === issue.id);

		return { afterIssueId: around[place - 1]?.id, beforeIssueId: around[place + 1]?.id };
	}

	function carriedLines(issue: Issue, move: IssueMove): string[] {
		const lines: string[] = [];

		if (move.priority && display.grouping !== "priority" && move.priority !== issue.priority) {
			lines.push(`priority is now ${priorityLabel(move.priority).toLowerCase()}`);
		}

		if (move.dueOn && move.dueOn !== issue.dueOn) {
			lines.push(`due ${onCalendarDate(move.dueOn)}`);
		} else if (move.clear?.includes("dueOn") && issue.dueOn) {
			lines.push("due date cleared");
		}

		return lines;
	}

	function movedMessage(issue: Issue, key: string): string {
		if (keyOf(display.grouping, issue) === key) return issue.reference;

		const name = columns.find((column) => column.key === key)?.name ?? "another column";

		switch (display.grouping) {
			case "priority":
				return key === "none"
					? `Cleared the priority on ${issue.reference}`
					: `Set ${issue.reference} to ${priorityLabel(key as IssuePriority).toLowerCase()} priority`;
			case "assignee":
				return key ? `Assigned ${issue.reference} to ${name}` : `Unassigned ${issue.reference}`;
			case "project":
				return key
					? `Put ${issue.reference} in ${name}`
					: `Took ${issue.reference} out of its project`;
			default:
				return `Moved ${issue.reference} to ${name}`;
		}
	}

	function returning(issue: Issue, placed: ReturnType<typeof landing>): Record<string, unknown> {
		const back: Record<string, unknown> = {};
		const cleared: string[] = [];
		const touched = (field: string) =>
			placed.move.clear?.includes(field) ?? false;

		if (placed.move.stateId) back.stateId = issue.state.id;
		if (placed.move.priority) back.priority = issue.priority;

		if (placed.move.dueOn || touched("dueOn")) {
			if (issue.dueOn) back.dueOn = issue.dueOn;
			else cleared.push("dueOn");
		}

		if (placed.move.assigneeId || touched("assignee")) {
			if (issue.assigneeAccountId) back.assigneeId = issue.assigneeAccountId;
			else cleared.push("assignee");
		}

		if (placed.move.projectId || touched("project")) {
			if (issue.projectId) back.projectId = issue.projectId;
			else cleared.push("project");
		}

		if (cleared.length > 0) back.clear = cleared;

		return back;
	}

	let picking = $state.raw<{ issueId: string; property: RowEditable; anchor: HTMLElement } | null>(
		null
	);
	let pickerOpen = $state(false);

	const picked = $derived(picking && flat.find((issue) => issue.id === picking?.issueId));

	function pickFor(issueId: string, property: RowEditable, anchor: HTMLElement) {
		if (pickerOpen && picking?.anchor === anchor) {
			pickerOpen = false;

			return;
		}

		picking = { issueId, property, anchor };
		pickerOpen = true;
	}

	const firstRows = 80;
	const firstCards = 12;

	const budget = new RowBudget({
		first: untrack(() => (current ? Infinity : firstRows)),
		step: 50,
		total: () => flat.length,
		onlyHydrating: true,
	});

	const shownColumns = $derived.by(() => {
		if (budget.whole) return columns.map((column) => ({ column, issues: column.issues }));

		const admits = admitted(
			columns.map((column) => column.issues.length),
			budget.rows,
			layout === "board" && budget.rows === firstRows ? firstCards : Infinity
		);

		return columns.map((column, at) => ({ column, issues: column.issues.slice(0, admits[at]) }));
	});

	let saving = $state(false);
	let selected = $state.raw<ReadonlySet<string>>(new Set());
	let anchor = $state<string | null>(null);
	let applying = $state(false);
	let asked = $state.raw<{
		change: BulkChange;
		assigneeName?: string;
		issueIds: string[];
		shown: Map<string, number>;
	} | null>(
		null
	);
	let removing = $state.raw<{ status: "archived" | "pending_deletion"; count: number } | null>(null);
	let confirmingRemoval = $state(false);

	const stillWorkingLine =
		"The last change is still being applied. Try again when it finishes.";
	const mixedTeamsLine =
		"The selected issues are from different teams, which have different statuses. Select issues from one team.";

	type BulkChange = components["schemas"]["BulkChange"];

	const bulkWatch = new Watch<BulkActionResult>({
		read: (bulkActionId) =>
			api.GET("/workspaces/{workspaceId}/bulk-actions/{bulkActionId}", {
				params: { path: { workspaceId: data.workspace.id, bulkActionId } },
			}),
		settled: (result) => settled(result.status),
		identify: (result) => result.id,
	});

	let concluded = "";

	$effect(() => () => bulkWatch.stop());

	$effect(() => {
		const result = bulkWatch.value;

		if (!result || !settled(result.status) || concluded === result.id) return;

		concluded = result.id;

		void conclude();
	});
	let collapsed = $state(new SvelteSet<string>());
	let filterOpen = $state(false);
	let displayOpen = $state(false);
	let displayPane = $state<"root" | "grouping" | "ordering">("root");

	$effect(() => {
		if (!displayOpen) displayPane = "root";
	});

	const bulk = $derived(preview?.bulk ?? bulkWatch.value ?? null);
	const bulkBusy = $derived(
		applying || (bulkWatch.state.kind === "watching" && bulkWatch.value !== undefined && !settled(bulkWatch.value.status))
	);
	const orderedIDs = $derived(
		flat.filter((issue) => !draftIDs.has(issue.id)).map((issue) => issue.id)
	);

	const selectedTeams = $derived(
		new Set(flat.filter((issue) => selected.has(issue.id)).map((issue) => issue.teamId))
	);
	const sharedStates = $derived(
		selectedTeams.size === 1 ? statesOfTeam([...selectedTeams][0]) : []
	);
	const cycling = $derived(cyclingTeams(data.cycles ?? []));
	const selectedTeam = $derived(selectedTeams.size === 1 ? [...selectedTeams][0] : null);

	let selectionCycles = $state.raw<TeamCyclesRead | null>(null);

	const sharedCycles = $derived.by((): TeamCyclesRead | null => {
		if (!selectedTeam || !cycling.has(selectedTeam)) return null;

		return selectionCycles?.teamId === selectedTeam
			? selectionCycles
			: { kind: "loading", teamId: selectedTeam };
	});

	async function loadCycles(teamId: string) {
		if (selectionCycles?.teamId === teamId && selectionCycles.kind !== "failed") return;

		selectionCycles = { kind: "loading", teamId };

		const read = await api
			.GET("/workspaces/{workspaceId}/cycles", {
				params: { path: { workspaceId: data.workspace.id }, query: { teamId } },
			})
			.catch(() => undefined);

		if (selectionCycles?.teamId !== teamId) return;

		selectionCycles = read?.data
			? { kind: "ready", teamId, cycles: openCycles(read.data, teamId) }
			: { kind: "failed", teamId };
	}

	function toggle(id: string, extend = false) {
		if (extend && anchor) {
			selected = new Set([...selected, ...rangeBetween(orderedIDs, anchor, id)]);

			return;
		}

		selected = selected.has(id)
			? new Set([...selected].filter((held) => held !== id))
			: new Set([...selected, id]);
		anchor = id;
	}

	function clearSelection() {
		selected = new Set();
		anchor = null;
	}

	function dismissBulk() {
		if (asked) settleBulk(asked.shown);
		asked = null;
		bulkWatch.stop();
	}

	function settleBulk(shown: Map<string, number>, unchanged: string[] = []) {
		for (const [issueId, id] of shown) {
			if (unchanged.includes(issueId)) edits.drop(id);
			else edits.settle(id, base);
		}
	}

	$effect(() => {
		const visible = new Set(orderedIDs);

		const held = untrack(() => selected);
		const kept = [...held].filter((id) => visible.has(id));

		if (kept.length < held.size) selected = new Set(kept);
	});

	async function conclude() {
		const result = bulkWatch.value;
		const finished = new Set(asked?.issueIds ?? []);

		selected = new Set([...selected].filter((id) => !finished.has(id)));
		if (selected.size === 0) anchor = null;

		if (asked) settleBulk(asked.shown, result ? failures(result).map((failed) => failed.issueId) : []);
		catchUp();
		await markChanged(asked?.issueIds ?? []);
	}

	async function markChanged(issueIds: string[]) {
		await tick();

		for (const id of issueIds) {
			flash(document.querySelector(`[data-issue="${id}"]`));
		}
	}

	function applyBulk(change: BulkChange, assigneeName?: string) {
		return send(change, [...selected], assigneeName);
	}

	async function applyPicked(change: BulkChange, assigneeName?: string) {
		const failure = await applyBulk(change, assigneeName);

		if (failure) showFailure(failure);
	}

	async function retryFailed() {
		const result = bulk;

		if (!result || !asked) return;

		const again = failures(result).map((outcome) => outcome.issueId);

		const failure = await send(asked.change, again, asked.assigneeName);

		if (failure) showFailure(failure);
	}

	async function send(
		change: BulkChange,
		issueIds: string[],
		assigneeName?: string
	): Promise<string | null> {
		if (issueIds.length === 0) return null;
		if (bulkBusy) return stillWorkingLine;

		applying = true;
		dismissBulk();
		withdrawUndo(issueIds);

		const fields = bulkFields(change, states, assigneeName);
		const shown = new Map(
			fields ? issueIds.map((issueId) => [issueId, edits.begin({ issueId, fields })]) : []
		);

		concluded = "";

		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/issues/bulk", {
					params: { path: { workspaceId: data.workspace.id } },
					body: { change, issueIds },
				}),
		});

		applying = false;

		if (outcome.kind !== "done") {
			for (const id of shown.values()) edits.drop(id);

			return refusedLine(outcome);
		}

		asked = { change, assigneeName, issueIds, shown };

		bulkWatch.start(outcome.value.id, outcome.value);

		return null;
	}

	async function settle(outcome: CreationOutcome) {
		creations = settledWith(creations, outcome);

		if (outcome.kind === "refused") {
			answerRefusal(outcome, (input) => raising.raise(input));

			return;
		}

		announceCreated(outcome.issue, at(`/issues/${outcome.issue.reference}`), page.url.origin);

		catchUp();
	}

	function seedFor(key: string): NewIssuePrefill {
		switch (display.grouping) {
			case "state":
				return { stateId: key, teamId: states.find((state) => state.id === key)?.teamId };
			case "priority":
				return { priority: key as IssuePriority };
			case "assignee":
				return key ? { assigneeId: key } : {};
			case "project":
				return key ? { projectId: key } : {};
			default:
				return {};
		}
	}

	const shortcuts = useShortcuts();
	const raising = useNewIssue();

	let bulkBar = $state.raw<{ pick: (what: BulkPicker) => void } | undefined>(undefined);

	const cursor = listCursor(() => ({
		rows: flat,
		referenceOf: (issue) => issue.reference,
		hrefOf: (issue) => (draftIDs.has(issue.id) ? "" : issueHref(issue.reference)),
		open: (issue) => {
			if (!draftIDs.has(issue.id)) void goto(issueHref(issue.reference));
		},
		left: () => step(-1),
		right: () => step(1),
	}));

	$effect(() => {
		if (!current || !dragScroller) return;
		const active = flat.findIndex((entry) => entry.reference === current);
		if (active < 0) return;
		cursor.to(active);
		const selectedRow = dragScroller.querySelector<HTMLElement>(`[data-issue="${flat[active].id}"]`);
		selectedRow?.scrollIntoView({ block: "nearest", inline: "nearest" });
	});

	registerCommandTargets("selection", () => ({
		issues: flat
			.filter((issue) =>
				selected.size > 0 ? selected.has(issue.id) : !current && issue === cursor.row && !draftIDs.has(issue.id)
			)
			.map((issue) => ({
				id: issue.id,
				reference: issue.reference,
				title: issue.title,
				teamId: issue.teamId,
			})),
		show: (change, issueIds) => {
			const fields = bulkFields(change, states, nameOfPerson(change.assigneeId));

			withdrawUndo(issueIds);

			if (!fields) return null;

			const shown = new Map(
				issueIds.map((issueId) => [issueId, edits.begin({ issueId, fields })])
			);

			return {
				settle: (unchanged) => settleBulk(shown, unchanged),
				drop: () => shown.forEach((id) => edits.drop(id)),
			};
		},
	}));

	registerNewIssue(() => ({
		seed: {
			teamId: team?.id ?? "",
			...(chosenProject ? { projectId: chosenProject.id } : {}),
		},
		onraising: (key, draft) => {
			creations = withDraft(creations, key, draft);

			return true;
		},
		onsettled: settle,
	}));

	bindShortcuts({
		"select-toggle": () => {
			const issue = cursor.row;

			if (issue && !draftIDs.has(issue.id)) toggle(issue.id);
		},
		"issue-filter": () => (filterOpen = true),
		"issue-list": () => present({ layout: null }),
		"issue-board": () => present({ layout: "board" }),
		"status-set": (binding) => void pickStatus(statusIndexOf(binding)),
	});

	async function pickStatus(nth: number) {
		if (selected.size > 0) {
			if (selectedTeams.size > 1) {
				showFailure(mixedTeamsLine);

				return;
			}

			const shared = sharedStates[nth];

			if (shared) await applyPicked({ stateId: shared.id });

			return;
		}

		const issue = cursor.row;

		if (!issue || draftIDs.has(issue.id)) return;

		const state = statesOfTeam(issue.teamId)[nth];

		if (state) await setState(issue, state.id);
	}

	function step(by: number): boolean {
		const here = columns.findIndex((column) => {
			const start = offsets.get(column.key) ?? 0;

			return cursor.at >= start && cursor.at < start + column.issues.length;
		});
		const row = here < 0 ? 0 : cursor.at - (offsets.get(columns[here].key) ?? 0);

		for (let next = (here < 0 ? 0 : here) + by; next >= 0 && next < columns.length; next += by) {
			const landing = columns[next];

			if (landing.issues.length === 0) continue;

			cursor.to((offsets.get(landing.key) ?? 0) + Math.min(row, landing.issues.length - 1));

			return true;
		}

		return false;
	}

	$effect(() => {
		if (layout !== "board" || cursor.row === undefined) return;

		const released = [
			shortcuts.register("cursor-left", () => step(-1)),
			shortcuts.register("cursor-right", () => step(1)),
		];

		return () => released.forEach((release) => release());
	});

	$effect(() => {
		if (selected.size === 0) return;

		const released = [
			shortcuts.register("select-clear", clearSelection),
			shortcuts.register("bulk-status", () => bulkBar?.pick("state")),
			shortcuts.register("bulk-assignee", () => bulkBar?.pick("assignee")),
			shortcuts.register("bulk-priority", () => bulkBar?.pick("more")),
		];

		return () => released.forEach((release) => release());
	});

	$effect(() => {
		if (selected.size > 0) {
			if (sharedCycles === null) return;

			return shortcuts.register("bulk-cycle", () => bulkBar?.pick("cycle"));
		}

		const issue = cursor.row;

		if (!issue || draftIDs.has(issue.id) || !cycling.has(issue.teamId)) return;

		return shortcuts.register("bulk-cycle", () => void pickCycleFor(issue.id));
	});

	async function pickCycleFor(id: string) {
		toggle(id);
		await tick();
		bulkBar?.pick("cycle");
	}

	const filtered = $derived(facetCount(facets) > 0);
	const savable = $derived(
		filtered || layout === "board" || !atDefaults(display, surfaceDefaults.issues)
	);
</script>


{#snippet dropGap(key: string, index: number)}
	{#if dropTarget?.key === key && dropTarget.index === index && landsIn(dragging, key)}
		<div
			aria-hidden="true"
			class="pointer-events-none relative z-1 h-1 rounded-full bg-primary animate-mark {layout ===
			'board'
				? '-my-1.5'
				: '-my-0.5'}"
		></div>
	{/if}
{/snippet}

{#snippet columnMark(column: (typeof columns)[number])}
	{#if column.mark.kind === "state"}
		<StatusIcon category={column.mark.state.category} name={column.mark.state.name} />
	{:else if column.mark.kind === "priority"}
		<PriorityIcon priority={column.mark.priority} />
	{:else if column.mark.kind === "assignee"}
		{#if column.mark.name}
			<PersonAvatar
				accountId={column.mark.accountId}
				name={column.mark.name}
				size="xs"
				title={column.mark.name}
			/>
		{:else}
			<UnassignedAvatar />
		{/if}
	{:else if column.mark.kind === "project"}
		<Folder class="size-icon-row text-muted-foreground" aria-hidden="true" />
	{:else if column.mark.kind === "unknown"}
		<CircleHelp class="size-icon-row text-muted-foreground" aria-hidden="true" />
	{:else}
		<Layers class="size-icon-row text-muted-foreground" aria-hidden="true" />
	{/if}
{/snippet}

<RepeatedIconSource {...blankLabels} />

<div
	class="issue-register @container/register relative flex min-h-0 min-w-0 flex-1 flex-col"
	style="--reference-width: {referenceWidth}ch"
>
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<div class="flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
				<Chisel name="list"
					class="hidden size-icon-toolbar shrink-0 text-muted-foreground sm:block"
					aria-hidden="true"
				/>
				<Heading as="h1" class="whitespace-nowrap">Issues</Heading>

				{#if applied.kind === "applied"}
					<span class="flex min-w-0 shrink items-center gap-1.5">
						<span class="truncate text-md text-ink-900">{applied.view.name}</span>
						<span class="hidden shrink-0 caption text-ink-600 @[640px]/register:inline">
							{scopeOf(applied.view)}
						</span>
						<Button
							href={applied.view.editable ? `${viewsPath(slug)}?edit=${applied.view.id}` : viewsPath(slug)}
							variant="ghost"
							size="icon-sm"
							aria-label={applied.view.editable ? "Edit view" : "Manage views"}
						>
							<Chisel name={applied.view.editable ? "edit" : "more"} />
						</Button>
					</span>
				{:else if team}
					<TeamKey key={team.key} />
				{/if}

				{#if source}
					<Metadata size="label" format="number">{total}</Metadata>
				{/if}

				{#if openCycle && progress}
					<span class="hidden shrink-0 items-center gap-2 whitespace-nowrap @[900px]/register:inline-flex">
						<Metadata format="number">
							{cycleWindow(openCycle.startsOn, openCycle.endsOn)}
						</Metadata>
						<ProgressBar {progress} />
					</span>
				{/if}
			</div>

			<div class="flex flex-none items-center gap-1 sm:gap-2">
				<div class="inline-flex shrink-0 gap-0.5 rounded-md border border-line-default bg-sidebar p-0.5">
					<Button
						href={linkWith({ layout: null })}
						data-sveltekit-preload-data={false}
						onclick={(event: MouseEvent) => switchLayout(event, null)}
						variant="segment"
						size="icon-sm"
						aria-label="List view"
						title="List view"
						aria-current={layout === "list" ? "true" : undefined}
					>
						<Chisel name="list" class="size-icon-toolbar" aria-hidden="true" />
					</Button>
					<Button
						href={linkWith({ layout: "board" })}
						data-sveltekit-preload-data={false}
						onclick={(event: MouseEvent) => switchLayout(event, "board")}
						variant="segment"
						size="icon-sm"
						aria-label="Board view"
						title="Board view"
						aria-current={layout === "board" ? "true" : undefined}
					>
						<Chisel name="board" class="size-icon-toolbar" aria-hidden="true" />
					</Button>
				</div>
			<div class="flex shrink-0 items-center gap-1">
				<DisplayMenu
					display={chosenDisplay}
					onpresent={present}
					defaults={surfaceDefaults.issues}
					perTeam={ambiguous}
					groupings={boardGroupings}
					orderings={surfaceOrderings.issues}
					{linkWith}
				/>
			</div>
				<CreateAction
					class="hidden sm:inline-flex @max-[435px]/register:hidden"
					disabled={teams.length === 0}
					onclick={() => raising.raise()}
				>New issue</CreateAction>
				<Button size="icon" class="hidden sm:@max-[435px]/register:inline-flex" aria-label="New issue" disabled={teams.length === 0} onclick={() => raising.raise()}>
					<Chisel name="add" />
				</Button>
			</div>
		</PageBar>

		<ConsoleBar label="Filters and display">
			{#if source}
				<div
					role="tablist"
					class="flex shrink-0 items-center gap-3 @[440px]/register:gap-4"
					aria-label="Which issues"
				>
					{#each issueTabs as tab (tab)}
						<a
							href={linkWith({ tab })}
							role="tab"
							aria-selected={chosenTab === tab}
							data-active={chosenTab === tab}
							class="relative inline-flex h-11 items-center gap-1.5 text-sm font-medium whitespace-nowrap text-muted-foreground motion-control after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:bg-transparent after:motion-control hover:text-ink-900 hover:after:bg-line-strong data-[active=true]:text-ink-900 data-[active=true]:after:bg-thread"
						>
							{tabLabels[tab]}
							{#if counts}
								<Metadata size="micro" format="number">
									{counts[tab]}
								</Metadata>
							{/if}
						</a>
					{/each}
				</div>
			{/if}
			<div class="flex-1"></div>
			<FilterBar
				{facets}
				offered={pickableFacets}
				{catalogue}
				{linkWith}
				bind:open={filterOpen}
			/>

			{#if applied.kind === "applied"}
				{#each applied.references as reference (reference.field + reference.value)}
					<span
						data-missing={reference.state !== "resolved"}
						class="shrink-0 rounded-sm border border-line-inverse bg-card px-1.5 py-0.5 text-sm whitespace-nowrap text-foreground data-[missing=true]:border-warning data-[missing=true]:text-warning"
					>
						{referenceLabel(reference)}
					</span>
				{/each}
				<Button href={linkWith({ view: null })} variant="ghost" size="sm">Clear view</Button>
			{:else}
				<Button
					variant="ghost"
					class={savable ? "shrink-0" : "hidden shrink-0 @[720px]/register:inline-flex"}
					disabled={!savable}
					title={savable
						? undefined
						: "Filter or change the display first; this is already the default view"}
					onclick={() => (saving = true)}
				>
					<Chisel name="save" />
					<span class="@max-[720px]/register:sr-only">Save as view</span>
				</Button>
			{/if}

		</ConsoleBar>
	</div>

	<div
		aria-busy={arrivingAt !== null}
		class="relative flex min-h-0 flex-1 flex-col motion-stale"
	>
		{#if saving}
			<div class="floating-panel absolute inset-x-3 top-2 z-10 mx-auto max-w-140 p-4">
				<SaveViewForm
					workspaceId={data.workspace.id}
					query={data.query}
					hrefOf={(viewId) => at(`/issues?view=${viewId}`)}
					onclose={() => (saving = false)}
				/>
			</div>
		{/if}

		{#if applied.kind === "gone"}
			<div class="px-4 pt-3">
				<Notice variant="default" title="This view is unavailable">
					It may have been deleted or is no longer shared with you.
					<Button href={linkWith({ view: null })} variant="link" size="inline">Show all issues</Button>
				</Notice>
			</div>
		{/if}

		{#if broken.length > 0}
			<div class="px-4 pt-3">
				<Notice variant="default" title="A filter is no longer available">
					Some filter values were removed. This view may show fewer issues.
					<Button href={viewsPath(slug)} variant="link" size="inline">Manage views</Button>
				</Notice>
			</div>
		{/if}

		{#if board.kind === "unavailable"}
			<Empty.Root variant="inline">
				<Empty.Title>Couldn’t load issues</Empty.Title>
				<Retry />
			</Empty.Root>
		{:else if board.kind === "no_teams"}
			<Empty.Root variant="inline">
				<Empty.Title>No teams yet</Empty.Title>
				<SupportingText size="body" class="max-w-75">
					Create a team to start tracking issues.
				</SupportingText>
				<Button href={at("/settings/teams")} variant="secondary" size="sm">Create a team</Button>
			</Empty.Root>
		{:else if board.kind === "empty" && filtered}
			<Empty.Root variant="inline">
				<p class="caption text-ink-600">
					No issues match these filters
				</p>
				<Button href={cleared} variant="secondary" size="sm">Clear filters</Button>
			</Empty.Root>
		{:else if board.kind === "empty"}
			<Empty.Root variant="inline">
				<p class="text-md font-medium tracking-snug text-ink-900">
					{data.tab === "backlog"
						? `Nothing in ${board.team}'s backlog`
						: data.tab === "active"
							? `Nothing active in ${board.team}`
							: `Nothing in ${board.team}`}
				</p>
				<SupportingText size="body" class="max-w-75">
					{#if applied.kind === "applied"}
						No issues from teams you can access match this view.
					{:else if counts && counts.all > 0}
						{data.tab === "backlog"
							? "All issues are in progress or finished."
							: "Nothing is in progress or waiting to start."}
						{#if data.tab === "backlog" && counts.active > 0}
							<Button
								href={linkWith({ tab: "active" })}
								variant="link"
								size="inline"
								class="mt-1 block"
							>
								See the {counts.active} active {counts.active === 1 ? "issue" : "issues"}
							</Button>
						{/if}
					{:else}
						New issues start in the team’s default status.
					{/if}
				</SupportingText>
				<CreateAction disabled={teams.length === 0} onclick={() => raising.raise()}>New issue</CreateAction>
			</Empty.Root>
		{:else if layout === "list"}
			<div bind:this={dragScroller} class="flex-1 overflow-auto motion-reveal px-1.5">
				{#each shownColumns as { column, issues } (column.key)}
					{@const shut = collapsed.has(column.key)}
					<section
						aria-label={columnName(column)}
						ondragover={(event) => onDragOver(event, column.key)}
						ondragleave={(event) => onDragLeave(event, column.key)}
						ondrop={(event) => void onDrop(event, column.key)}
						data-drop-key={column.key}
						data-dropping={dropTarget?.key === column.key && landsIn(dragging, column.key)}
						class="data-[dropping=true]:bg-accent"
					>
						<div
							class="sticky top-0 z-2 flex h-9 items-center gap-2 bg-card pr-2"
						>
							<Button
								variant="ghost"
								size="sm"
								aria-expanded={!shut}
								onclick={() =>
									shut ? collapsed.delete(column.key) : collapsed.add(column.key)}
							>
								<ChevronDown
									class="size-3.25 text-muted-foreground motion-control {shut
										? '-rotate-90'
										: ''}"
									aria-hidden="true"
								/>
								{@render columnMark(column)}
								<span
									class="caption text-ink-600"
								>
									{columnName(column)}
								</span>
								<Metadata size="micro" format="number">
									{column.total}
								</Metadata>
							</Button>
							<span class="h-px flex-1 bg-line-default" aria-hidden="true"></span>
							<Button
								variant="ghost"
								size="icon-xs"
								aria-label="New issue in {columnName(column)}"
								disabled={teams.length === 0}
								onclick={() => raising.raise(seedFor(column.key))}
							>
								<Chisel name="add" />
							</Button>
						</div>
						{#if !shut}
							<div role="list">
								{#each issues as issue, index (issue.id)}
									{@render dropGap(column.key, index)}
									<IssueRow
										{issue}
										href={issueHref(issue.reference)}
										now={data.now}
										timezone={data.workspace.timezone}
										shown={display.shown}
										cursor={current ? current === issue.reference : cursor.holds(issue)}
										onarrive={() => cursor.to(flat.indexOf(issue))}
										selected={selected.has(issue.id)}
										pending={draftIDs.has(issue.id)}
										onselect={(extend) => toggle(issue.id, extend)}
										onedit={(property, anchor) => pickFor(issue.id, property, anchor)}
										draggable
										dragging={dragging === issue.id}
										ondragstart={(event) => onDragStart(event, issue.id)}
										touchdrag={touchHandlers(issue)}
										ondragend={onDragEnd}
									/>
								{/each}
								{@render dropGap(column.key, column.issues.length)}
							</div>
							<ColumnMore
								load={column.load}
								name={column.name}
								layout="list"
								onload={() => void loadColumn(column)}
							/>
						{/if}
					</section>
				{/each}
			</div>
		{:else}
			<div bind:this={dragScroller} class="flex-1 overflow-auto motion-reveal bg-card p-2">
				<div class="flex min-h-full items-stretch gap-2">
					{#each shownColumns as { column, issues } (column.key)}
						<div
							role="group"
							aria-label={columnName(column)}
							ondragover={(event) => onDragOver(event, column.key)}
							ondragleave={(event) => onDragLeave(event, column.key)}
							ondrop={(event) => void onDrop(event, column.key)}
							data-drop-key={column.key}
							data-dropping={dropTarget?.key === column.key && landsIn(dragging, column.key)}
							data-empty={column.issues.length === 0}
							class="group/column flex w-64 flex-none flex-col max-sm:only:w-full sm:w-70 gap-2 rounded-lg border border-transparent bg-paper-3 p-1.5 data-[empty=true]:bg-paper-3/45 motion-control data-[dropping=true]:border-dashed data-[dropping=true]:border-ink-400 data-[dropping=true]:bg-accent"
						>
							<div class="flex h-7 items-center gap-2 px-1">
								{@render columnMark(column)}
								<span
									class="caption text-ink-600"
								>
									{columnName(column)}
								</span>
								<Metadata size="micro" format="number">
									{column.total}
								</Metadata>
								<span class="h-px flex-1 bg-line-default" aria-hidden="true"></span>
								<Button
									variant="ghost"
									size="icon-xs"
									aria-label="New issue in {columnName(column)}"
									disabled={teams.length === 0}
									onclick={() => raising.raise(seedFor(column.key))}
								>
									<Chisel name="add" />
								</Button>
							</div>

							<div role="list" class="flex flex-col gap-2 has-[[data-issue]]:py-1">
								{#each issues as issue, index (issue.id)}
									{@render dropGap(column.key, index)}
									<IssueCard
										{issue}
										selecting={selected.size > 0}
										cursor={current ? current === issue.reference : cursor.holds(issue)}
										onarrive={() => cursor.to(flat.indexOf(issue))}
										href={issueHref(issue.reference)}
										now={data.now}
										timezone={data.workspace.timezone}
										shown={display.shown}
										selected={selected.has(issue.id)}
										pending={draftIDs.has(issue.id)}
										onselect={(extend) => toggle(issue.id, extend)}
										onedit={(property, anchor) => pickFor(issue.id, property, anchor)}
										draggable
										dragging={dragging === issue.id}
										ondragstart={(event) => onDragStart(event, issue.id)}
										touchdrag={touchHandlers(issue)}
										ondragend={onDragEnd}
									/>
								{/each}
								{@render dropGap(column.key, column.issues.length)}
							</div>

							{#if column.issues.length === 0 && column.load.kind === "complete"}
								<p
									class="border-t border-dashed border-line-default px-0.5 py-3 caption text-ink-600"
								>
									No issues
								</p>
							{/if}

							<ColumnMore
								load={column.load}
								name={column.name}
								layout="board"
								onload={() => void loadColumn(column)}
							/>

							<Button
								variant="board"
								size="default"
								disabled={teams.length === 0}
								onclick={() => raising.raise(seedFor(column.key))}
								class="w-full justify-start"
							>
								<Chisel name="add" class="size-3.5" aria-hidden="true" />
								New issue
							</Button>
						</div>
					{/each}
				</div>
			</div>
		{/if}
	</div>

	{#if bulk}
		<div class="flex-none border-t border-line-default px-4 py-2">
			<BulkResult
				result={bulk}
				unreadable={bulkWatch.state.kind === "unreadable"}
				working={bulkBusy}
				onretry={() => bulkWatch.retry()}
				onretryfailed={retryFailed}
				ondismiss={dismissBulk}
			/>
		</div>
	{/if}

	{#if selected.size > 0}
		<BulkBar
			bind:this={bulkBar}
			workspaceId={data.workspace.id}
			count={selected.size}
			states={sharedStates}
			members={people}
			cycles={sharedCycles}
			working={bulkBusy}
			onpriority={(priority) => applyPicked({ priority })}
			onstate={(stateId) => applyPicked({ stateId })}
			onreloadcycles={() => selectedTeam && loadCycles(selectedTeam)}
			oncycle={(cycleId) => applyPicked(cycleId === "" ? { clearCycle: true } : { cycleId })}
			onassignee={(accountId, name) =>
				applyPicked(accountId === "" ? { clearAssignee: true } : { assigneeId: accountId }, name)}
			onstatus={(status) => {
				removing = { status, count: selected.size };
				confirmingRemoval = true;
			}}
			onclear={clearSelection}
		/>
	{:else}
		<ShortcutBar
			ids={current ? [] : [
				...(flat.length > 0
					? ([
							"cursor-down",
							...(layout === "board" ? (["cursor-left", "cursor-right"] as const) : []),
							"cursor-open",
							"issue-preview",
							"status-set",
							"select-toggle",
							...(cycling.size > 0 ? (["bulk-cycle"] as const) : []),
						] as const)
					: []),
				"issue-filter",
				"issue-new",
				"help",
			]}
		>
			{#snippet lead()}
				{#if board.kind !== "unavailable"}
					<Metadata format="number">
						{total}
						{total === 1 ? "issue" : "issues"}
					</Metadata>
				{/if}
			{/snippet}
		</ShortcutBar>
	{/if}
</div>

{#if picking && picked}
	{#key picking}
		<RowPicker
			property={picking.property}
			anchor={picking.anchor}
			issue={picked}
			workspaceId={data.workspace.id}
			states={statesOfTeam(picked.teamId)}
			{people}
			{labels}
			bind:open={pickerOpen}
			onpriority={(priority) => setPriority(picked, priority)}
			onstate={(stateId) => setState(picked, stateId)}
			onassignee={(accountId, name) => setAssignee(picked, accountId, name)}
			onlabels={(labelIds, label) => changeLabels(picked, labelIds, label)}
		/>
	{/key}
{/if}

{#if !current && cursor.row && !draftIDs.has(cursor.row.id)}
	<IssuePreview
		issue={cursor.row}
		assignee={cursor.row.assigneeName}
		href={issueHref(cursor.row.reference)}
		selecting={selected.size > 0}
		index={cursor.at}
		total={flat.length}
		onstep={(delta) => cursor.move(delta)}
	/>
{/if}

{#if removing}
	<ConfirmDialog
		bind:open={confirmingRemoval}
		title="{removing.status === 'archived' ? 'Archive' : 'Delete'} {removing.count} {removing.count === 1
			? 'issue'
			: 'issues'}?"
		description={removing.status === "archived"
			? "They leave every list. Each one can be brought back from its own page."
			: "They leave every list and are removed for good after 30 days."}
		action={removing.status === "archived" ? "Archive" : "Delete"}
		onconfirm={async () => {
			return removing && applyBulk({ status: removing.status });
		}}
	/>
{/if}
