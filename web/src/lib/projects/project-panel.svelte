<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { keepsFocus } from "#lib/keep-focus.js";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import ArrowUpRight from "@lucide/svelte/icons/arrow-up-right";
	import Calendar from "@lucide/svelte/icons/calendar";
	import Folder from "@lucide/svelte/icons/folder";
	import UserRound from "@lucide/svelte/icons/user-round";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import { categoryLabels, type StateCategory } from "#lib/team/states.js";
	import { totalIssues, type IssueProgress } from "#lib/issues/board.js";
	import { onCalendarDate, onDate } from "#lib/time.js";
	import type { Team } from "#lib/team/teams.js";
	import { projectStanding, teamsLine, type Project, type ProjectLink, type ProjectMember, type ProjectPart, type ProjectRefusal } from "./projects";
	import { Button } from "#lib/components/ui/button/index.js";
	import ProjectLinkForm from "./project-link-form.svelte";
	import type { ProjectLinkInput } from "./project-link-schema";
	import X from "@lucide/svelte/icons/x";

	let {
		project,
		members,
		links,
		unread,
		progress,
		teams,
		timezone,
		locked = false,
		failure,
		onadd,
		onremove,
	}: {
		project: Project;
		members: ProjectMember[];
		links: ProjectLink[];
		unread: ProjectPart[];
		progress: IssueProgress | undefined;
		teams: Team[];
		timezone: string;
		locked?: boolean;
		failure?: string;
		onadd: (input: ProjectLinkInput) => Promise<ProjectRefusal | null>;
		onremove: (link: ProjectLink) => void;
	} = $props();

	let adding = $state(false);
	async function add(input: ProjectLinkInput): Promise<ProjectRefusal | null> {
		const refusal = await onadd(input);

		if (!refusal) adding = false;

		return refusal;
	}

	const breakdown = $derived<{ category: StateCategory; count: number }[]>(
		progress
			? (
					[
						{ category: "complete", count: progress.complete },
						{ category: "active", count: progress.active },
						{ category: "not_started", count: progress.notStarted },
						{ category: "abandoned", count: progress.abandoned },
					] as { category: StateCategory; count: number }[]
				).filter((row) => row.count > 0)
			: []
	);
</script>

<aside class="flex flex-col gap-6">
	<section class="flex flex-col gap-2.5">
		<Eyebrow class="text-ink-600">Properties</Eyebrow>
		<dl class="flex flex-col gap-2 text-sm">
			<div class="flex items-baseline justify-between gap-3">
				<dt class="flex items-center gap-1.5 text-muted-foreground">
					<UserRound class="size-icon-row" aria-hidden="true" />
					Lead
				</dt>
				<dd class="min-w-0 truncate text-ink-900">{project.leadName || "Nobody yet"}</dd>
			</div>
			<div class="flex items-baseline justify-between gap-3">
				<dt class="flex items-center gap-1.5 text-muted-foreground">
					<Chisel name="teams" class="size-icon-row" aria-hidden="true" />
					Members
				</dt>
				<dd class="text-ink-900 tabular-nums">
					{unread.includes("members") ? "Unknown" : members.length === 1 ? "1 person" : `${members.length} people`}
				</dd>
			</div>
			<div class="flex items-baseline justify-between gap-3">
				<dt class="flex items-center gap-1.5 text-muted-foreground">
					<Calendar class="size-icon-row" aria-hidden="true" />
					Target
				</dt>
				<dd
					class="tabular-nums"
					class:text-warning={projectStanding(project) === "at_risk"}
					class:text-ink-900={projectStanding(project) !== "at_risk"}
				>
					{project.targetOn ? onCalendarDate(project.targetOn) : "None"}
				</dd>
			</div>
			<div class="flex items-baseline justify-between gap-3">
				<dt class="flex items-center gap-1.5 text-muted-foreground">
					<Folder class="size-icon-row" aria-hidden="true" />
					Teams
				</dt>
				<dd class="min-w-0 truncate text-ink-900">{teamsLine(project, teams)}</dd>
			</div>
			<div class="flex items-baseline justify-between gap-3">
				<dt class="flex items-center gap-1.5 text-muted-foreground">
					<Chisel name="schedule" class="size-icon-row" aria-hidden="true" />
					Started
				</dt>
				<dd class="text-ink-900 tabular-nums">
					{onDate(project.createdAt, timezone)}
				</dd>
			</div>
			<div class="flex items-baseline justify-between gap-3">
				<dt class="flex items-center gap-1.5 text-muted-foreground">
					<ArrowUpRight class="size-icon-row" aria-hidden="true" />
					Raised
				</dt>
				<dd class="text-ink-900 tabular-nums">
					{progress?.raisedSinceStart === undefined
						? "Unknown"
						: `+${progress.raisedSinceStart} since start`}
				</dd>
			</div>
		</dl>
	</section>

	{#if progress && totalIssues(progress) > 0}
		<section class="flex flex-col gap-2.5">
			<Eyebrow class="text-ink-600">Progress</Eyebrow>
			<dl class="flex flex-col gap-2 text-sm">
				{#each breakdown as row (row.category)}
					<div class="flex items-baseline justify-between gap-3">
						<dt class="flex items-center gap-1.5 text-muted-foreground">
							<StatusIcon category={row.category} decorative class="size-icon-row" />
							{categoryLabels[row.category]}
						</dt>
						<dd class="text-ink-900 tabular-nums">{row.count}</dd>
					</div>
				{/each}
			</dl>
		</section>
	{/if}
	<section class="flex flex-col gap-2.5" {@attach keepsFocus}>
		<Eyebrow class="text-ink-600">Links</Eyebrow>
		{#if unread.includes("links")}
			<LoadFailure resource="the pinned links" retry />
		{:else if links.length > 0}
			<ul class="flex flex-col gap-1.5">
				{#each links as link (link.id)}
					<li class="group flex items-center gap-1.5">
						<Chisel name="link" class="size-icon-row shrink-0 text-muted-foreground" aria-hidden="true" />
						<Button
							href={link.url}
							target="_blank"
							rel="noreferrer noopener"
							variant="link"
							size="inline"
							class="min-w-0 flex-1 truncate whitespace-nowrap"
						>
							{link.label}
						</Button>
						{#if !locked}
							<Button
								variant="ghost"
								size="icon-sm"
								aria-label="Remove {link.label}"
								onclick={() => onremove(link)}
								class="opacity-0 group-hover:opacity-100 pointer-coarse:opacity-100 focus-visible:opacity-100"
							>
								<X aria-hidden="true" />
							</Button>
						{/if}
					</li>
				{/each}
			</ul>
		{:else if locked}
			<SupportingText>
				Nothing pinned here yet.
			</SupportingText>
		{/if}

		{#if failure}
			<p role="alert" class="text-sm text-destructive">{failure}</p>
		{/if}

		{#if !locked && !unread.includes("links")}
			{#if adding}
				<ProjectLinkForm onadd={add} oncancel={() => (adding = false)} />
			{:else}
				<div>
					<Button variant="ghost" size="sm" class="-ml-2" onclick={() => (adding = true)}>
						<Chisel name="add" />
						Pin a link
					</Button>
				</div>
			{/if}
		{/if}
	</section>
</aside>
