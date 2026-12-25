<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import { untrack } from "svelte";
	import { referenceColumns } from "#lib/components/norn/work-row.js";
	import ScopeBar from "#lib/projects/scope-bar.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import CreateAction from "#lib/components/norn/create-action.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { keys } from "#lib/api/keys.js";
	import { page } from "$app/state";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import Info from "@lucide/svelte/icons/info";
	import Layers from "@lucide/svelte/icons/layers";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import * as RadioGroup from "#lib/components/ui/radio-group/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import IssueRow from "#lib/components/norn/issue-row.svelte";
	import ProgressBar from "#lib/components/norn/progress-bar.svelte";
	import BurndownChart from "#lib/components/norn/burndown-chart.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import { defaults, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import { api } from "#lib/api/index.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import { bindShortcuts, holdShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { nthState, statusIndexOf } from "#lib/issues/set-status.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { registerNewIssue, useNewIssue } from "#lib/issues/new-issue.svelte.js";
	import { memberName } from "#lib/workspace/members.js";
	import { membersOf, rosterFor } from "#lib/team/members.js";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import {
		burndownSeries,
		issueAsRecorded,
		scopeAddedWithin,
		categoryOf,
		cycleCounts,
		cycleFailureMessage,
		cycleGroups,
		cyclePath,
		cycleResults,
		cycleRisks,
		cycleStanding,
		risksBecause,
		destinationLabels,
		readCycleFailure,
		rolloverLabels,
		scopeChangesOf,
		standingLabels,
		stateNameOf,
		teamCyclesPath,
		unfinishedIssues,
		type CycleDetail,
		type CycleFailure,
		type CycleRiskKind,
		type CycleRollover,
	} from "#lib/cycles/cycles.js";
	import { closeCycleSchema } from "#lib/cycles/close-schema.js";
	import { calendarDate, cycleWindow, daysBetween, onCalendarDate, onDate } from "#lib/time.js";
	import { teamSettingsPath } from "#lib/team/teams.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { cyclePreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import { attempt, outcomeLine } from "#lib/api/attempt.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import { Turns } from "#lib/api/turns.js";
	import { applyChange } from "#lib/command/apply.js";
	import IssuePicker from "#lib/issues/issue-picker.svelte";
	import type { IssueCandidate } from "#lib/issues/issues.js";
	import { StatusMoves } from "#lib/issues/status-moves.svelte.js";
	import { useRealtime } from "#lib/realtime/connection.svelte.js";

	let { data }: PageProps = $props();

	const slug = $derived(data.workspace.slug);
	const zone = $derived(data.workspace.timezone);
	const preview = $derived(
		import.meta.env.DEV ? cyclePreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);
	const now = $derived(preview?.now ?? data.now);
	const today = $derived(calendarDate(now, zone));
	const base = $derived(preview?.detail ?? data.detail);
	const realtime = useRealtime();
	const owners = new Tentative<string>();
	const moves = new StatusMoves(() => ({
		workspaceId: data.workspace.id,
		loaded: base,
		hrefOf: (issue) => workspacePath(slug, `/issues/${issue.reference}`),
		catchUp,
	}));
	const detail = $derived.by((): CycleDetail => {
		if (base.kind !== "ready") return base;

		const owner = owners.over(base).at(-1);

		return {
			...base,
			cycle: owner === undefined ? base.cycle : { ...base.cycle, ownerAccountId: owner || undefined },
			report: { ...base.report, issues: moves.over(base.report.issues) },
		};
	});
	const progress = $derived(preview?.progress ?? data.progress);
	const states = $derived(preview?.states ?? data.states);
	const teamRoster = $derived(rosterFor(preview?.teamMembers ?? data.teamMembers));
	const roster = $derived(membersOf(teamRoster));
	const names = $derived(
		new Map(
			[
				...data.members.map((member) => [member.accountId, memberName(member)] as const),
				...roster.map((member) => [member.accountId, member.displayName] as const),
			].filter(([, name]) => name)
		)
	);

	const ready = $derived(detail.kind === "ready" ? detail : undefined);
	const cycle = $derived(ready?.cycle);
	const scope = $derived(ready?.report.scope);
	const standing = $derived(cycle ? cycleStanding(cycle, today) : undefined);
	const readOnly = $derived(standing?.kind === "closed");

	const results = $derived(ready ? cycleResults(ready.report) : undefined);
	const counts = $derived(results ? cycleCounts(results) : undefined);
	const groups = $derived(results ? cycleGroups(results) : []);
	const risks = $derived(results ? cycleRisks(results) : []);
	const unfinished = $derived(results ? unfinishedIssues(results) : []);
	const burndown = $derived(ready?.report.burndown);

	const addedIds = $derived(new Set(scope?.addedIssueIds ?? []));
	const joined = $derived(scope ? scopeChangesOf(scope, "added") : []);
	const removed = $derived(scope ? scopeChangesOf(scope, "removed") : []);
	const movedOn = $derived(
		scope ? [...scopeChangesOf(scope, "rolled_over"), ...scopeChangesOf(scope, "returned")] : []
	);

	const previousDone = $derived(
		ready?.previous?.frozen ? ready.previous.complete : null
	);
	const carriedIn = $derived(
		ready?.previous?.frozen ? ready.previous.carriedOn : null
	);

	const rows = $derived(groups.flatMap((group) => group.issues));

	const cursor = listCursor(() => ({
		rows,
		open: (issue) => void goto(workspacePath(slug, `/issues/${issue.reference}`)),
	}));

	const raising = useNewIssue();

	registerNewIssue(() => ({
		seed: cycle && !readOnly ? { teamId: cycle.teamId, cycleId: cycle.id } : {},
	}));

	const canClose = $derived(cycle?.phase === "ended");

	holdShortcuts(() => canClose);

	bindShortcuts({
		"status-set": (binding) => moveStatus(statusIndexOf(binding)),
	});

	function moveStatus(nth: number) {
		if (readOnly) return;

		const issue = cursor.row;
		const state = issue && nthState(states ?? [], issue.teamId, nth);

		if (issue && state) void moves.move(issue, state);
	}

	function catchUp() {
		if (realtime?.connected) realtime.refetch(keys.issues(data.workspace.id));
		else void invalidate(keys.issues(data.workspace.id));
	}

	let failure = $state<CycleFailure | null>(null);
	const ownerTurns = new Turns();
	let ownerFailure = $state<string | null>(null);
	let adding = $state(false);

	const hasNext = $derived(ready !== undefined && ready.nextNumber !== null);
	const rollovers: CycleRollover[] = ["next", "backlog", "keep"];
	const nextLabel = $derived(
		ready && ready.nextNumber !== null ? `Cycle ${ready.nextNumber}` : "the next cycle"
	);

	const closeForm = superForm(defaults(zod4(closeCycleSchema)), {
		id: "close-cycle",
		SPA: true,
		dataType: "json",
		validators: zod4Client(closeCycleSchema),
		onUpdate: async ({ form: entered }) => {
			if (!entered.valid || !ready) return;

			failure = null;

			const reviewed = entered.data.reviewedIssueIds;

			const closing = ready.cycle.id;

			const outcome = await attempt({
				run: () =>
					api.POST("/workspaces/{workspaceId}/cycles/{cycleId}/close", {
						params: { path: { workspaceId: data.workspace.id, cycleId: closing } },
						body: {
							rollover: reviewed.length > 0 ? entered.data.decisions[reviewed[0]] : undefined,
							overrides: reviewed.map((issueId) => ({
								issueId,
								destination: entered.data.decisions[issueId],
							})),
							reviewedIssueIds: reviewed,
						},
					}),
			});

			if (outcome.kind === "refused") {
				await settle(readCycleFailure(outcome.problem), closing);

				return;
			}

			if (outcome.kind === "unknown") {
				await settle({ kind: "unavailable" }, closing);

				return;
			}

			showSuccess(`Closed ${ready.cycle.name}`);
			await refreshClosed();
		},
	});

	const { form: decided, enhance: closeEnhance, submitting: closing_ } = closeForm;

	const working = $derived($closing_);
	const settled = $derived(unfinished.filter((issue) => $decided.decisions[issue.id]).length);
	const undecided = $derived(settled < unfinished.length);

	let formedFor = $state("");

	$effect(() => {
		const at = cycle?.id ?? "";
		const reviewing = unfinished.map((issue) => issue.id);

		if (at === "") return;

		const changed = at !== untrack(() => formedFor);

		if (changed) {
			formedFor = at;
			failure = null;
		}

		decided.update(
			(entered) => ({
				reviewedIssueIds: reviewing,
				decisions: Object.fromEntries(
					Object.entries(changed ? {} : entered.decisions).filter(([issueId]) =>
						reviewing.includes(issueId)
					)
				),
			}),
			{ taint: false }
		);
	});

	const chart = $derived(cycle && burndown ? burndownSeries(cycle, burndown) : null);
	const ticks = $derived.by(() => {
		if (!cycle) return [];

		return cycle.startsOn === cycle.endsOn
			? [{ at: "start", label: onCalendarDate(cycle.startsOn) }]
			: [
					{ at: "start", label: onCalendarDate(cycle.startsOn) },
					{ at: "end", label: onCalendarDate(cycle.endsOn) },
				];
	});

	const stats = $derived.by(() => {
		if (!cycle || !counts || !standing) return [];

		if (standing.kind === "upcoming") {
			return [
				{ key: "planned", value: `${counts.scope}`, sub: "issues" },
				{
					key: "starts",
					value: onCalendarDate(cycle.startsOn),
					sub:
						daysBetween(today, cycle.startsOn) === 1
							? "tomorrow"
							: `in ${daysBetween(today, cycle.startsOn)} days`,
				},
				{
					key: "capacity",
					value: previousDone === null ? "—" : `${previousDone}`,
					sub: previousDone === null ? "no recorded cycle before this" : "last cycle",
				},
				{
					key: "carried over",
					value: carriedIn === null ? "—" : `${carriedIn}`,
					sub: carriedIn === null ? "no recorded cycle before this" : "from the cycle before",
				},
				{
					key: "team",
					value: teamRoster.kind === "unavailable" ? "—" : `${roster.length}`,
					sub:
						teamRoster.kind === "unavailable"
							? "we could not read the team"
							: roster.length === 1
								? "person"
								: "people",
				},
			];
		}

		return [
			{ key: "scope", value: `${counts.scope}`, sub: "issues" },
			{
				key: "done",
				value: `${counts.done}`,
				sub: counts.scope ? `${Math.round((counts.done / counts.scope) * 100)}%` : "0%",
			},
			{ key: "in flight", value: `${counts.inFlight}`, sub: "started" },
			{ key: "not started", value: `${counts.notStarted}`, sub: "" },
			{
				key: "at risk",
				value: `${risks.length}`,
				sub: risks.length ? "need a nudge" : "clear",
			},
		];
	});

	const facts = $derived.by(() => {
		if (!cycle || !counts || !standing) return [];

		if (standing.kind === "upcoming") {
			return [
				{ key: "starts", value: onCalendarDate(cycle.startsOn) },
				{ key: "ends", value: onCalendarDate(cycle.endsOn) },
				{ key: "team", value: cycle.teamKey },
				{ key: "planned", value: `${counts.scope} issues` },
				{ key: "carry-over", value: carriedIn === null ? "—" : `${carriedIn}` },
			];
		}

		return [
			{ key: "start", value: onCalendarDate(cycle.startsOn) },
			{ key: "end", value: onCalendarDate(cycle.endsOn) },
			{ key: "team", value: cycle.teamKey },
			{ key: "scope", value: `${counts.scope} issues` },
			{ key: "added mid-cycle", value: `${scope ? scopeAddedWithin(scope, cycle) : 0}` },
			{ key: "carried in", value: carriedIn === null ? "—" : `${carriedIn}` },
		];
	});

	const alert = $derived.by(() => {
		if (!cycle || !standing) return undefined;

		if (standing.kind === "ending") {
			const left =
				standing.daysLeft === 0
					? "Last day"
					: `${standing.daysLeft} ${standing.daysLeft === 1 ? "day" : "days"} left`;

			if (risks.length === 0) {
				return {
					tone: "info" as const,
					title: `${cycle.name} ends soon`,
					text: `${left}. Nothing needs a nudge. Review unfinished work when you close the cycle.`,
				};
			}

			const counted: [CycleRiskKind, string][] = [
				["blocked", "blocked"],
				["unassigned", "with nobody assigned"],
				["stale", "with no recent status change"],
			];

			const because = counted
				.map(([kind, label]) => [risksBecause(risks, kind), label] as const)
				.filter(([count]) => count > 0)
				.map(([count, label]) => `${count} ${label}`);

			return {
				tone: "warning" as const,
				title: `${risks.length} ${risks.length === 1 ? "issue needs" : "issues need"} a nudge`,
				text: `${left}. ${because.join(", ")}. Move them to ${nextLabel} now, or accept the roll-over.`,
			};
		}

		if (standing.kind === "closed") {
			return {
				tone: "info" as const,
				title: `${cycle.name} is read only`,
				text:
					results?.kind === "final" && cycle.closedAt
						? `Nothing here can be edited. Numbers are final as of ${onDate(cycle.closedAt, zone)}.`
						: "Nothing here can be edited.",
			};
		}

		if (standing.kind === "upcoming") {
			return {
				tone: "info" as const,
				title: "Scope can still change",
				text:
					`${cycle.name} starts ${onCalendarDate(cycle.startsOn)}. ` +
					"Issues added before then count as planned scope, not carry-over.",
			};
		}

		return undefined;
	});

	async function settle(read: CycleFailure, cycleId: string) {
		failure = read;

		if (read.kind === "stale") {
			await invalidate(keys.page(page.route.id));

			return;
		}

		if (read.kind !== "closed" && read.kind !== "unavailable") return;

		const standing = await closedNow(cycleId);

		if (standing === "closed") {
			failure = null;
			await refreshClosed();

			return;
		}

		if (standing === "unreadable") failure = { kind: "uncertain" };
	}

	async function closedNow(cycleId: string): Promise<"closed" | "open" | "unreadable"> {
		try {
			const report = await api.GET("/workspaces/{workspaceId}/cycles/{cycleId}", {
				params: { path: { workspaceId: data.workspace.id, cycleId } },
			});

			if (report.error || !report.data) return "unreadable";

			return report.data.phase === "closed" ? "closed" : "open";
		} catch {
			return "unreadable";
		}
	}

	function decideAll(destination: CycleRollover) {
		decided.update((entered) => ({
			...entered,
			decisions: Object.fromEntries(unfinished.map((issue) => [issue.id, destination])),
		}));
	}

	async function refreshClosed() {
		await Promise.all([
			invalidate(keys.cycles(data.workspace.id)),
			invalidate(keys.issues(data.workspace.id)),
		]);
	}

	async function setOwner(accountId: string) {
		if (!ready) return;

		const cycleId = ready.cycle.id;
		const id = owners.begin(accountId);

		ownerFailure = null;

		const outcome = await ownerTurns.take("owner", () =>
			attempt({
				run: () =>
					api.PUT("/workspaces/{workspaceId}/cycles/{cycleId}/owner", {
						params: { path: { workspaceId: data.workspace.id, cycleId } },
						body: { ownerAccountId: accountId || null },
					}),
			})
		);

		if (outcome.kind === "done") {
			owners.settle(id, base);
			void invalidate(keys.page(page.route.id));

			return;
		}

		owners.drop(id);
		ownerFailure = outcomeLine(
			outcome,
			outcome.kind === "refused" ? cycleFailureMessage(readCycleFailure(outcome.problem)) : ""
		);
	}

	async function addIssue(issue: IssueCandidate) {
		if (!cycle || adding) return;

		adding = true;

		const outcome = await applyChange(data.workspace.id, [issue.id], { cycleId: cycle.id });

		if (outcome.kind === "applied") {
			showSuccess(`Added ${issue.reference} to ${cycle.name}`);
			await invalidate(keys.issues(data.workspace.id));
		} else {
			showFailure(`Couldn’t add ${issue.reference} to ${cycle.name}`, { detail: outcome.detail });
		}

		adding = false;
	}

	const ownerName = $derived.by(() => {
		const owner = cycle?.ownerAccountId;

		if (!owner) return "Unassigned";

		return names.get(owner) ?? "Name not available";
	});
</script>

<svelte:head>
	<title>
		{cycle ? cycle.name : "Cycle"} · {data.workspace.name} · Norn
	</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<div class="flex min-h-13 flex-wrap items-center gap-2 px-4 py-2">
			<Layers class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
			<a
				href={teamCyclesPath(slug, page.params.teamKey ?? "")}
				class="text-md font-medium tracking-snug whitespace-nowrap text-muted-foreground motion-control hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
			>
				Cycles
			</a>
			{#if !cycle || !standing}
				<h1 class="sr-only">Cycle details</h1>
			{:else}
				<span class="text-md text-muted-foreground" aria-hidden="true">/</span>
				<Heading as="h1" class="min-w-0 truncate">
					{cycle.name}
				</Heading>
				<span
					class="shrink-0 rounded-full bg-paper-2 px-2 py-0.5 text-xs text-ink-700"
					data-standing={standing.kind}
				>
					{standingLabels[standing.kind]}
				</span>
				<span class="hidden h-3.5 w-px bg-line-default sm:block" aria-hidden="true"></span>
				<span class="hidden text-xs text-muted-foreground tabular-nums sm:inline">
					{cycleWindow(cycle.startsOn, cycle.endsOn)}
				</span>
				<Metadata>
					{#if standing.kind === "running"}
						day {standing.day} of {standing.of}
					{:else if standing.kind === "ending"}
						{#if standing.daysLeft === 0}
							last day
						{:else}
							{standing.daysLeft}
							{standing.daysLeft === 1 ? "day" : "days"} left
						{/if}
					{:else if standing.kind === "upcoming"}
						{#if daysBetween(today, cycle.startsOn) === 1}
							starts tomorrow
						{:else}
							starts in {daysBetween(today, cycle.startsOn)} days
						{/if}
					{:else if standing.kind === "ended"}
						ended {onCalendarDate(cycle.endsOn)}
					{:else}
						closed {cycle.closedAt ? onDate(cycle.closedAt, zone) : ""}
					{/if}
				</Metadata>

				<div class="ml-auto flex items-center gap-2">
					{#if progress && results?.kind === "live"}
						<ProgressBar {progress} class="hidden lg:inline-flex" />
					{/if}
					{#if ready}
						<DropdownMenu.Root>
							<DropdownMenu.Trigger>
								{#snippet child({ props })}
									<Button {...props} variant="ghost" size="sm">
										Switch cycle
										<ChevronDown class="size-3.5" aria-hidden="true" />
									</Button>
								{/snippet}
							</DropdownMenu.Trigger>
							<DropdownMenu.Content align="end">
								<DropdownMenu.Group>
									<DropdownMenu.GroupHeading>Cycles</DropdownMenu.GroupHeading>
									{#each ready.others as other (other.id)}
										<DropdownMenu.Item>
											{#snippet child({ props })}
												<a {...props} href={cyclePath(slug, other)}>
													{other.name}
													<span class="ml-auto text-xs text-muted-foreground">
														{standingLabels[cycleStanding(other, today).kind]}
													</span>
												</a>
											{/snippet}
										</DropdownMenu.Item>
									{/each}
								</DropdownMenu.Group>
								<DropdownMenu.Separator />
								<DropdownMenu.Item>
									{#snippet child({ props })}
										<a {...props} href={teamSettingsPath(slug, cycle.teamKey, "cycles")}>Cycle settings</a>
									{/snippet}
								</DropdownMenu.Item>
							</DropdownMenu.Content>
						</DropdownMenu.Root>
					{/if}
					<CreateAction
						disabled={readOnly || !cycle}
						onclick={() => raising.raise()}
						title={readOnly ? "This cycle is closed" : undefined}
					>New issue</CreateAction>
				</div>
			{/if}
		</div>

		{#if stats.length > 0}
			{#if results?.kind === "unrecorded"}
				<p class="border-t border-line-default px-4 pt-2 text-xs text-muted-foreground">
					These are today's numbers. What {cycle?.name} held when it closed was not recorded.
				</p>
			{/if}
			<div
				class="flex flex-wrap gap-x-8 gap-y-3 border-t bg-paper-3 px-5 py-3 {results?.kind === 'unrecorded'
					? ''
					: 'border-t border-line-default'}"
			>
				{#each stats as stat (stat.key)}
					<div class="flex flex-col gap-0.5">
						<Metadata>{stat.key}</Metadata>
						<span class="flex items-baseline gap-1.5">
							<span class="text-heading font-semibold text-foreground tabular-nums">{stat.value}</span>
							{#if stat.sub}
								<Metadata>{stat.sub}</Metadata>
							{/if}
						</span>
					</div>
				{/each}
			</div>
		{/if}
	</div>

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "overview" })}
		>
			{#if detail.kind === "loading"}
				<Skeleton class="h-40 flex-1" aria-busy="true" />
			{:else if detail.kind === "not_found"}
				<div class="flex flex-1 flex-col gap-2">
					<Heading size="label">Cycle unavailable</Heading>
					<SupportingText>
						There is no cycle at this address, or it belongs to a team you cannot see.
					</SupportingText>
					<div>
						<Button
							variant="secondary"
							size="sm"
							href={teamCyclesPath(slug, page.params.teamKey ?? "")}
						>
							All cycles
						</Button>
					</div>
				</div>
			{:else if detail.kind === "unavailable"}
				<div class="flex flex-1 flex-col items-start gap-3">
					<LoadFailure resource="this cycle" retry />
				</div>
			{:else if ready && cycle && counts && results}
				<div class="flex min-w-0 flex-1 flex-col gap-4">
					{#if failure}
						<Alert.Root variant="destructive">
							<TriangleAlert aria-hidden="true" />
							<Alert.Title>
								{failure.kind === "uncertain"
									? "We could not confirm the result"
									: "Couldn’t update the cycle"}
							</Alert.Title>
							<Alert.Description>{cycleFailureMessage(failure)}</Alert.Description>
						</Alert.Root>
					{/if}

					{#if alert}
						<Alert.Root variant={alert.tone === "warning" ? "warning" : "default"}>
							{#if alert.tone === "warning"}
								<TriangleAlert aria-hidden="true" />
							{:else}
								<Info aria-hidden="true" />
							{/if}
							<Alert.Title>{alert.title}</Alert.Title>
							<Alert.Description>{alert.text}</Alert.Description>
						</Alert.Root>
					{/if}

					{#if results.kind === "unrecorded"}
						<Alert.Root>
							<Info aria-hidden="true" />
							<Alert.Title>What each issue looked like here was not recorded</Alert.Title>
							<Alert.Description>
								{cycle.name} closed before Norn kept per-issue results, so its final numbers cannot
								be shown. The issues below are how they stand today, not how they stood when it
								closed.
							</Alert.Description>
						</Alert.Root>
					{/if}

					{#if canClose}
							<form
							method="POST"
							use:closeEnhance
							class="flex flex-col gap-3 rounded-lg border border-line-strong bg-paper-1 p-3"
							aria-labelledby="closing-heading"
						>
							<ActionGroup>
								<Heading id="closing-heading" size="small">
									Unfinished · decide before closing
								</Heading>
								{#if unfinished.length > 0}
									<Button
										type="button"
										variant="ghost"
										size="sm"
										class="ml-auto"
										disabled={working || !hasNext}
										title={hasNext ? undefined : "There is no later cycle to move these into"}
										onclick={() => decideAll("next")}
									>
										Move all to {nextLabel}
									</Button>
								{/if}
							</ActionGroup>

							{#if unfinished.length === 0}
								<SupportingText>
									Nothing is unfinished, so there is nothing to move.
								</SupportingText>
							{:else}
								<ul class="flex flex-col gap-1.5">
									{#each unfinished as issue (issue.id)}
										<li class="flex flex-wrap items-center justify-between gap-2">
											<span class="flex min-w-0 items-center gap-2">
												<StatusIcon
													category={categoryOf(results, issue)}
													name={stateNameOf(results, issue)}
													decorative
												/>
												<Metadata format="number">
													{issue.reference}
												</Metadata>
												<span class="min-w-0 truncate text-sm text-ink-900">{issue.title}</span>
											</span>
											<RadioGroup.Root
												bind:value={
													() => $decided.decisions[issue.id] ?? "",
													(value) =>
														decided.update((entered) => ({
															...entered,
															decisions: {
																...entered.decisions,
																[issue.id]: value as CycleRollover,
															},
														}))
												}
												disabled={working}
												orientation="horizontal"
												aria-label="Where {issue.reference} goes"
												class="flex w-auto shrink-0 gap-1"
											>
												{#each rollovers as destination (destination)}
													<RadioGroup.Item
														variant="chip"
														value={destination}
														disabled={destination === "next" && !hasNext}
													>
														{destinationLabels(nextLabel)[destination]}
													</RadioGroup.Item>
												{/each}
											</RadioGroup.Root>
										</li>
									{/each}
								</ul>
							{/if}

							<ActionGroup>
								<span class="text-xs text-muted-foreground" aria-live="polite">
									{settled} of {unfinished.length} decided
								</span>
								<div class="ml-auto flex gap-2">
									<Button type="submit" loading={working} disabled={undecided}>
										Close {cycle.name}
									</Button>
								</div>
							</ActionGroup>
						</form>
					{/if}

					<section
						class="flex flex-col gap-2 rounded-lg border border-line-default bg-paper-1 p-3"
						aria-labelledby="burndown-heading"
					>
						<div class="flex flex-wrap items-baseline gap-2">
							<Heading id="burndown-heading" size="small">Remaining work</Heading>
							<span class="ml-auto flex items-center gap-3 text-xs text-muted-foreground">
								<span class="flex items-center gap-1.5">
									<span class="h-px w-3 bg-primary" aria-hidden="true"></span>actual
								</span>
								<span class="flex items-center gap-1.5">
									<span class="h-px w-3 bg-line-strong" aria-hidden="true"></span>ideal
								</span>
							</span>
						</div>

						{#if chart}
							<BurndownChart
								series={chart}
								label="Remaining work across {cycle.name}"
							/>
							<div class="flex justify-between text-xs text-muted-foreground tabular-nums">
								{#each ticks as tick (tick.at)}
									<span>{tick.label}</span>
								{/each}
							</div>
							{#if chart.missing > 0}
								<SupportingText size="caption">
									The first {chart.missing}
									{chart.missing === 1 ? "day is" : "days are"} not drawn. They are before Norn began
									recording what cycles contained.
								</SupportingText>
							{/if}
							{#if chart.uncertain > 0}
								<SupportingText size="caption">
									{chart.uncertain}
									{chart.uncertain === 1 ? "day is" : "days are"} not drawn because some issues' standing
									that day is not in the record.
								</SupportingText>
							{/if}
							{#if !chart.hasIdeal}
								<SupportingText size="caption">
									The ideal line needs the scope this cycle started with, and that day is not in the
									record.
								</SupportingText>
							{/if}
						{:else}
							<SupportingText>
								{#if standing?.kind === "upcoming"}
									Nothing is drawn until {cycle.name} starts.
								{:else if counts.scope === 0}
									Nothing is in {cycle.name}, so there is nothing to draw.
								{:else}
									There is no recorded history to draw for {cycle.name}.
								{/if}
							</SupportingText>
						{/if}

						<div class="flex items-center gap-2">
							<Metadata>Scope</Metadata>
							<ScopeBar
								class="flex-1"
								progress={{ complete: counts.done, active: counts.inFlight, notStarted: counts.notStarted, abandoned: counts.dropped }}
								label="{counts.done}/{counts.scope} done{results.kind === 'unrecorded' ? ' today' : ''}"
							/>
						</div>
					</section>

					{#if counts.scope === 0}
						<div class="flex flex-col gap-2 rounded-lg border border-line-default p-4">
							<Heading size="label">
								Nothing in {cycle.name} yet
							</Heading>
							<SupportingText>
								Add issues from the list, or start one here. Scope is easiest to judge on day one.
							</SupportingText>
							<div>
								<IssuePicker
									workspaceId={data.workspace.id}
									teamId={cycle.teamId}
									onpick={addIssue}
								>
									{#snippet trigger(props)}
										<Button
											{...props}
											variant="secondary"
											size="sm"
											loading={adding}
											disabled={readOnly}
										>
											Add issues from the list
										</Button>
									{/snippet}
								</IssuePicker>
							</div>
						</div>
					{:else}
						<section class="flex flex-col gap-2" style="--reference-width: {referenceColumns(rows)}ch">
							{#each groups as group (group.category)}
								<div class="flex flex-col">
									<div class="flex items-center gap-2 py-1.5">
										<StatusIcon category={group.category} name={group.label} decorative />
										<span class="text-sm text-ink-900">{group.label}</span>
										<Metadata format="number">
											{group.issues.length}
										</Metadata>
									</div>
									<ul class="flex flex-col">
										{#each group.issues as issue (issue.id)}
											<li class="flex items-center gap-2">
												<IssueRow
													showCycle={false}
													nested
													issue={issueAsRecorded(results, issue)}
													assignee={names.get(issue.assigneeAccountId ?? "") ?? ""}
													href={workspacePath(slug, `/issues/${issue.reference}`)}
													now={now}
													timezone={zone}
													cursor={cursor.holds(issue)}
													class="min-w-0 flex-1"
												/>
												{#if addedIds.has(issue.id)}
													<span
														class="shrink-0 text-xs text-muted-foreground"
														title="Added after this cycle started"
													>
														added later
													</span>
												{/if}
											</li>
										{/each}
									</ul>
								</div>
							{/each}
						</section>
					{/if}

					{#if removed.length > 0}
						<section class="flex flex-col gap-2">
							<Eyebrow class="text-ink-600">Taken out after it started</Eyebrow>
							<ul class="flex flex-col gap-1">
								{#each removed as change (change.id)}
									<li class="flex min-w-0 items-center gap-2">
										<Metadata format="number">
											{change.issueReference}
										</Metadata>
										<a
											href={workspacePath(slug, `/issues/${change.issueReference}`)}
											class="min-w-0 truncate text-sm text-ink-900 motion-control hover:text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
										>
											{change.issueTitle}
										</a>
									</li>
								{/each}
							</ul>
						</section>
					{/if}

					{#if movedOn.length > 0}
						<section class="flex flex-col gap-2">
							<Eyebrow class="text-ink-600">Moved on when it closed</Eyebrow>
							<ul class="flex flex-col gap-1">
								{#each movedOn as change (change.id)}
									<li class="flex min-w-0 items-center gap-2">
										<Metadata format="number">
											{change.issueReference}
										</Metadata>
										<a
											href={workspacePath(slug, `/issues/${change.issueReference}`)}
											class="min-w-0 truncate text-sm text-ink-900 motion-control hover:text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
										>
											{change.issueTitle}
										</a>
										<span class="ml-auto shrink-0 text-xs text-muted-foreground">
											{change.change === "rolled_over" ? "Next cycle" : "Backlog"}
										</span>
									</li>
								{/each}
							</ul>
						</section>
					{/if}
				</div>

				<aside class="flex w-full shrink-0 flex-col gap-4 lg:w-70">
					{#if risks.length > 0}
						<section class="flex flex-col gap-2" aria-labelledby="risk-heading">
							<Heading id="risk-heading" size="caption">
								At risk · {risks.length}
							</Heading>
							{#each risks as risk (risk.issue.id)}
								<a
									href={workspacePath(slug, `/issues/${risk.issue.reference}`)}
									class="flex flex-col gap-1 rounded-lg border border-line-default p-2 motion-control hover:border-line-strong focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
								>
									<span class="flex items-center gap-2">
										<Metadata format="number">
											{risk.issue.reference}
										</Metadata>
										<StatusIcon
											category={categoryOf(results, risk.issue)}
											name={stateNameOf(results, risk.issue)}
											decorative
										/>
										{#if names.get(risk.issue.assigneeAccountId ?? "")}
											<PersonAvatar
												accountId={risk.issue.assigneeAccountId ?? ""}
												name={names.get(risk.issue.assigneeAccountId ?? "") ?? ""}
												size="xs"
												class="ml-auto"
											/>
										{/if}
									</span>
									<span class="truncate text-sm text-ink-900">{risk.issue.title}</span>
									{#each risk.reasons as reason (reason.kind)}
										<span class="flex items-center gap-1.5 text-xs text-warning">
											<TriangleAlert class="size-3" aria-hidden="true" />
											{reason.text}
										</span>
									{/each}
								</a>
							{/each}
						</section>
					{/if}

					<section
						class="flex flex-col gap-2 rounded-lg border border-line-default p-3"
						aria-labelledby="facts-heading"
					>
						<Heading id="facts-heading" size="caption">Cycle</Heading>
						<dl class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1">
							{#each facts as fact (fact.key)}
								<dt class="text-xs text-muted-foreground">{fact.key}</dt>
								<dd class="text-right text-xs text-ink-900">{fact.value}</dd>
							{/each}
						</dl>
						<div class="flex flex-col gap-1.5">
							<span class="text-xs text-muted-foreground" id="owner-label">owner</span>
							{#if readOnly}
								<span class="text-xs text-ink-900">{ownerName}</span>
							{:else if teamRoster.kind === "unavailable"}
								<span class="text-xs text-ink-900">{ownerName}</span>
								<span class="text-xs leading-normal text-muted-foreground text-pretty">
									We could not read who is on this team, so the owner cannot be changed here right
									now.
								</span>
							{:else}
								<Select.Root
									type="single"
									value={cycle.ownerAccountId ?? ""}
									onValueChange={(value) => void setOwner(value)}
								>
									<Select.Trigger aria-labelledby="owner-label">
										{ownerName}
									</Select.Trigger>
									<Select.Content>
										<Select.Item value="">Unassigned</Select.Item>
										{#each roster as member (member.accountId)}
											<Select.Item value={member.accountId}>{member.displayName}</Select.Item>
										{/each}
									</Select.Content>
								</Select.Root>
								<ControlFailure line={ownerFailure} />
							{/if}
						</div>
					</section>

					{#if ready.others.length > 0}
						<section class="flex flex-col gap-1" aria-labelledby="others-heading">
							<Heading id="others-heading" size="caption">Other cycles</Heading>
							{#each ready.others as other (other.id)}
								<a
									href={cyclePath(slug, other)}
									class="flex items-center gap-2 rounded-md px-2 py-1.5 motion-row hover:bg-paper-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
								>
									<span class="text-sm text-ink-900">{other.name}</span>
									<span class="ml-auto text-xs text-muted-foreground">
										{standingLabels[cycleStanding(other, today).kind]}
									</span>
								</a>
							{/each}
						</section>
					{/if}
				</aside>
			{/if}
		</div>
	</div>

	<ShortcutBar
		ids={readOnly
			? ["cursor-down", "cursor-open", "help"]
			: ["cursor-down", "cursor-open", "status-set", "issue-new", "help"]}
	/>
</div>
