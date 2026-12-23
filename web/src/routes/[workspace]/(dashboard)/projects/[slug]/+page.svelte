<script lang="ts">
	import { referenceColumns } from "#lib/components/norn/work-row.js";
	import MemberRow from "#lib/components/norn/member-row.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import ActivityFeedView from "#lib/activity/activity-feed.svelte";
	import type { ActivityEvent, ActivityFeed } from "#lib/activity/activity.js";
	import { goto, invalidate } from "$app/navigation";
	import { keys } from "#lib/api/keys.js";
	import { page } from "$app/state";
	import CircleCheck from "@lucide/svelte/icons/circle-check";
	import CircleX from "@lucide/svelte/icons/circle-x";
	import EyeOff from "@lucide/svelte/icons/eye-off";
	import ArrowLeft from "@lucide/svelte/icons/arrow-left";
	import Target from "@lucide/svelte/icons/target";
	import X from "@lucide/svelte/icons/x";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import LinkedDocs from "#lib/docs/linked-docs.svelte";
	import { docsPath, type DocBacklinks } from "#lib/docs/docs.js";
	import MemoryRow from "#lib/memories/memory-row.svelte";
	import { memoriesPath, type ProjectMemories } from "#lib/memories/memories.js";
	import IssueRow from "#lib/components/norn/issue-row.svelte";
	import { cn } from "#lib/utils.js";
	import ProjectDetailsForm from "#lib/projects/project-details-form.svelte";
	import ProjectPanel from "#lib/projects/project-panel.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import ScopeBar from "#lib/projects/scope-bar.svelte";
	import StandingBadge from "#lib/projects/standing-badge.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import { api } from "#lib/api/index.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import { bindShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { nthState, statusIndexOf } from "#lib/issues/set-status.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { issuePageSize } from "#lib/issues/filter.js";
	import type { Issue } from "#lib/issues/issues.js";
	import {
		groupByCategory,
		healthLabel,
		projectRefusal,
		projectStates,
		projectStanding,
		projectsPath,
		stateLabel,
		targetLine,
		type ProjectDetail,
		type ProjectLink,
		type ProjectMember,
		type ProjectRefusal,
		type ProjectState,
	} from "#lib/projects/projects.js";
	import { categoryLabels } from "#lib/team/states.js";
	import { memberName, searchDebounceMs, type Membership } from "#lib/workspace/members.js";
	import { onDate, onDateAndTime } from "#lib/time.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { projectPreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import { attempt, type ApiResult } from "#lib/api/attempt.js";
	import { cursorOf, rowsOf, taken, type Listed } from "#lib/api/listed.js";
	import { Further } from "#lib/api/further.svelte.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import { Turns } from "#lib/api/turns.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import LoadMore from "#lib/components/norn/load-more.svelte";
	import { StatusMoves } from "#lib/issues/status-moves.svelte.js";
	import type { ProjectDetailsInput } from "#lib/projects/project-details-schema.js";
	import type { ProjectLinkInput } from "#lib/projects/project-link-schema.js";
	import ProjectStatusForm from "#lib/projects/project-status-form.svelte";
	import type { ProjectStatusInput } from "#lib/projects/project-status-schema.js";
	import { useRealtime } from "#lib/realtime/connection.svelte.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { copyText } from "#lib/clipboard.js";
	import type { ColumnPaging } from "#lib/issues/paging.js";

	let { data }: PageProps = $props();

	type ReadyDetail = Extract<ProjectDetail, { kind: "ready" }>;
	type Change = (detail: ReadyDetail) => ReadyDetail;
	type Section = "state" | "members" | "links" | "archive";

	const slug = $derived(data.workspace.slug);
	const realtime = useRealtime();

	const preview = $derived(
		import.meta.env.DEV
			? projectPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);
	const base = $derived(preview?.detail ?? data.detail);
	const changes = new Tentative<Change>();
	const detail = $derived.by((): ProjectDetail => {
		if (base.kind !== "ready") return base;

		return changes.over(base).reduce((held, change) => change(held), base);
	});
	const progress = $derived(preview?.progress ?? data.progress);

	const ready = $derived(detail.kind === "ready" ? detail : null);
	const project = $derived(ready?.project ?? null);
	const linkedDocs = $derived<DocBacklinks>(ready ? ready.docs : { kind: "unavailable" });
	const projectMemories = $derived<ProjectMemories>(ready ? ready.memories : { kind: "unavailable" });
	const settled = $derived(
		project
			? project.archived || project.state === "completed" || project.state === "cancelled"
			: false
	);

	const listing = $derived<Listed<Issue>>(ready?.rows ?? { kind: "loading" });
	const further = new Further<Issue>(() => ({
		source: base,
		scope: ready?.project.id ?? "",
		nextCursor: cursorOf(listing),
		read: async (at) => {
			const outcome = await attempt({
				run: () =>
					api.GET("/workspaces/{workspaceId}/issues", {
						params: {
							path: { workspaceId: data.workspace.id },
							query: { projectId: project?.id, limit: issuePageSize, cursor: at },
						},
					}),
			});

			return outcome.kind === "done"
				? { rows: outcome.value.issues, nextCursor: outcome.value.nextCursor }
				: null;
		},
		keyOf: (issue) => issue.id,
	}));
	const moves = new StatusMoves(() => ({
		workspaceId: data.workspace.id,
		loaded: base,
		hrefOf: (issue) => workspacePath(slug, `/issues/${issue.reference}`),
		catchUp: () => {
			if (realtime?.connected) realtime.refetch(keys.issues(data.workspace.id));
			else void invalidate(keys.issues(data.workspace.id));
		},
	}));
	const loaded = $derived(moves.over(further.after(rowsOf(listing))));
	const paging = $derived<ColumnPaging>(
		preview?.paging ??
			(further.loading
				? { kind: "loading" }
				: further.failed
					? { kind: "unavailable" }
					: { kind: "idle" })
	);
	const groups = $derived(groupByCategory(loaded));

	const rows = $derived(groups.flatMap((group) => group.issues));

	const cursor = listCursor(() => ({
		rows,
		open: (issue) => void goto(workspacePath(slug, `/issues/${issue.reference}`)),
	}));

	bindShortcuts({
		"status-set": (binding) => moveStatus(statusIndexOf(binding)),
	});

	function moveStatus(nth: number) {
		const issue = cursor.row;
		const state = issue && nthState(data.states, issue.teamId, nth);

		if (issue && state) void moves.move(issue, state);
	}

	const members = $derived(ready?.members ?? []);
	const links = $derived(ready?.links ?? []);
	// svelte-ignore state_referenced_locally
	let editing = $state(Boolean(preview?.editing));
	let unsaved = $state(false);
	const latest = $derived(ready?.updates[0] ?? null);
	const earlier = $derived(ready?.updates.slice(1) ?? []);
	const posting = $derived(page.url.searchParams.has("status"));

	const pending = new Pending();
	const turns = new Turns();
	let failures = $state.raw<Partial<Record<Section, string>>>({});
	let confirmingRemoval = $state(false);
	let confirmingDiscard = $state(false);

	let candidateQuery = $state("");
	let candidates = $state<Listed<Membership>>({ kind: "empty" });
	const offered = $derived(
		rowsOf(candidates).filter(
			(candidate) => !members.some((member) => member.accountId === candidate.accountId)
		)
	);
	let candidateDebounce: ReturnType<typeof setTimeout> | undefined;

	$effect(() => () => clearTimeout(candidateDebounce));

	function dismiss() {
		const next = new URL(page.url.href);
		next.searchParams.delete("status");
		goto(next, { replace: true, reset: false });
	}

	const activityPages = new Further<ActivityEvent>(() => {
		const feed = ready?.activity;

		return {
			source: base,
			scope: ready?.project.id ?? "",
			nextCursor: feed?.kind === "ready" ? feed.nextCursor : undefined,
			read: async (at) => {
				const outcome = await attempt({
					run: () =>
						api.GET("/workspaces/{workspaceId}/projects/{projectId}/activity", {
							params: {
								path: { workspaceId: data.workspace.id, projectId: ready?.project.id ?? "" },
								query: { cursor: at },
							},
						}),
				});

				return outcome.kind === "done"
					? { rows: outcome.value.events, nextCursor: outcome.value.nextCursor }
					: null;
			},
			keyOf: (event) => event.id,
		};
	});

	const activity = $derived.by((): ActivityFeed => {
		const feed = ready?.activity ?? { kind: "loading" as const };

		return feed.kind === "ready"
			? {
					kind: "ready",
					events: activityPages.after(feed.events),
					nextCursor: activityPages.nextCursor,
				}
			: feed;
	});

	function when(instant: string): string {
		return onDateAndTime(instant, data.workspace.timezone);
	}

	function accept(change: Change) {
		changes.settle(changes.begin(change), base);
	}

	async function act<T>(
		section: Section,
		change: Change,
		run: () => Promise<ApiResult<T>>,
		refreshed: string = keys.page(page.route.id)
	): Promise<string | null> {
		const id = changes.begin(change);

		failures = { ...failures, [section]: undefined };

		const outcome = await turns.take(section, () => attempt({ run }));

		if (outcome.kind === "done") {
			changes.settle(id, base);
			void invalidate(refreshed);

			return null;
		}

		changes.drop(id);

		const { line } = projectRefusal(outcome);

		failures = { ...failures, [section]: line };

		return line;
	}

	async function postStatus(input: ProjectStatusInput): Promise<ProjectRefusal | null> {
		if (!project) return null;

		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/projects/{projectId}/status", {
					params: { path: { workspaceId: data.workspace.id, projectId: project.id } },
					body: input,
				}),
		});

		if (outcome.kind !== "done") return projectRefusal(outcome);

		accept((held) => ({
			...held,
			project: { ...held.project, health: outcome.value.health },
			updates: [outcome.value, ...held.updates],
		}));
		dismiss();
		void invalidate(keys.projects(data.workspace.id));

		return null;
	}

	async function pinLink(input: ProjectLinkInput): Promise<ProjectRefusal | null> {
		if (!project) return null;

		failures = { ...failures, links: undefined };

		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/projects/{projectId}/links", {
					params: { path: { workspaceId: data.workspace.id, projectId: project.id } },
					body: input,
				}),
		});

		if (outcome.kind !== "done") return projectRefusal(outcome);

		accept((held) => ({ ...held, links: [...held.links, outcome.value] }));
		void invalidate(keys.page(page.route.id));

		return null;
	}

	async function unpinLink(link: ProjectLink) {
		if (!project) return;

		const failure = await act(
			"links",
			(held) => ({ ...held, links: held.links.filter((each) => each.id !== link.id) }),
			() =>
				api.DELETE("/workspaces/{workspaceId}/projects/{projectId}/links/{linkId}", {
					params: {
						path: { workspaceId: data.workspace.id, projectId: project.id, linkId: link.id },
					},
				})
		);

		if (failure) return;

		showSuccess(`Unpinned ${link.label}`, {
			action: "Undo",
			onaction: async () => {
				const refusal = await pinLink({ label: link.label, url: link.url });

				if (refusal) failures = { ...failures, links: refusal.line };
			},
		});
	}

	async function saveDetails(input: ProjectDetailsInput): Promise<ProjectRefusal | null> {
		if (!project) return null;

		const outcome = await pending.once("details", () =>
			attempt({
				run: () =>
					api.PATCH("/workspaces/{workspaceId}/projects/{projectId}", {
						params: { path: { workspaceId: data.workspace.id, projectId: project.id } },
						body: {
							name: input.name,
							description: input.description,
							agentInstructions: input.agentInstructions,
							...(input.targetOn ? { targetOn: input.targetOn } : {}),
							...(input.leadAccountId ? { leadAccountId: input.leadAccountId } : {}),
							...(input.teamIds.join() !== (project.teamIds ?? []).join()
								? { teamIds: input.teamIds }
								: {}),
							clear: [
								...(input.targetOn ? [] : (["targetOn"] as const)),
								...(input.leadAccountId ? [] : (["lead"] as const)),
							],
						},
					}),
			})
		);

		if (!outcome) return null;
		if (outcome.kind !== "done") return projectRefusal(outcome);

		const saved = outcome.value;

		accept((held) => ({
			...held,
			project: { ...saved, health: saved.health ?? held.project.health },
		}));
		closeEditing();
		showSuccess(`Saved ${saved.name}`);
		void invalidate(keys.projects(data.workspace.id));

		return null;
	}

	function closeEditing() {
		editing = false;
		unsaved = false;
	}

	async function setState(next: ProjectState): Promise<string | null> {
		if (!project || project.state === next) return null;

		const before = project.state;
		const failure = await act(
			"state",
			(held) => ({ ...held, project: { ...held.project, state: next } }),
			() =>
				api.PATCH("/workspaces/{workspaceId}/projects/{projectId}", {
					params: { path: { workspaceId: data.workspace.id, projectId: project.id } },
					body: { state: next },
				}),
			keys.projects(data.workspace.id)
		);

		if (!failure) {
			showSuccess(`Moved ${project.name} to ${stateLabel(next)}`, {
				action: "Undo",
				onaction: () => void setState(before),
			});
		}

		return failure;
	}

	async function settle(next: ProjectState) {
		const failure = await setState(next);

		if (failure) showFailure(failure);
	}

	async function copyLink() {
		if (!project) return;

		await copyText(
			`${page.url.origin}${workspacePath(slug, `/projects/${project.slug}`)}`,
			`Copied link to ${project.name}`
		);
	}

	async function setArchived(archive: boolean) {
		if (!project) return;

		const failure = await act(
			"archive",
			(held) => ({ ...held, project: { ...held.project, archived: archive } }),
			() =>
				api.POST(
					archive
						? "/workspaces/{workspaceId}/projects/{projectId}/archive"
						: "/workspaces/{workspaceId}/projects/{projectId}/unarchive",
					{ params: { path: { workspaceId: data.workspace.id, projectId: project.id } } }
				),
			keys.projects(data.workspace.id)
		);

		if (failure) return;

		showSuccess(archive ? `Archived ${project.name}` : `Brought back ${project.name}`, {
			action: "Undo",
			onaction: () => void setArchived(!archive),
		});
	}

	async function remove(): Promise<string | null> {
		if (!project) return null;

		const { id, name } = project;
		const outcome = await attempt({
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/projects/{projectId}", {
					params: { path: { workspaceId: data.workspace.id, projectId: id } },
				}),
		});

		if (outcome.kind !== "done") return projectRefusal(outcome).line;

		await goto(projectsPath(slug));
		void invalidate(keys.projects(data.workspace.id));
		showSuccess(`Deleted ${name}`);

		return null;
	}

	async function findCandidates(query: string) {
		if (!project || !query) {
			candidates = { kind: "empty" };

			return;
		}

		candidates = { kind: "loading" };

		const outcome = await attempt({
			run: () =>
				api.GET("/workspaces/{workspaceId}/members", {
					params: { path: { workspaceId: data.workspace.id }, query: { query, limit: 8 } },
				}),
		});

		if (candidateQuery !== query) return;

		if (outcome.kind !== "done") {
			candidates = { kind: "unavailable" };

			return;
		}

		candidates = taken(outcome.value.members, true);
	}

	function searchCandidates(value: string) {
		candidateQuery = value;
		clearTimeout(candidateDebounce);
		candidateDebounce = setTimeout(() => findCandidates(value), searchDebounceMs);
	}

	async function addMember(candidate: Membership) {
		if (!project) return;

		const { accountId } = candidate;

		await act(
			"members",
			(held) => ({
				...held,
				members: [
					...held.members.filter((member) => member.accountId !== accountId),
					{
						projectId: held.project.id,
						accountId,
						displayName: memberName(candidate),
						email: candidate.email ?? "",
						createdAt: data.now,
					},
				],
			}),
			() =>
				api.POST("/workspaces/{workspaceId}/projects/{projectId}/members", {
					params: { path: { workspaceId: data.workspace.id, projectId: project.id } },
					body: { accountId },
				})
		);
	}

	async function removeMember(member: ProjectMember) {
		if (!project) return;

		const failure = await act(
			"members",
			(held) => ({
				...held,
				members: held.members.filter((each) => each.accountId !== member.accountId),
			}),
			() =>
				api.DELETE("/workspaces/{workspaceId}/projects/{projectId}/members/{accountId}", {
					params: {
						path: {
							workspaceId: data.workspace.id,
							projectId: project.id,
							accountId: member.accountId,
						},
					},
				})
		);

		if (failure) return;

		showSuccess(`Took ${member.displayName} off ${project.name}`, {
			action: "Undo",
			onaction: () => void restoreMember(member),
		});
	}

	async function restoreMember(member: ProjectMember) {
		if (!project) return;

		await act(
			"members",
			(held) => ({ ...held, members: [...held.members, member] }),
			() =>
				api.POST("/workspaces/{workspaceId}/projects/{projectId}/members", {
					params: { path: { workspaceId: data.workspace.id, projectId: project.id } },
					body: { accountId: member.accountId },
				})
		);
	}
</script>

{#snippet failed(section: Section)}
	{#if failures[section]}
		<p role="alert" class="text-sm text-destructive">{failures[section]}</p>
	{/if}
{/snippet}

<svelte:head>
	<title>{project ? project.name : "Project"} · {data.workspace.name} · Norn</title>
</svelte:head>

<div class="@container/project flex min-h-0 min-w-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<Target class="hidden size-icon-toolbar shrink-0 text-muted-foreground @min-[46rem]/project:block" aria-hidden="true" />
			<Button href={projectsPath(slug)} variant="ghost" size="toolbar" title="Projects">
				<ArrowLeft class="@min-[46rem]/project:hidden" aria-hidden="true" />
				<span class="@max-[46rem]/project:sr-only">Projects</span>
			</Button>
			{#if !project}
				<h1 class="sr-only">Project details</h1>
			{:else}
				<span class="hidden text-md text-muted-foreground @min-[46rem]/project:block" aria-hidden="true">/</span>
				<Heading as="h1" class="min-w-0 truncate">
					{project.name}
				</Heading>
				<StandingBadge standing={projectStanding(project)} class="hidden @min-[46rem]/project:inline-flex" />
				<span class="hidden h-3.5 w-px bg-line-default @min-[46rem]/project:block" aria-hidden="true"></span>
				<span
					class={cn(
						"hidden tabular-nums text-xs whitespace-nowrap @min-[46rem]/project:block",
						projectStanding(project) === "at_risk" ? "text-warning" : "text-muted-foreground"
					)}
				>
					{targetLine(project, data.now, data.workspace.timezone)}
				</span>
				<span class="ml-auto flex shrink-0 items-center gap-2">
					{#if editing}
						{#if unsaved}
							<span class="caption text-warning @max-[46rem]/project:sr-only">Unsaved</span>
						{/if}
						<Button
							variant="ghost"
							size="sm"
							disabled={pending.busy("details")}
							onclick={() => (unsaved ? (confirmingDiscard = true) : closeEditing())}
						>
							Cancel
						</Button>
						<Button type="submit" form="project-details-form" size="sm" loading={pending.busy("details")}>
							Save changes
						</Button>
					{:else}
						<Button
							variant="ghost"
							size="sm"
							disabled={settled}
							onclick={() => (editing = true)}
						>
							<Chisel name="edit" />
							Edit
						</Button>
						<DropdownMenu.Root>
							<DropdownMenu.Trigger>
								{#snippet child({ props })}
									<Button
										{...props}
										variant="outline"
										size="icon-sm"
										aria-label="Project actions"
									>
										<Chisel name="more" />
									</Button>
								{/snippet}
							</DropdownMenu.Trigger>
							<DropdownMenu.Content align="end" class="w-53">
								<DropdownMenu.Item
									disabled={settled}
									onSelect={() => (editing = true)}
								>
									<Chisel name="edit" />
									Edit details
								</DropdownMenu.Item>
								<DropdownMenu.Item>
									{#snippet child({ props })}
										<a href={workspacePath(slug, `/issues?project=${project.id}`)} {...props}>
											<Chisel name="add" />
											Add issues
										</a>
									{/snippet}
								</DropdownMenu.Item>
								<DropdownMenu.Item onSelect={copyLink}>
									<Chisel name="link" />
									Copy project link
								</DropdownMenu.Item>
								<DropdownMenu.Separator />
								<DropdownMenu.Item
									disabled={project.archived || project.state === "completed"}
									onSelect={() => settle("completed")}
								>
									<CircleCheck aria-hidden="true" />
									Mark completed
								</DropdownMenu.Item>
								<DropdownMenu.Item
									variant="destructive"
									disabled={project.archived || project.state === "cancelled"}
									onSelect={() => settle("cancelled")}
								>
									<CircleX aria-hidden="true" />
									Cancel project
								</DropdownMenu.Item>
							</DropdownMenu.Content>
						</DropdownMenu.Root>
					{/if}
				</span>
			{/if}
		</PageBar>
	</div>

	{#if project && progress}
		<div
			class="flex flex-none flex-wrap items-center gap-x-4 gap-y-2 border-b border-line-subtle px-4 py-2"
		>
			<ScopeBar {progress} class="w-full max-w-105 @min-[46rem]/project:w-auto @min-[46rem]/project:flex-1" />
			<Metadata class="@min-[46rem]/project:hidden">{targetLine(project, data.now, data.workspace.timezone)}</Metadata>
			<StandingBadge standing={projectStanding(project)} class="@min-[46rem]/project:hidden" />
		</div>
	{/if}

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "overview" })}
		>
			<div class="flex min-w-0 flex-1 flex-col gap-6">
			{#if detail.kind === "loading"}
				<Skeleton class="h-40" aria-busy="true" />
			{:else if detail.kind === "not_found"}
				<div class="flex flex-col gap-2">
					<Heading size="label">Project unavailable</Heading>
					<SupportingText>
						There is no project at this address in {data.workspace.name}.
					</SupportingText>
					<div>
						<Button variant="secondary" size="sm" href={projectsPath(slug)}>All projects</Button>
					</div>
				</div>
			{:else if detail.kind === "unavailable" || !project}
				<LoadFailure resource="this project" retry />
			{:else}
				{#if project.archived}
					<Notice variant="warning" title="This project is archived">
						It stays readable and its issues are untouched. Nothing about it can change until it
						is brought back.
						{#snippet actions()}
							<Button
								variant="secondary"
								size="sm"
								onclick={() => setArchived(false)}
							>
								Bring it back
							</Button>
						{/snippet}
					</Notice>
				{/if}

				{#if editing}
					<ProjectDetailsForm
						{project}
						members={preview?.people ?? data.members}
						teams={data.teams ?? []}
						locked={pending.busy("details")}
						onsave={saveDetails}
						ondirty={(value) => (unsaved = value)}
					/>
				{:else if project.description}
					<div class="flex flex-col gap-2">
						<p class="text-sm leading-normal whitespace-pre-line text-muted-foreground text-pretty">
							{project.description}
						</p>
					</div>
				{/if}

				{#if project.concealedWork}
					<Alert.Root>
						<EyeOff aria-hidden="true" />
						<Alert.Title>Some of this work is not yours to see</Alert.Title>
						<Alert.Description>
							This project also draws on a team you are not on, so the progress and the issues
							below cover your teams only.
						</Alert.Description>
					</Alert.Root>
				{/if}

				<section class="flex flex-col gap-2">
					<div class="flex items-baseline justify-between gap-2">
						<Eyebrow class="text-ink-600">Status</Eyebrow>
						{#if !project.archived && !posting}
							<Button variant="ghost" size="sm" href="{page.url.pathname}?status">
								Post an update
							</Button>
						{/if}
					</div>

					{#if posting}
						<ProjectStatusForm onpost={postStatus} oncancel={dismiss} />
					{/if}

					{#if latest}
						<div class="flex flex-col gap-1.5 rounded-lg border border-line-subtle p-3">
							<div class="flex items-center gap-2">
								<Tag
									name={healthLabel(latest.health)}
									color={latest.health === "on_track" ? "cyan" : "orchid"}
								/>
								<Metadata size="label">
									{latest.authorName || "Someone"} · {onDate(
										latest.createdAt,
										data.workspace.timezone
									)}
								</Metadata>
							</div>
							<p class="text-md leading-normal text-ink-900 text-pretty">{latest.body}</p>
						</div>
					{:else if !posting}
						<SupportingText>
							Nobody has said how this is going yet. A percentage never says whether something is
							in trouble.
						</SupportingText>
					{/if}

					{#if earlier.length > 0}
						<RowGroup as="ul">
							{#each earlier as update (update.id)}
								<li class="flex flex-col gap-1 p-3">
									<div class="flex items-center gap-2">
										<Metadata>{healthLabel(update.health)}</Metadata>
										<Metadata>
											{update.authorName || "Someone"} · {onDate(
												update.createdAt,
												data.workspace.timezone
											)}
										</Metadata>
									</div>
									<SupportingText>
										{update.body}
									</SupportingText>
								</li>
							{/each}
						</RowGroup>
					{/if}
				</section>

				<section class="flex flex-col gap-2" style="--reference-width: {referenceColumns(rows)}ch">
					<div class="flex items-baseline justify-between gap-2">
						<Eyebrow class="text-ink-600">Issues</Eyebrow>
						{#if groups.length > 0}
							<Button
								variant="ghost"
								size="sm"
								href={workspacePath(slug, `/issues?project=${project.id}`)}
							>
								Open in issues
							</Button>
						{/if}
					</div>
					{#if listing.kind === "unavailable"}
						<div class="flex flex-col items-start gap-3">
							<LoadFailure resource="this project's issues" retry />
						</div>
					{:else if groups.length === 0}
						<Empty.Root>
							<Illustration subject="waiting" />
							<Empty.Header>
								<Empty.Title>No issues in this project</Empty.Title>
								<Empty.Description>
									Add existing issues from the list, or create the first one. The description above
									is enough to start.
								</Empty.Description>
							</Empty.Header>
							<Empty.Content>
								<Button
									variant="secondary"
									size="sm"
									href={workspacePath(slug, `/issues?project=${project.id}`)}
								>
									Add issues
								</Button>
							</Empty.Content>
						</Empty.Root>
					{:else}
						{#each groups as group (group.category)}
							<div class="flex flex-col">
								<div class="flex items-center gap-2 py-1.5">
									<StatusIcon category={group.category} decorative />
									<span class="text-sm text-ink-900">{categoryLabels[group.category]}</span>
									<Metadata format="number">
										{group.issues.length}
									</Metadata>
								</div>
								<ul class="flex flex-col">
									{#each group.issues as issue (issue.id)}
										<li>
											<IssueRow
												nested
												{issue}
												href={workspacePath(slug, `/issues/${issue.reference}`)}
												now={data.now}
												timezone={data.workspace.timezone}
												cursor={cursor.holds(issue)}
											/>
										</li>
									{/each}
								</ul>
							</div>
						{/each}
					{/if}

					{#if further.nextCursor}
						<LoadMore
							loading={paging.kind === "loading"}
							failed={paging.kind === "unavailable"}
							onmore={() => further.more()}
						/>
					{/if}
				</section>
				<section class="flex flex-col gap-2">
					<Eyebrow class="text-ink-600">Where it stands</Eyebrow>
					<div class="flex flex-col gap-1.5">
						<span class="text-sm text-ink-900" id="project-state-label">State</span>
						<Select.Root
							type="single"
							value={project.state}
							onValueChange={(value) => setState(value as ProjectState)}
							disabled={project.archived}
						>
							<Select.Trigger aria-labelledby="project-state-label">
								{stateLabel(project.state)}
							</Select.Trigger>
							<Select.Content>
								{#each projectStates as option (option)}
									<Select.Item value={option}>{stateLabel(option)}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
						{@render failed("state")}
					</div>
				</section>

				<section class="flex flex-col gap-2">
					<Eyebrow class="text-ink-600">Members</Eyebrow>
					{#if members.length === 0}
						<SupportingText>
							Nobody is on this project yet. Project members are separate from the teams the work
							comes from.
						</SupportingText>
					{:else}
						<RowGroup as="ul">
							{#each members as member (member.accountId)}
								<MemberRow accountId={member.accountId} name={member.displayName} email={member.email}>
									<Button
										variant="ghost"
										size="icon-sm"
										disabled={project.archived}
										aria-label="Take {member.displayName} off {project.name}"
										onclick={() => removeMember(member)}
									>
										<X aria-hidden="true" />
									</Button>
								</MemberRow>
							{/each}
						</RowGroup>
					{/if}

					{#if !project.archived}
						{@render failed("members")}
						<div class="flex flex-col gap-2" role="search">
							<label for="project-member-search" class="text-sm font-medium text-ink-900">
								Add someone
							</label>
							<Input
								id="project-member-search"
								type="search"
								enterkeyhint="search"
								autocapitalize="none"
								spellcheck="false"
								placeholder="Search {data.workspace.name} by name or email"
								value={candidateQuery}
								oninput={(event) => searchCandidates(event.currentTarget.value)}
							/>
							{#if candidates.kind === "loading"}
								<SupportingText>Looking…</SupportingText>
							{:else if candidates.kind === "unavailable"}
								<SupportingText>
									We could not search just now. Nothing changed &mdash; try again.
								</SupportingText>
							{:else if candidates.kind === "no_matches"}
								<SupportingText>
									Nobody in {data.workspace.name} matches that, or they are already here.
								</SupportingText>
							{:else if candidates.kind === "ready"}
								<RowGroup as="ul">
									{#each offered as candidate (candidate.accountId)}
										<li>
											<Button
												variant="ghost"
												size="option"
												onclick={() => addMember(candidate)}
											>
												<PersonAvatar
													accountId={candidate.accountId}
													name={memberName(candidate)}
													size="sm"
												/>
												<span class="min-w-0 flex-1 truncate text-left text-md text-ink-900">
													{memberName(candidate)}
												</span>
												<span class="shrink-0 text-sm text-muted-foreground">
													Add
												</span>
											</Button>
										</li>
									{/each}
								</RowGroup>
							{/if}
						</div>
					{/if}
				</section>


				<section class="flex flex-col gap-2">
					<div class="flex items-baseline justify-between gap-2">
						<Eyebrow class="text-ink-600">Docs</Eyebrow>
						<Button variant="ghost" size="sm" href={docsPath(slug)}>All docs</Button>
					</div>
					{#if linkedDocs.kind === "ready" && linkedDocs.docs.length === 0}
						<SupportingText>
							No docs link to {project.name} yet. Link one from the doc itself.
						</SupportingText>
					{:else}
						<LinkedDocs docs={linkedDocs} workspace={slug} projects={data.projects} />
					{/if}
				</section>

				<section class="flex flex-col gap-2" aria-label="Memories">
					<div class="flex items-baseline justify-between gap-2">
						<Eyebrow class="text-ink-600">Memories</Eyebrow>
						<Button variant="ghost" size="sm" href={memoriesPath(slug, { project: project.id })}>
							All memories
						</Button>
					</div>
					{#if projectMemories.kind === "unavailable"}
						<SupportingText>
							We could not load the memories for {project.name}. Wait a moment and try again.
						</SupportingText>
					{:else}
						{#if projectMemories.awaiting}
							<Button
								href={memoriesPath(slug, { tab: "review", project: project.id })}
								variant="link"
								size="inline"
							>
								Proposals for {project.name} wait for your decision
							</Button>
						{/if}
						{#if projectMemories.memories.length === 0}
							<SupportingText>
								No accepted memory applies to {project.name} yet. Agents record them as they work.
							</SupportingText>
						{:else}
							<RowGroup as="ul">
								{#each projectMemories.memories as memory (memory.id)}
									<li><MemoryRow {memory} workspace={slug} projects={data.projects} /></li>
								{/each}
							</RowGroup>
						{/if}
					{/if}
				</section>

				<SectionPanel tone="danger">
					<div class="flex flex-col gap-1">
						<Heading size="label">
							{project.archived ? "Delete this project" : "Archive or delete"}
						</Heading>
						<SupportingText>
							{#if project.archived}
								Deleting {project.name} is permanent. Its issues are not deleted — they carry on
								without a project.
							{:else}
								Archiving takes {project.name} off the list without touching its issues; only a
								completed or cancelled project can be archived, and it can be brought back at any
								time. Deleting is permanent, and its issues carry on without a project.
							{/if}
						</SupportingText>
					</div>
					<div class="flex flex-wrap gap-2">
						{#if !project.archived}
							<Button
								variant="destructive"
								disabled={!settled}
								onclick={() => setArchived(true)}
							>
								Archive project
							</Button>
						{/if}
						<Button variant="ghost" onclick={() => (confirmingRemoval = true)}>Delete project</Button>
					</div>
					{@render failed("archive")}
				</SectionPanel>
			{/if}
			</div>

			{#if detail.kind === "ready" && project}
				<div class="flex w-full flex-col gap-6 lg:w-70 lg:flex-none">
					<ProjectPanel
						{project}
						{members}
						{links}
						{progress}
						teams={data.teams ?? []}
						timezone={data.workspace.timezone}
						locked={project.archived}
						failure={failures.links}
						onadd={pinLink}
						onremove={unpinLink}
					/>
					<section class="flex flex-col gap-2.5">
						<Eyebrow class="text-ink-600">Activity</Eyebrow>
						<ActivityFeedView
							feed={activity}
							{when}
							paging={activityPages.loading
								? { kind: "loading" }
								: activityPages.failed
									? { kind: "unavailable" }
									: { kind: "idle" }}
							emptyLine="Nothing has changed since this project was created."
							onmore={() => void activityPages.more()}
						/>
					</section>
				</div>
			{/if}
		</div>
	</div>

	<ShortcutBar ids={["cursor-down", "cursor-open", "status-set", "issue-new", "help"]} />
</div>

{#if project}
	<ConfirmDialog
		bind:open={confirmingRemoval}
		title="Delete {project.name}?"
		description="This is permanent. Its issues are not deleted — they carry on without a project."
		action="Delete project"
		onconfirm={remove}
	/>
	<ConfirmDialog
		bind:open={confirmingDiscard}
		title="Discard your changes?"
		description="What you changed in {project.name} has not been saved."
		action="Discard changes"
		onconfirm={async () => {
			closeEditing();

			return null;
		}}
	/>
{/if}
