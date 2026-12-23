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
	import { goto, invalidate } from "$app/navigation";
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
	import PropertyPicker from "#lib/issues/property-picker.svelte";
	import { api } from "#lib/api/index.js";
	import { bindShortcuts, useShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { lift } from "#lib/motion.js";
	import { priorityLabel } from "#lib/issues/issues.js";
	import { initialsOf } from "#lib/account/accounts.js";
	import { onDateAndTime } from "#lib/time.js";
	import {
		declineReasons,
		queued,
		readTriageFailure,
		sourceLabels,
		readSource,
		sourceSlots,
		unmeasuredSignal,
		unrecordedSource,
		unsuggestedDuplicates,
		triageFailureMessage,
		type TriageDeclineReason,
		type TriageFailure,
		type TriageFlow,
		type TriageListing,
		type TriageSource,
	} from "#lib/triage/triage.js";
	import type { DescribedIssue, Issue, IssueCandidate } from "#lib/issues/issues.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import Soon from "#lib/triage/soon.svelte";
	import { triagePreviewStates, type TriagePreview } from "./preview";
	import type { PageProps } from "./$types";
	import { attempt } from "#lib/api/attempt.js";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? triagePreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	// svelte-ignore state_referenced_locally
	const seed: Partial<TriagePreview> = preview ?? {};

	let localFailure = $state<TriageFailure | null>(null);
	let working = $state(Boolean(seed.working));
	const tab = $derived(readSource(page.url.searchParams.get("source")));
	let flow = $state<TriageFlow | null>(seed.flow ?? null);
	let reason = $state<TriageDeclineReason | null>(seed.reason ?? null);
	let note = $state(seed.note ?? "");
	let duplicateOf = $state<IssueCandidate | null>(seed.duplicateOf ?? null);
	let pendingTeamId = $state("");

	const slug = $derived(data.workspace.slug);
	const at = $derived((path: string) => workspacePath(slug, path));
	const sourcePath = $derived((source: "all" | TriageSource) =>
		at(source === "all" ? "/triage" : `/triage?source=${source}`)
	);
	const listing = $derived<TriageListing>(preview?.listing ?? data.listing);
	const failure = $derived<TriageFailure | null>(preview?.failure ?? localFailure);
	const teams = $derived(preview?.teams ?? data.teams);
	const members = $derived(data.members ?? []);

	const role = $derived(
		members.find((member) => member.accountId === data.member.id)?.role ?? "member"
	);
	const readOnly = $derived(preview?.readOnly ?? role === "viewer");

	const waiting = $derived(queued(listing));
	const counts = $derived({
		all: waiting.length,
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
		open: (issue) => void goto(at(`/issues/${issue.reference}`)),
	}));

	const item = $derived<DescribedIssue | null>(cursor.row ?? null);

	const teamOf = $derived((issue: Issue) => teams.find((team) => team.id === issue.teamId) ?? null);
	const reporterOf = $derived((issue: Issue) => {
		const member = members.find((candidate) => candidate.accountId === issue.createdByAccountId);

		return member?.displayName || member?.email || sourceLabels[issue.triageSource ?? "user"];
	});

	const duplicates = $derived(
		(data.candidates ?? []).filter(
			(candidate) => candidate.id !== item?.id && candidate.triageState !== "waiting"
		)
	);

	$effect(() => {
		tab;
		cursor.to(preview?.cursor ?? 0);
	});

	let decidedOn: string | null | undefined;

	$effect(() => {
		const current = cursor.row?.id ?? null;

		if (decidedOn !== undefined && decidedOn !== current) closeFlow();

		decidedOn = current;
	});

	$effect(() => {
		const shown = preview;

		flow = shown?.flow ?? null;
		reason = shown?.reason ?? null;
		note = shown?.note ?? "";
		duplicateOf = shown?.duplicateOf ?? null;
		working = Boolean(shown?.working);
	});

	function closeFlow() {
		flow = null;
		reason = null;
		note = "";
		duplicateOf = null;
	}

	function open(next: TriageFlow) {
		if (readOnly || !item) return;

		flow = flow === next ? null : next;
		localFailure = null;
	}

	async function decide(
		issue: Issue,
		path: "accept" | "decline" | "merge" | "reassign",
		body?: Record<string, unknown>,
		said?: string
	) {
		working = true;
		localFailure = null;

		const outcome = await attempt({
			run: () =>
				api.POST(
					`/workspaces/{workspaceId}/triage/{issueId}/${path}` as
						"/workspaces/{workspaceId}/triage/{issueId}/accept",
					{
						params: { path: { workspaceId: data.workspace.id, issueId: issue.id } },
						body: body as never,
					}
				),
		});

		working = false;

		if (outcome.kind === "refused") {
			localFailure = readTriageFailure(outcome.problem);

			return;
		}

		if (outcome.kind === "unknown") {
			localFailure = { kind: "uncertain" };

			return;
		}

		closeFlow();
		showSuccess(said ?? `${issue.reference} decided`, {
			href: at(`/issues/${issue.reference}`),
		});
		await invalidate(keys.triage(data.workspace.id));
	}

	async function accept() {
		if (!item) return;

		await decide(item, "accept", undefined, `${item.reference} is in ${teamOf(item)?.name ?? "the team"}`);
	}

	async function decline() {
		if (!item || !reason) return;

		await decide(
			item,
			"decline",
			{ reason, ...(note.trim() ? { note: note.trim() } : {}) },
			`Declined ${item.reference}`
		);
	}

	async function merge() {
		if (!item || !duplicateOf) return;

		await decide(
			item,
			"merge",
			{ duplicateOfId: duplicateOf.id },
			`Merged ${item.reference} into ${duplicateOf.reference}`
		);
	}

	async function sendTo(teamId: string, acknowledgeLabelLoss = false) {
		if (!item) return;

		const team = teams.find((candidate) => candidate.id === teamId);

		pendingTeamId = teamId;

		await decide(
			item,
			"reassign",
			{ teamId, expectedVersion: item.version, acknowledgeLabelLoss },
			`Sent ${item.reference} to ${team?.name ?? "the team"}`
		);
	}

	const shortcuts = useShortcuts();

	bindShortcuts({ "triage-close": closeFlow });

	$effect(() => {
		if (readOnly || !item) return;

		const released = [
			shortcuts.register("triage-accept", () => open("accept")),
			shortcuts.register("triage-decline", () => open("decline")),
			shortcuts.register("triage-move", () => open("merge")),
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

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<Zap class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
			<Heading as="h1" class="shrink-0">Triage</Heading>
			<Metadata format="number">{counts.all}</Metadata>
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
							<span class="tabular-nums opacity-70">{counts[slot.value]}</span>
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

	{#if failure}
		<div class="flex-none px-4 pt-3">
			<Notice variant="destructive" title="Couldn’t update triage">
				{triageFailureMessage(failure)}
			</Notice>
		</div>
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
					{shown.length} waiting
				</p>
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

					{#if flow === "accept"}
						<div
							class="floating-panel absolute right-4 bottom-14 left-4 z-50 max-h-[calc(100dvh-12rem)] max-w-130 overflow-y-auto sm:left-7"
							transition:lift
						>
							<div class="flex flex-col gap-3 p-3.5">
								<Eyebrow class="text-ink-600">Accept as issue</Eyebrow>
								<SupportingText size="body">
									{item.reference} joins {teamOf(item)?.name ?? item.teamKey} in
									{item.state.name}. Everything on it stays as it is, and whoever reported it can
									follow along.
								</SupportingText>
								<div class="flex items-center gap-2">
									<div class="flex-1"></div>
									<Button variant="ghost" size="sm" onclick={closeFlow}>Cancel</Button>
									<Button size="sm" disabled={working} onclick={accept}>
										{working ? "Accepting" : `Accept ${item.reference}`}
									</Button>
								</div>
							</div>
						</div>
					{/if}

					{#if flow === "decline"}
						<div
							class="floating-panel absolute right-4 bottom-14 left-4 z-50 max-h-[calc(100dvh-12rem)] max-w-130 overflow-y-auto sm:left-7"
							transition:lift
						>
							<div class="flex flex-col gap-2.5 p-3.5">
								<Eyebrow class="text-ink-600">Decline · pick a reason</Eyebrow>
								<div class="flex flex-col gap-0.5">
									{#each declineReasons as choice (choice.value)}
										<Button
											aria-pressed={reason === choice.value}
											onclick={() => (reason = choice.value)}
											variant="row"
											size="item"
										>
											{choice.label}
										</Button>
									{/each}
								</div>
								<Textarea
									bind:value={note}
									rows={2}
									placeholder="Note to the reporter (optional)"
									variant="compact"
								/>
								<div class="flex items-center gap-2">
									<span class="flex-1 text-sm text-muted-foreground">
										{reason
											? "The reason is kept in its history, and it closes."
											: "Pick a reason first."}
									</span>
									<Button variant="ghost" size="sm" onclick={closeFlow}>Cancel</Button>
									<Button variant="secondary" size="sm" disabled={!reason || working} onclick={decline}>
										{working ? "Declining" : "Decline"}
									</Button>
								</div>
							</div>
						</div>
					{/if}

					{#if flow === "merge"}
						<div
							class="floating-panel absolute right-4 bottom-14 left-4 z-50 max-h-[calc(100dvh-12rem)] max-w-130 overflow-y-auto sm:left-7"
							transition:lift
						>
							<div class="flex flex-col gap-2.5 p-3.5">
								<Eyebrow class="text-ink-600">Mark as duplicate · choose the original</Eyebrow>
								<PropertyPicker
									options={duplicates.slice(0, 80).map((candidate) => ({
										value: candidate.id,
										label: `${candidate.reference} ${candidate.title}`,
										checked: candidate.id === duplicateOf?.id,
									}))}
									placeholder="Search issues…"
									empty="No issue matches that."
									onpick={(id) =>
										(duplicateOf = duplicates.find((candidate) => candidate.id === id) ?? null)}
								>
									{#snippet trigger(props)}
										<Button
											{...props}
											variant="property"
											size="default"
											class="w-full justify-start"
										>
											{#if duplicateOf}
												<StatusIcon category={duplicateOf.state.category} decorative />
												<Metadata format="code">
													{duplicateOf.reference}
												</Metadata>
												<span class="min-w-0 flex-1 truncate">{duplicateOf.title}</span>
											{:else}
												<span class="min-w-0 flex-1 truncate text-muted-foreground">
													Search issues…
												</span>
											{/if}
											<ChevronDown class="size-icon-row text-muted-foreground" aria-hidden="true" />
										</Button>
									{/snippet}
								</PropertyPicker>
								<div class="flex items-center gap-2">
									<span class="flex-1 text-sm text-muted-foreground">
										{duplicateOf
											? `${item.reference} closes as a duplicate and links to ${duplicateOf.reference}.`
											: "Choose the issue this duplicates."}
									</span>
									<Button variant="ghost" size="sm" onclick={closeFlow}>Cancel</Button>
									<Button size="sm" disabled={!duplicateOf || working} onclick={merge}>
										{duplicateOf ? `Merge into ${duplicateOf.reference}` : "Merge"}
									</Button>
								</div>
							</div>
						</div>
					{/if}

					<div
						class="flex h-13 flex-none items-center gap-2 border-t border-line-default px-4 sm:px-7"
					>
						<Button size="sm" disabled={readOnly || working} onclick={() => open("accept")}>
							Accept
							<Kbd class="hidden md:inline-flex" keys="A" tone="inverse" />
						</Button>
						<Button
							variant="secondary"
							size="sm"
							disabled={readOnly || working}
							onclick={() => open("decline")}
						>
							Decline
							<Kbd class="hidden md:inline-flex" keys="D" />
						</Button>
						<Button
							class="hidden md:inline-flex"
							variant="ghost"
							size="sm"
							disabled={readOnly || working}
							onclick={() => open("merge")}
						>
							<Chisel name="branch" />
							Duplicate
							<Kbd class="hidden md:inline-flex" keys="M" />
						</Button>

						<DropdownMenu.Root>
							<DropdownMenu.Trigger disabled={readOnly || working}>
								{#snippet child({ props })}
									<Button {...props} variant="ghost" size="sm" disabled={readOnly || working}>
										<span class="md:hidden">More</span>
										<span class="hidden md:inline">Send to team</span>
										<ChevronDown aria-hidden="true" />
									</Button>
								{/snippet}
							</DropdownMenu.Trigger>
							<DropdownMenu.Content align="start" class="max-h-80 overflow-auto">
								<DropdownMenu.Group>
									<DropdownMenu.Item class="md:hidden" onSelect={() => open("merge")}>
											<Chisel name="branch" /> Duplicate
										</DropdownMenu.Item>
										<DropdownMenu.GroupHeading>Send to team</DropdownMenu.GroupHeading>
										{#each teams.filter((team) => team.id !== item.teamId) as team (team.id)}
											<DropdownMenu.Item onSelect={() => sendTo(team.id)}>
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
