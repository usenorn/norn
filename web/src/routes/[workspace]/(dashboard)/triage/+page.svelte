<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { tick, untrack } from "svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { keys } from "#lib/api/keys.js";
	import { page } from "$app/state";
	import Bot from "@lucide/svelte/icons/bot";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import ExternalLink from "@lucide/svelte/icons/external-link";
	import Info from "@lucide/svelte/icons/info";
	import Mail from "@lucide/svelte/icons/mail";
	import Plug from "@lucide/svelte/icons/plug";
	import UserRound from "@lucide/svelte/icons/user-round";
	import Zap from "@lucide/svelte/icons/zap";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Avatar from "#lib/components/ui/avatar/index.js";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import PriorityIcon from "#lib/components/norn/priority-icon.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import LabelChips from "#lib/labels/label-chips.svelte";
	import Markdown from "#lib/issues/markdown.svelte";
	import { api } from "#lib/api/index.js";
	import { bindShortcuts, useShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import { presence } from "#lib/presence.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { priorityLabel } from "#lib/issues/issues.js";
	import { initialsOf } from "#lib/account/accounts.js";
	import { onDateAndTime } from "#lib/time.js";
	import {
		declineReasons,
		draftFor,
		queued,
		readTriageFailure,
		sourceLabels,
		readSource,
		sourceSlots,
		unmeasuredSignal,
		unrecordedSource,
		unsuggestedDuplicates,
		triageFailureMessage,
		type TriageDraft,
		type TriageFailure,
		type TriageFlow,
		type TriageListing,
		type TriageSource,
	} from "#lib/triage/triage.js";
	import type { DescribedIssue, Issue } from "#lib/issues/issues.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import Soon from "#lib/triage/soon.svelte";
	import { triagePreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import { attempt, type ApiResult } from "#lib/api/attempt.js";
	import { Further } from "#lib/api/further.svelte.js";
	import type { Page } from "#lib/api/listed.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import LoadMore from "#lib/components/norn/load-more.svelte";
	import IssuePicker from "#lib/issues/issue-picker.svelte";
	import { useRealtime } from "#lib/realtime/connection.svelte.js";
	import DecisionPanel from "#lib/triage/decision-panel.svelte";
	import { fewer, useCounts } from "#lib/workspace/counts.svelte.js";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? triagePreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	type Missed = { issue: DescribedIssue; draft: TriageDraft };

	const present = presence();
	const counts = useCounts();
	const realtime = useRealtime();
	const changes = new Tentative<(issues: DescribedIssue[]) => DescribedIssue[]>();

	let localDraft = $state<TriageDraft | null>(null);
	let missed = $state.raw<Missed[]>([]);
	let sending = $state(false);
	let underway = 0;
	let settled = false;

	const tab = $derived(readSource(page.url.searchParams.get("source")));
	const working = $derived(Boolean(preview?.working));
	const slug = $derived(data.workspace.slug);
	const at = $derived((path: string) => workspacePath(slug, path));
	const sourcePath = $derived((source: "all" | TriageSource) =>
		at(source === "all" ? "/triage" : `/triage?source=${source}`)
	);
	const listing = $derived<TriageListing>(preview?.listing ?? data.listing);
	const teams = $derived(preview?.teams ?? data.teams);
	const members = $derived(data.members ?? []);

	const role = $derived(
		members.find((member) => member.accountId === data.member.id)?.role ?? "member"
	);
	const readOnly = $derived(preview?.readOnly ?? role === "viewer");

	const further = new Further<DescribedIssue>(() => ({
		source: listing,
		scope: "triage",
		nextCursor: listing.kind === "ready" ? listing.nextCursor : undefined,
		read: readPage,
		keyOf: (issue) => issue.id,
	}));
	const waiting = $derived(
		changes
			.over(listing)
			.reduce((held, change) => change(held), further.after(queued(listing)))
	);
	const complete = $derived(!further.nextCursor);
	const total = $derived(
		preview || complete ? waiting.length : Math.max(waiting.length, counts.shown.waiting)
	);
	const bySource = $derived({
		all: total,
		user: waiting.filter((issue) => issue.triageSource === "user").length,
		token: waiting.filter((issue) => issue.triageSource === "token").length,
		agent: waiting.filter((issue) => issue.triageSource === "agent").length,
		email: waiting.filter((issue) => issue.triageSource === "email").length,
	});
	const shown = $derived(
		tab === "all" ? waiting : waiting.filter((issue) => issue.triageSource === tab)
	);
	const cursor = listCursor(() => ({
		rows: shown,
		hrefOf: (issue) => at(`/issues/${issue.reference}`),
		open: (issue) => void goto(at(`/issues/${issue.reference}`)),
	}));

	const item = $derived<DescribedIssue | null>(cursor.row ?? null);

	const teamOf = $derived((issue: Issue) => teams.find((team) => team.id === issue.teamId) ?? null);
	const reporterOf = $derived((issue: Issue) => {
		const member = members.find((candidate) => candidate.accountId === issue.createdByAccountId);

		return member?.displayName || member?.email || sourceLabels[issue.triageSource ?? "user"];
	});

	const previewDraft = $derived<TriageDraft | null>(
		preview?.flow && item
			? {
					...draftFor(item.id, preview.flow),
					reason: preview.reason ?? null,
					note: preview.note ?? "",
					duplicateOf: preview.duplicateOf ?? null,
				}
			: null
	);
	const draft = $derived(localDraft?.issueId === item?.id ? localDraft : previewDraft);

	$effect(() => {
		tab;
		untrack(() => cursor.to(preview?.cursor ?? 0));
	});

	function closeFlow() {
		if (!localDraft) return;

		localDraft = null;
		void cursor.reveal();
	}

	function open(flow: Exclude<TriageFlow, "send">) {
		if (readOnly || !item) return;

		if (draft?.flow === flow) {
			closeFlow();

			return;
		}

		localDraft = draftFor(item.id, flow);
	}

	function openSend(teamId: string) {
		if (readOnly || !item) return;

		localDraft = { ...draftFor(item.id, "send"), teamId };
	}

	function amend(change: Partial<TriageDraft>) {
		if (draft) localDraft = { ...draft, ...change };
	}

	async function readPage(after: string): Promise<Page<DescribedIssue> | null> {
		const outcome = await attempt({
			run: () =>
				api.GET("/workspaces/{workspaceId}/triage", {
					params: { path: { workspaceId: data.workspace.id }, query: { cursor: after } },
				}),
		});

		return outcome.kind === "done"
			? { rows: outcome.value.issues, nextCursor: outcome.value.nextCursor }
			: null;
	}

	async function decide(
		issue: DescribedIssue,
		asked: TriageDraft,
		staying: (issue: DescribedIssue) => DescribedIssue | null,
		said: (issue: Issue) => string,
		run: () => Promise<ApiResult<Issue>>
	) {
		const replace =
			(replacement: DescribedIssue | null) =>
			(issues: DescribedIssue[]): DescribedIssue[] =>
				replacement
					? issues.map((held) => (held.id === issue.id ? replacement : held))
					: issues.filter((held) => held.id !== issue.id);

		const kept = staying(issue);
		const change = changes.begin(replace(kept));
		const count = kept
			? undefined
			: counts.begin((held) => ({ ...held, waiting: fewer(held.waiting) }));

		localDraft = null;
		forget(issue.id);
		underway += 1;
		void cursor.reveal();

		const outcome = await attempt({ run });

		underway -= 1;

		if (outcome.kind === "done") {
			const still = outcome.value.triageState === "waiting" ? { ...issue, ...outcome.value } : null;

			settled = true;
			changes.settle(change, listing, replace(still));
			further.change(replace(still));

			if (count !== undefined) counts.settle(count);
			else if (!still) {
				counts.settle(counts.begin((held) => ({ ...held, waiting: fewer(held.waiting) })));
			}

			showSuccess(said(outcome.value), { href: at(`/issues/${issue.reference}`) });
		} else {
			changes.drop(change);
			if (count !== undefined) counts.drop(count);

			const failure: TriageFailure =
				outcome.kind === "refused" ? readTriageFailure(outcome.problem) : { kind: "uncertain" };

			settled ||= outcome.kind === "refused";
			giveBack(issue, {
				...asked,
				failure,
				losingLabels: asked.losingLabels || failure.kind === "label_loss",
			});
		}

		if (underway === 0 && settled) {
			settled = false;
			catchUp();
		}
	}

	function forget(issueId: string) {
		missed = missed.filter(({ issue }) => issue.id !== issueId);
	}

	function giveBack(issue: DescribedIssue, refused: TriageDraft) {
		const line = triageFailureMessage(refused.failure ?? { kind: "unavailable" });
		const href = at(`/issues/${issue.reference}`);

		if (refused.failure?.kind === "not_waiting") {
			showFailure(`${issue.reference} was not changed. ${line}`, { href });
		} else if (!present.here) {
			showFailure(`${issue.reference} is still waiting. ${line}`, { href });
		} else if (localDraft || !resume(refused)) {
			missed = [...missed, { issue, draft: refused }];
		}
	}

	function resume(refused: TriageDraft): boolean {
		const index = shown.findIndex((issue) => issue.id === refused.issueId);

		if (index < 0) return false;

		forget(refused.issueId);
		cursor.to(index);
		localDraft = refused;

		return true;
	}

	async function goBackTo({ issue, draft: refused }: Missed) {
		if (resume(refused)) return;

		if (tab !== "all") {
			await goto(sourcePath("all"));
			await tick();
			if (resume(refused)) return;
		}

		forget(issue.id);
		showFailure(`${issue.reference} is not in the queue any more.`, {
			href: at(`/issues/${issue.reference}`),
		});
	}

	function catchUp() {
		const triage = keys.triage(data.workspace.id);

		if (realtime?.connected) realtime.refetch(triage);
		else void invalidate(triage);
	}

	function pathOf(issue: Issue) {
		return { workspaceId: data.workspace.id, issueId: issue.id };
	}

	function accept(issue: DescribedIssue, asked: TriageDraft) {
		void decide(
			issue,
			asked,
			() => null,
			() => `${issue.reference} is in ${teamOf(issue)?.name ?? "the team"}`,
			() =>
				api.POST("/workspaces/{workspaceId}/triage/{issueId}/accept", {
					params: { path: pathOf(issue) },
				})
		);
	}

	function decline(issue: DescribedIssue, asked: TriageDraft) {
		const { reason } = asked;
		const note = asked.note.trim();

		if (!reason) return;

		void decide(
			issue,
			asked,
			() => null,
			() => `Declined ${issue.reference}`,
			() =>
				api.POST("/workspaces/{workspaceId}/triage/{issueId}/decline", {
					params: { path: pathOf(issue) },
					body: { reason, ...(note ? { note } : {}) },
				})
		);
	}

	function merge(issue: DescribedIssue, asked: TriageDraft) {
		const { duplicateOf } = asked;

		if (!duplicateOf) return;

		void decide(
			issue,
			asked,
			() => null,
			() => `Merged ${issue.reference} into ${duplicateOf.reference}`,
			() =>
				api.POST("/workspaces/{workspaceId}/triage/{issueId}/merge", {
					params: { path: pathOf(issue) },
					body: { duplicateOfId: duplicateOf.id },
				})
		);
	}

	function send(issue: DescribedIssue, asked: TriageDraft) {
		const team = teams.find((candidate) => candidate.id === asked.teamId);

		if (!team) return;

		void decide(
			issue,
			asked,
			(held) => ({ ...held, teamId: team.id, teamKey: team.key }),
			(sent) =>
				sent.triageState === "waiting"
					? `${issue.reference} is waiting in ${team.name}`
					: `Sent ${issue.reference} to ${team.name}`,
			() =>
				api.POST("/workspaces/{workspaceId}/triage/{issueId}/reassign", {
					params: { path: pathOf(issue) },
					body: {
						teamId: team.id,
						expectedVersion: issue.version,
						acknowledgeLabelLoss: asked.losingLabels,
					},
				})
		);
	}

	const shortcuts = useShortcuts();

	bindShortcuts({ "triage-close": closeFlow });

	$effect(() => {
		if (readOnly || !item) return;

		const released = [
			shortcuts.register("triage-accept", () => open("accept")),
			shortcuts.register("triage-decline", () => open("decline")),
			shortcuts.register("triage-duplicate", () => open("merge")),
			shortcuts.register("triage-send", () => (sending = true)),
		];

		return () => released.forEach((release) => release());
	});

	const sourceGlyph = { user: UserRound, token: Plug, agent: Bot, email: Mail };
</script>

{#snippet sourceMark(source: TriageSource)}
	{@const Glyph = sourceGlyph[source]}
	<Glyph class="size-3.25" aria-hidden="true" />
{/snippet}

<svelte:head><title>Triage · {data.workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col" data-early-keys={readOnly || !item ? undefined : "a d m t"}>
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<Zap class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
			<Heading as="h1" class="shrink-0">Triage</Heading>
			<Metadata format="number">{total}</Metadata>
			{#if item}
				<span class="h-3.5 w-px bg-line-default" aria-hidden="true"></span>
				<Metadata format="number">
					{cursor.at + 1} of {shown.length}
				</Metadata>
			{/if}
			<div class="flex-1"></div>
			<Button variant="ghost" size="sm" href={at("/settings/teams")}>
				<Chisel name="settings" />
				Triage rules
			</Button>
		</PageBar>

		<div class="flex min-h-8.5 items-center gap-2.5 border-t border-line-subtle py-1 pr-3 pl-3.5 sm:py-0">
			<div
				class="scrollbar-none flex min-w-0 gap-0.5 overflow-x-auto rounded-sm border border-line-default p-0.5"
			>
				{#each sourceSlots as slot (slot.label)}
					{#if slot.kind === "live"}
						<Button
							variant="filter"
							size="filter"
							href={sourcePath(slot.value)}
							aria-current={tab === slot.value ? "page" : undefined}
						>
							{slot.label}
							<span class="tabular-nums opacity-70">{bySource[slot.value]}{slot.value !== "all" && !complete ? "+" : ""}</span>
						</Button>
					{/if}
				{/each}
			</div>
			<div class="flex-1"></div>
			{#if readOnly}
				<span class="inline-flex items-center gap-1.5 caption text-muted-foreground">
					<Info class="size-3" aria-hidden="true" />
					Read only
				</span>
			{/if}
			<span class="hidden text-sm whitespace-nowrap text-muted-foreground sm:inline">
				Oldest first
			</span>
		</div>
	</div>

	{#if preview?.failure}
		<div class="flex-none px-4 pt-3">
			<Notice variant="destructive" title="Couldn’t update triage">
				{triageFailureMessage(preview.failure)}
			</Notice>
		</div>
	{:else}
		{#each missed as refused (refused.issue.id)}
			<div class="flex-none px-4 pt-3">
				<Notice variant="destructive" title="{refused.issue.reference} is still waiting">
					{triageFailureMessage(refused.draft.failure ?? { kind: "unavailable" })}
					{#snippet actions()}
						<Button variant="secondary" size="sm" onclick={() => goBackTo(refused)}>
							Go back to {refused.issue.reference}
						</Button>
					{/snippet}
				</Notice>
			</div>
		{/each}
	{/if}

	{#if listing.kind === "loading"}
		<div class="flex min-h-0 flex-1 flex-col lg:flex-row">
			<div
				class="w-full flex-none border-b border-line-default p-3 lg:w-81.5 lg:border-r lg:border-b-0"
				aria-busy="true"
			>
				{#each [1, 2, 3, 4, 5] as row (row)}
					<div class="mb-3 flex flex-col gap-2">
						<Skeleton as="span" class="block h-3 w-4/5" />
						<Skeleton as="span" class="block h-2.5 w-2/5" />
					</div>
				{/each}
			</div>
			<div class="min-w-0 flex-1 p-5 sm:p-7">
				<Skeleton as="span" class="mb-4 block h-5 w-1/2" />
				<Skeleton as="span" class="mb-2 block h-3 w-full" />
				<Skeleton as="span" class="block h-3 w-4/5" />
			</div>
		</div>
	{:else if listing.kind === "unavailable"}
		<div class="flex flex-1 items-start justify-center p-10">
			<LoadFailure resource="the triage queue" retry />
		</div>
	{:else if shown.length === 0}
		<div class="flex min-h-0 flex-1 flex-col items-center gap-5 overflow-auto px-5 py-12">
			<div class="flex max-w-95 flex-col items-center gap-2.5 text-center">
				<Illustration subject="waiting" />
				<Heading size="title">Nothing to triage</Heading>
				<SupportingText size="body">
					Reports from integrations, agents and people outside the team land here before anyone
					commits to them.
				</SupportingText>
				<div class="mt-1">
					<Button variant="secondary" size="sm" href={at("/issues")}>Back to issues</Button>
				</div>
				{#if !complete}
					<LoadMore loading={further.loading} failed={further.failed} onmore={() => further.more()} />
				{/if}
			</div>
		</div>
	{:else}
		<div class="flex min-h-0 flex-1 flex-col lg:flex-row">
			<div
				class="flex max-h-[min(30dvh,15rem)] min-h-0 w-full flex-none flex-col overflow-auto border-b border-line-default bg-paper-3 p-1.5 lg:max-h-none lg:w-88 lg:border-r lg:border-b-0"
			>
				<ul>
					{#each shown as issue, index (issue.id)}
						{@const Glyph = sourceGlyph[issue.triageSource ?? "user"]}
						<li>
							<Button
								{...cursor.props(issue)}
								data-row-anchor
								onclick={() => cursor.to(index)}
								variant="row"
								size="entry"
								class="items-start"
							>
								<Glyph
									class="mt-0.25 size-icon-row shrink-0 {cursor.holds(issue)
										? 'text-ink-900'
										: 'text-muted-foreground'}"
									aria-hidden="true"
								/>
								<span class="flex min-w-0 flex-1 flex-col gap-1">
									<span
										class="truncate text-md tracking-snug {cursor.holds(issue)
											? 'text-ink-900'
											: 'text-ink-600'}"
									>
										{issue.title}
									</span>
									<span
										class="flex items-center gap-1.75 tabular-nums text-2xs text-muted-foreground"
									>
										<span>{sourceLabels[issue.triageSource ?? "user"]}</span>
										<span class="size-0.5 rounded-full bg-line-strong" aria-hidden="true"></span>
										<span>{teamOf(issue)?.key ?? issue.teamKey}</span>
										{#if issue.priority === "urgent"}
											<span class="text-priority-urgent">Urgent</span>
										{/if}
									</span>
								</span>
							</Button>
						</li>
					{/each}
				</ul>
				<p class="px-3.5 py-3 caption text-muted-foreground">
					{complete ? `${shown.length} waiting` : `The oldest ${waiting.length} of ${total} waiting`}
				</p>
				{#if !complete}
					<LoadMore loading={further.loading} failed={further.failed} onmore={() => further.more()} />
				{/if}
			</div>

			{#if item}
				<div class="relative flex min-h-0 min-w-0 flex-1 flex-col">
					<div class="flex-1 overflow-auto px-5 pt-6 pb-5 sm:px-7">
						<div class="flex max-w-180 flex-col gap-5">
							{#if readOnly}
								<Alert.Root variant="muted">
									<Info aria-hidden="true" />
									<Alert.Title>You can read the queue but not act on it</Alert.Title>
									<Alert.Description>
										Accepting, declining and merging need more than read access. Ask a workspace
										admin.
									</Alert.Description>
								</Alert.Root>
							{/if}

							<div class="flex flex-col gap-2.5">
								<ActionGroup>
									<span
										class="inline-flex items-center gap-1.5 caption text-ink-600"
									>
										{@render sourceMark(item.triageSource ?? "user")}
										{sourceLabels[item.triageSource ?? "user"]}
									</span>
									<span class="h-3 w-px bg-line-default" aria-hidden="true"></span>
									<Metadata format="number">
										received <time datetime={item.createdAt}>
											{onDateAndTime(item.createdAt, data.workspace.timezone)}
										</time>
									</Metadata>
									<div class="flex-1"></div>
									<Button variant="ghost" size="sm" disabled title={unrecordedSource}>
										<ExternalLink aria-hidden="true" />
										Open source
										<Soon />
									</Button>
									<Button variant="ghost" size="sm" href={at(`/issues/${item.reference}`)}>
										Open {item.reference}
									</Button>
								</ActionGroup>

								<Heading size="subtitle">
									{item.title}
								</Heading>

								<ActionGroup>
									{#if item.createdByAccountId}
										<PersonAvatar
											accountId={item.createdByAccountId}
											name={reporterOf(item)}
											size="xs"
										/>
									{:else}
										<Avatar.Root size="xs">
											<Avatar.Fallback>{initialsOf(reporterOf(item))}</Avatar.Fallback>
										</Avatar.Root>
									{/if}
									<span class="text-sm text-ink-600">{reporterOf(item)}</span>
									<Metadata format="number">
										{item.createdByAccountId ? "member" : "outside the workspace"}
									</Metadata>
								</ActionGroup>
							</div>

							{#if item.description.trim()}
								<Markdown source={item.description} />
							{:else}
								<SupportingText size="body">Nothing was written with it.</SupportingText>
							{/if}

							<div class="flex flex-col gap-2">
								<Eyebrow rule class="text-ink-600">Context</Eyebrow>
								<dl
									class="grid grid-cols-[8rem_1fr] gap-x-4 gap-y-1.75 rounded-lg border border-line-default bg-card px-3.5 py-3"
								>
									<dt class="tabular-nums text-xs text-muted-foreground">Team</dt>
									<dd class="text-sm text-ink-900">
										{teamOf(item)?.name ?? item.teamKey}
									</dd>

									<dt class="tabular-nums text-xs text-muted-foreground">Priority</dt>
									<dd class="flex items-center gap-1.5 text-sm text-ink-900">
										<PriorityIcon priority={item.priority} />
										{priorityLabel(item.priority)}
									</dd>

									<dt class="tabular-nums text-xs text-muted-foreground">State</dt>
									<dd class="flex items-center gap-1.5 text-sm text-ink-900">
										<StatusIcon category={item.state.category} decorative />
										{item.state.name}
									</dd>

									{#if item.labels.length > 0}
										<dt class="tabular-nums text-xs text-muted-foreground">Labels</dt>
										<dd class="flex">
											<LabelChips labels={item.labels} place="field" />
										</dd>
									{/if}

									<dt class="font-mono text-xs text-muted-foreground">Reference</dt>
									<dd class="font-mono text-sm text-ink-900">{item.reference}</dd>

									<dt class="font-mono text-xs text-muted-foreground">Signal</dt>
									<dd class="flex items-center gap-2 text-sm text-muted-foreground">
										<span aria-hidden="true">—</span>
										<Soon />
										<span class="sr-only">{unmeasuredSignal}</span>
									</dd>
								</dl>
							</div>

							<div class="flex flex-col gap-2">
								<div class="flex items-center gap-2">
									<Eyebrow rule class="flex-1 text-ink-600">Possible duplicates</Eyebrow>
									<Soon />
								</div>
								<div
									class="flex flex-col gap-2 rounded-lg border border-dashed border-line-default bg-card px-3.5 py-3"
								>
									<div class="flex items-center gap-2.5">
										<span class="font-mono text-xs text-muted-foreground" aria-hidden="true">—</span>
										<span
											class="min-w-0 flex-1 font-mono text-xs text-muted-foreground"
											aria-hidden="true"
										>
											—
										</span>
										<Button variant="outline" size="xs" disabled>Merge</Button>
									</div>
									<SupportingText>
										{unsuggestedDuplicates} Mark one yourself with Duplicate
										<Kbd class="hidden md:inline-flex" keys="M" />.
									</SupportingText>
								</div>
							</div>
						</div>
					</div>

					{#if draft?.flow === "accept"}
						<DecisionPanel title="Accept as issue" failure={draft.failure} onclose={closeFlow}>
							<SupportingText size="body">
								{item.reference} joins {teamOf(item)?.name ?? item.teamKey} in
								{item.state.name}. Everything on it stays as it is, and whoever reported it can
								follow along.
							</SupportingText>
							{#snippet confirm()}
								<Button
									size="sm"
									data-panel-first
									loading={working}
									onclick={() => accept(item, draft)}
								>
									Accept {item.reference}
								</Button>
							{/snippet}
						</DecisionPanel>
					{:else if draft?.flow === "decline"}
						<DecisionPanel
							title="Decline · pick a reason"
							hint={draft.reason
								? "The reason is kept in its history, and it closes."
								: "Pick a reason first."}
							failure={draft.failure}
							onclose={closeFlow}
						>
							<div class="flex flex-col gap-0.5">
								{#each declineReasons as choice, index (choice.value)}
									<Button
										aria-pressed={draft.reason === choice.value}
										data-panel-first={index === 0 ? "" : undefined}
										onclick={() => amend({ reason: choice.value })}
										variant="row"
										size="item"
									>
										{choice.label}
									</Button>
								{/each}
							</div>
							<Textarea
								bind:value={() => draft.note, (note) => amend({ note })}
								rows={2}
								placeholder="Note to the reporter (optional)"
								aria-label="Note to the reporter"
								variant="compact"
							/>
							{#snippet confirm()}
								<Button
									variant="secondary"
									size="sm"
									disabled={!draft.reason}
									onclick={() => decline(item, draft)}
								>
									Decline
								</Button>
							{/snippet}
						</DecisionPanel>
					{:else if draft?.flow === "merge"}
						<DecisionPanel
							title="Mark as duplicate · choose the original"
							hint={draft.duplicateOf
								? `${item.reference} closes as a duplicate and links to ${draft.duplicateOf.reference}.`
								: "Choose the issue this duplicates."}
							failure={draft.failure}
							onclose={closeFlow}
						>
							<IssuePicker
								workspaceId={data.workspace.id}
								excluded={[item.id]}
								chosen={draft.duplicateOf?.id}
								onpick={(duplicateOf) => amend({ duplicateOf })}
							>
								{#snippet trigger(props)}
									<Button
										{...props}
										data-panel-first
										variant="property"
										size="default"
										class="w-full justify-start"
									>
										{#if draft.duplicateOf}
											<StatusIcon category={draft.duplicateOf.state.category} decorative />
											<Metadata format="code">
												{draft.duplicateOf.reference}
											</Metadata>
											<span class="min-w-0 flex-1 truncate">{draft.duplicateOf.title}</span>
										{:else}
											<span class="min-w-0 flex-1 truncate text-muted-foreground">
												Search issues…
											</span>
										{/if}
										<ChevronDown class="size-icon-row text-muted-foreground" aria-hidden="true" />
									</Button>
								{/snippet}
							</IssuePicker>
							{#snippet confirm()}
								<Button size="sm" disabled={!draft.duplicateOf} onclick={() => merge(item, draft)}>
									{draft.duplicateOf ? `Merge into ${draft.duplicateOf.reference}` : "Merge"}
								</Button>
							{/snippet}
						</DecisionPanel>
					{:else if draft?.flow === "send"}
						{@const target = teams.find((team) => team.id === draft.teamId)}
						<DecisionPanel
							title="Send to {target?.name ?? 'another team'}"
							failure={draft.failure}
							onclose={closeFlow}
						>
							<SupportingText size="body">
								{item.reference} leaves {teamOf(item)?.name ?? item.teamKey} for
								{target?.name ?? "the other team"}. If that team triages what arrives, it waits there.
							</SupportingText>
							{#snippet confirm()}
								<Button size="sm" data-panel-first onclick={() => send(item, draft)}>
									{draft.losingLabels ? "Send without those labels" : `Send ${item.reference}`}
								</Button>
							{/snippet}
						</DecisionPanel>
					{/if}

					<div
						class="flex h-13 flex-none items-center gap-2 border-t border-line-default px-4 sm:px-7"
					>
						<Button size="sm" disabled={readOnly} onclick={() => open("accept")}>
							Accept
							<Kbd class="hidden md:inline-flex" keys="A" tone="inverse" />
						</Button>
						<Button
							variant="secondary"
							size="sm"
							disabled={readOnly}
							onclick={() => open("decline")}
						>
							Decline
							<Kbd class="hidden md:inline-flex" keys="D" />
						</Button>
						<Button
							class="hidden md:inline-flex"
							variant="ghost"
							size="sm"
							disabled={readOnly}
							onclick={() => open("merge")}
						>
							<Chisel name="branch" />
							Duplicate
							<Kbd class="hidden md:inline-flex" keys="M" />
						</Button>

						<DropdownMenu.Root bind:open={sending}>
							<DropdownMenu.Trigger disabled={readOnly}>
								{#snippet child({ props })}
									<Button {...props} variant="ghost" size="sm" disabled={readOnly}>
										<span class="md:hidden">More</span>
										<span class="hidden md:inline">Send to team</span>
										<ChevronDown aria-hidden="true" />
										<Kbd class="hidden md:inline-flex" keys="T" />
									</Button>
								{/snippet}
							</DropdownMenu.Trigger>
							<DropdownMenu.Content
								align="start"
								class="max-h-80 overflow-auto"
								onCloseAutoFocus={(event) => {
									if (draft) event.preventDefault();
								}}
							>
								<DropdownMenu.Group>
									<DropdownMenu.Item class="md:hidden" onSelect={() => open("merge")}>
											<Chisel name="branch" /> Duplicate
										</DropdownMenu.Item>
										<DropdownMenu.GroupHeading>Send to team</DropdownMenu.GroupHeading>
										{#each teams.filter((team) => team.id !== item.teamId) as team (team.id)}
											<DropdownMenu.Item onSelect={() => openSend(team.id)}>
												{team.key} · {team.name}
											</DropdownMenu.Item>
										{:else}
											<DropdownMenu.Item disabled>No other teams available</DropdownMenu.Item>
										{/each}
								</DropdownMenu.Group>
							</DropdownMenu.Content>
						</DropdownMenu.Root>

						<div class="flex-1"></div>
					</div>
				</div>
			{/if}
		</div>
	{/if}

	<ShortcutBar
		ids={["cursor-down", "cursor-open", "help"]}
	/>
</div>
