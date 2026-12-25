<script lang="ts">
	import LoadMore from "#lib/components/norn/load-more.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import { countLabel } from "#lib/workspace/navigation.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { keys } from "#lib/api/keys.js";
	import { page } from "$app/state";
	import Bot from "@lucide/svelte/icons/bot";
	import Cog from "@lucide/svelte/icons/cog";
	import ListFilter from "@lucide/svelte/icons/list-filter";
	import Plug from "@lucide/svelte/icons/plug";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { api } from "#lib/api/index.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import {
		actorKindLabels,
		listingOver,
		notificationFailureMessage,
		readNotificationFailure,
		readThread,
		reasonLabels,
		snoozeChoices,
		subjectPath,
		summary,
		threadKey,
		withThread,
		withoutThread,
		type InboxListing,
		type Notification,
		type NotificationFailure,
	} from "#lib/notifications/notifications.js";
	import { onDateAndTime } from "#lib/time.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { inboxPreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import { attempt, type ApiResult, type Outcome } from "#lib/api/attempt.js";
	import type { Page } from "#lib/api/listed.js";
	import { Further } from "#lib/api/further.svelte.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import { Turns } from "#lib/api/turns.js";
	import { useRealtime } from "#lib/realtime/connection.svelte.js";
	import { fewer, useCounts } from "#lib/workspace/counts.svelte.js";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? inboxPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const inboxOf = $derived({ workspaceId: data.workspace.id });
	const slug = $derived(data.workspace.slug);
	const filter = $derived(preview?.filter ?? data.filter);
	const base = $derived<InboxListing>(preview?.listing ?? data.listing);

	const counts = useCounts();
	const realtime = useRealtime();
	const changes = new Tentative<(notifications: Notification[]) => Notification[]>();
	const turns = new Turns();

	let clearing = $state(false);
	let clearingFailure = $state<NotificationFailure | null>(null);
	let threadFailures = $state<Record<string, NotificationFailure>>({});
	let underway = 0;
	let settled = false;

	const failure = $derived<NotificationFailure | null>(preview?.failure ?? clearingFailure);
	const further = new Further<Notification>(() => ({
		source: base,
		scope: filter,
		nextCursor: base.kind === "ready" ? base.nextCursor : undefined,
		read: readPage,
		keyOf: threadKey,
	}));
	const rows = $derived(
		changes
			.over(base)
			.reduce(
				(held, change) => change(held),
				further.after(base.kind === "ready" ? base.notifications : [])
			)
	);
	const listing = $derived(listingOver(base, rows, further.nextCursor, filter));
	const unread = $derived(
		base.kind === "unavailable" ? undefined : (preview?.unread ?? counts.shown.unread)
	);

	const cursor = listCursor(() => ({
		rows,
		keyOf: threadKey,
		hrefOf: (notification) => subjectPath(slug, notification) ?? "",
		open: (notification) => {
			const path = subjectPath(slug, notification);

			if (!path) return;

			opened(notification);
			void goto(path);
		},
	}));

	function marker(notification: Notification) {
		if (notification.actorKind === "agent") return Bot;
		if (notification.actorKind === "token") return Plug;
		if (notification.actorKind === "system") return Cog;

		return null;
	}

	function failureOf(outcome: Outcome<unknown>): NotificationFailure {
		return outcome.kind === "refused"
			? readNotificationFailure(outcome.problem)
			: { kind: "uncertain" };
	}

	function pathOf(notification: Notification) {
		return {
			...inboxOf,
			subjectKind: notification.subjectKind,
			subjectId: notification.subjectId,
		};
	}

	async function perform<T>(asked: {
		turn: string;
		rows: (notifications: Notification[]) => Notification[];
		unread: (count: number) => number;
		run: () => Promise<ApiResult<T>>;
	}): Promise<Outcome<T>> {
		const change = changes.begin(asked.rows);
		const count = counts.begin((held) => ({ ...held, unread: asked.unread(held.unread) }));

		underway += 1;

		const outcome = await turns.take(asked.turn, () => attempt({ run: asked.run }));

		underway -= 1;

		if (outcome.kind === "done") {
			settled = true;
			changes.settle(change, base);
			counts.settle(count);
			further.change(asked.rows);
		} else {
			changes.drop(change);
			counts.drop(count);
		}

		if (underway === 0 && settled) {
			settled = false;
			catchUp();
		}

		return outcome;
	}

	function catchUp() {
		const inbox = keys.inbox(data.workspace.id);

		if (realtime?.connected) realtime.refetch(inbox);
		else void invalidate(inbox);
	}

	async function onThread<T>(
		notification: Notification,
		asked: Omit<Parameters<typeof perform<T>>[0], "turn">
	): Promise<boolean> {
		const thread = threadKey(notification);

		delete threadFailures[thread];

		const outcome = await perform<T>({ ...asked, turn: thread });

		if (outcome.kind !== "done") threadFailures[thread] = failureOf(outcome);

		return outcome.kind === "done";
	}

	function read(notification: Notification, leaving: boolean) {
		const thread = threadKey(notification);

		return onThread(notification, {
			rows: (held) =>
				filter === "unread" && !leaving ? withoutThread(held, thread) : readThread(held, thread),
			unread: fewer,
			run: () =>
				api.POST("/workspaces/{workspaceId}/notifications/{subjectKind}/{subjectId}/read", {
					params: { path: pathOf(notification) },
				}),
		});
	}

	function opened(notification: Notification) {
		if (notification.unreadCount > 0) void read(notification, true);
	}

	function markRead(notification: Notification) {
		void read(notification, false);
		void cursor.reveal();
	}

	async function markAllRead() {
		if (clearing) return;

		clearing = true;
		clearingFailure = null;

		const outcome = await perform({
			turn: "all",
			rows: (held) =>
				filter === "unread" ? [] : held.map((notification) => ({ ...notification, unreadCount: 0 })),
			unread: () => 0,
			run: () =>
				api.POST("/workspaces/{workspaceId}/notifications/read", { params: { path: inboxOf } }),
		});

		clearing = false;

		if (outcome.kind !== "done") clearingFailure = failureOf(outcome);
	}

	async function snooze(notification: Notification, until: string) {
		const counted = notification.unreadCount > 0 ? 1 : 0;
		const hidden = onThread(notification, {
			rows: (held) => withoutThread(held, threadKey(notification)),
			unread: (count) => fewer(count, counted),
			run: () =>
				api.POST("/workspaces/{workspaceId}/notifications/{subjectKind}/{subjectId}/snooze", {
					params: { path: pathOf(notification) },
					body: { until },
				}),
		});

		void cursor.reveal();

		if (await hidden) {
			showSuccess(`Snoozed until ${onDateAndTime(until, data.workspace.timezone)}`, {
				detail: notification.title,
				action: "Undo",
				onaction: () => void wake(notification),
			});
		}
	}

	async function wake(notification: Notification) {
		const counted = notification.unreadCount > 0 ? 1 : 0;
		const outcome = await perform({
			turn: threadKey(notification),
			rows: (held) => withThread(held, notification),
			unread: (count) => count + counted,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/notifications/{subjectKind}/{subjectId}/snooze", {
					params: { path: pathOf(notification) },
				}),
		});

		if (outcome.kind !== "done") {
			showFailure(`${notification.title} is still snoozed`, {
				detail: notificationFailureMessage(failureOf(outcome)),
			});
		}
	}

	async function readPage(after: string): Promise<Page<Notification> | null> {
		const outcome = await attempt({
			run: () =>
				api.GET("/workspaces/{workspaceId}/notifications", {
					params: { path: inboxOf, query: { filter, cursor: after } },
				}),
		});

		return outcome.kind === "done"
			? { rows: outcome.value.notifications, nextCursor: outcome.value.nextCursor }
			: null;
	}
</script>

<svelte:head><title>Inbox · {data.workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<Chisel name="inbox" class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
			<Heading as="h1" class="shrink-0">Inbox</Heading>
			{#if unread}
				<Metadata size="label" format="number" class="min-w-0 truncate">{countLabel(unread)} unread</Metadata>
			{/if}
			{#if listing.kind !== "caught_up"}
				<div class="ml-auto flex shrink-0 items-center gap-1">
					<Button
						href={workspacePath(slug, `/inbox?filter=${filter === "unread" ? "all" : "unread"}`)}
						variant="ghost"
						size="toolbar"
						title={filter === "unread" ? "Show read notifications" : "Show unread only"}
						aria-current={filter === "unread" ? "true" : undefined}
					>
						<ListFilter class="sm:hidden" aria-hidden="true" />
						<span class="max-sm:sr-only">{filter === "unread" ? "Show read notifications" : "Show unread only"}</span>
					</Button>
					<Button
						variant="secondary"
						size="sm"
						loading={clearing}
						disabled={!unread}
						onclick={markAllRead}
					>
						Mark all read
					</Button>
				</div>
			{/if}
		</PageBar>
	</div>

	<div class="flex-1 overflow-auto">
		<div class="mx-auto max-w-page px-2 py-2 pb-[calc(--spacing(10)+env(safe-area-inset-bottom))]">

			{#if failure}
				<div class="px-4 pt-3">
					<Notice variant="destructive" title="Couldn’t mark everything read">
						{notificationFailureMessage(failure)}
					</Notice>
				</div>
			{/if}

			{#if listing.kind === "loading"}
				<Skeleton class="m-4 h-40" aria-busy="true" />
			{:else if listing.kind === "unavailable"}
				<div class="flex flex-col items-start gap-3 p-6">
					<LoadFailure resource="your inbox" retry />
				</div>
			{:else if listing.kind === "caught_up"}
				<Empty.Root>
					<Illustration subject="complete" />
					<Empty.Header>
						<Empty.Title>You’re caught up</Empty.Title>
						<Empty.Description>
							You have no unread notifications.
						</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<Button href={workspacePath(slug, "/inbox?filter=all")} variant="secondary" size="sm">
							Show read notifications
						</Button>
					</Empty.Content>
				</Empty.Root>
			{:else if listing.kind === "empty"}
				<Empty.Root>
					<Illustration subject="inbox" />
					<Empty.Header>
						<Empty.Title>Your inbox is empty</Empty.Title>
						<Empty.Description>
							Assignments, mentions and updates to issues you follow appear here.
						</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<Button href={workspacePath(slug, "/my-tasks")} variant="secondary" size="sm">
							Open My tasks
						</Button>
					</Empty.Content>
				</Empty.Root>
			{:else}
				<ul>
					{#each listing.notifications as notification (threadKey(notification))}
						{@const Marker = marker(notification)}
						{@const path = subjectPath(slug, notification)}
						{@const snoozed = notification.snoozedUntil}
						{@const refused = threadFailures[threadKey(notification)]}
						<li class="cursor-row rounded-md px-2 py-1 motion-row hover:bg-surface-hover" {...cursor.props(notification)}>
							<div class="flex items-center gap-2 py-1 sm:pr-2">
								<svelte:element
									this={path ? "a" : "div"}
									href={path ?? undefined}
									data-row-anchor
									tabindex={path ? undefined : -1}
									role={path ? undefined : "group"}
									onclick={path ? () => opened(notification) : undefined}
									class="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-0.5 py-1.5 pl-1 max-sm:grid max-sm:grid-cols-[6px_minmax(0,1fr)] max-sm:[&_time]:col-start-2 focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring"
								>
									<span
										class="size-1.5 shrink-0 rounded-full {notification.unreadCount > 0
											? 'bg-thread'
											: 'bg-transparent'}"
										aria-hidden="true"
									></span>
									<span class="flex min-w-0 flex-1 flex-col gap-0.5">
										<span class="flex min-w-0 items-center gap-2">
											{#if notification.reference}
												<span class="shrink-0 tabular-nums text-sm text-muted-foreground">
													{notification.reference}
												</span>
											{/if}
											<span
												class="min-w-0 truncate text-issue {notification.unreadCount >
												0
													? 'font-medium text-ink-900'
													: 'text-ink-600'}"
											>
												{notification.title}
											</span>
										</span>
										<span class="flex min-w-0 items-center gap-1.5 text-sm text-muted-foreground">
											{#if Marker}
												<Marker
													class="size-3 shrink-0"
													aria-label={actorKindLabels[notification.actorKind]}
												/>
											{/if}
											<span class="min-w-0 truncate">{summary(notification)}</span>
										</span>
										<span class="sr-only">{reasonLabels[notification.reason]}</span>
									</span>
									<time class="shrink-0 text-xs tabular-nums text-muted-foreground" datetime={snoozed ?? notification.lastEventAt}>
										{#if snoozed}
											Until {onDateAndTime(snoozed, data.workspace.timezone)}
										{:else}
											{onDateAndTime(notification.lastEventAt, data.workspace.timezone)}
										{/if}
									</time>
								</svelte:element>
								<DropdownMenu.Root>
									<DropdownMenu.Trigger>
										{#snippet child({ props })}
											<Button {...props} variant="ghost" size="icon-sm" aria-label="Actions for {notification.title}">
												<Chisel name="more" />
											</Button>
										{/snippet}
									</DropdownMenu.Trigger>
									<DropdownMenu.Content align="end">
										<DropdownMenu.Item disabled={notification.unreadCount === 0} onSelect={() => markRead(notification)}>
											Mark read
										</DropdownMenu.Item>
										<DropdownMenu.Separator />
										<DropdownMenu.Group>
											<DropdownMenu.GroupHeading>Snooze</DropdownMenu.GroupHeading>
											{#each snoozeChoices(new Date().toISOString(), data.workspace.timezone) as choice (choice.label)}
												<DropdownMenu.Item onSelect={() => snooze(notification, choice.until)}>
													<span class="flex-1">{choice.label}</span>
													<Metadata format="number">
														{onDateAndTime(choice.until, data.workspace.timezone)}
													</Metadata>
												</DropdownMenu.Item>
											{/each}
										</DropdownMenu.Group>
									</DropdownMenu.Content>
								</DropdownMenu.Root>
							</div>
							{#if refused}
								<p role="alert" class="pb-1.5 pl-5.5 text-sm text-destructive">
									{notificationFailureMessage(refused)}
								</p>
							{/if}
						</li>
					{/each}
				</ul>

				{#if listing.nextCursor}
					<LoadMore loading={further.loading} failed={further.failed} onmore={() => further.more()} />
				{/if}
			{/if}
		</div>
	</div>

	<ShortcutBar ids={["cursor-down", "cursor-open", "issue-new", "search", "help"]} />
</div>
