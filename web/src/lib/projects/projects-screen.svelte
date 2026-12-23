<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import CreateAction from "#lib/components/norn/create-action.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import Archive from "@lucide/svelte/icons/archive";
	import Folders from "@lucide/svelte/icons/folders";
	import Folder from "@lucide/svelte/icons/folder";
	import Target from "@lucide/svelte/icons/target";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import type { SuperValidated } from "sveltekit-superforms";
	import StartProjectForm from "#lib/projects/start-project-form.svelte";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import {
		healthLabel,
		projectPath,
		projectsPath,
		projectStates,
		stateLabel,
		type ProjectListing,
	} from "#lib/projects/projects.js";
	import { onCalendarDate } from "#lib/time.js";

	let {
		workspace,
		listing,
		form,
		team,
	}: {
		workspace: { id: string; slug: string; name: string };
		listing: ProjectListing;
		form: SuperValidated<{ name: string; slug: string }, string>;
		team: { id: string; name: string } | null;
	} = $props();

	const slug = $derived(workspace.slug);
	const showingArchived = $derived(page.url.searchParams.get("archived") === "1");
	const creating = $derived(page.url.searchParams.has("new"));

	const grouped = $derived.by(() => {
		if (listing.kind !== "ready") return [];

		return projectStates
			.map((state) => ({
				state,
				projects: listing.projects.filter((project) => project.state === state),
			}))
			.filter((group) => group.projects.length > 0);
	});

	const rows = $derived(grouped.flatMap((group) => group.projects));

	const cursor = listCursor(() => ({
		rows,
		open: (project) => void goto(projectPath(slug, project)),
	}));

	const closed = $derived.by(() => {
		const next = new URLSearchParams(page.url.search);

		next.delete("new");

		const query = next.toString();

		return `${page.url.pathname}${query ? `?${query}` : ""}`;
	});
</script>

<svelte:head>
	<title>{team ? `${team.name} projects` : "Projects"} · {workspace.name} · Norn</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<PageBar divided>
		<Target class="hidden size-icon-toolbar shrink-0 text-muted-foreground sm:block" aria-hidden="true" />
		<Heading as="h1" class="min-w-0 truncate">
			Projects{#if team}<span class="max-sm:sr-only">{` · ${team.name}`}</span>{/if}
		</Heading>
		<div class="ml-auto flex items-center gap-2">
			{#if team}
				<Button href={projectsPath(slug)} variant="ghost" size="toolbar" title="All projects">
					<Folders aria-hidden="true" class="sm:hidden" />
					<span class="max-sm:sr-only">All projects</span>
				</Button>
			{/if}
			<Button
				variant="ghost"
				size="toolbar"
				href="?archived={showingArchived ? '0' : '1'}"
				title={showingArchived ? "Hide archived" : "Show archived"}
				aria-current={showingArchived ? "true" : undefined}
			>
				<Archive aria-hidden="true" class="sm:hidden" />
				<span class="max-sm:sr-only">{showingArchived ? "Hide archived" : "Show archived"}</span>
			</Button>
			<CreateAction href="?new">New project</CreateAction>
		</div>
	</PageBar>

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "collection" })}
		>
			{#if creating}
				<StartProjectForm initial={form} {team} workspace={slug} {closed} />
			{/if}

			{#if listing.kind === "loading"}
				<ul class="flex flex-col gap-px" aria-busy="true">
					{#each [0, 1, 2] as row (row)}
						<Skeleton as="li" class="h-14" />
					{/each}
				</ul>
			{:else if listing.kind === "unavailable"}
				<div class="flex flex-col items-start gap-3">
					<LoadFailure resource="your projects" retry />
				</div>
			{:else if listing.kind === "no_matches"}
				<Empty.Root>
					<Illustration subject="spool" />
					<Empty.Header>
						<Empty.Title>
							{team ? `No projects under ${team.name}` : "No projects yet, archived or not"}
						</Empty.Title>
						<Empty.Description>
							{team
								? "Projects started under this team show up here. Projects from other teams are under All projects."
								: "A project groups issues from any team towards one goal and an end date."}
						</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<div class="flex flex-wrap justify-center gap-2">
							<CreateAction href="?new">New project</CreateAction>
							{#if team}
								<Button size="sm" variant="secondary" href={projectsPath(slug)}>All projects</Button>
							{/if}
						</div>
					</Empty.Content>
				</Empty.Root>
			{:else if listing.kind === "empty"}
				<Empty.Root>
					<Illustration subject="spool" />
					<Empty.Header>
						<Empty.Title>No projects yet</Empty.Title>
						<Empty.Description>
							A project holds work with a goal and an end date, across teams. Cycles stay for the
							week-to-week.
						</Empty.Description>
					</Empty.Header>
					<Empty.Content>
						<CreateAction href="?new">New project</CreateAction>
					</Empty.Content>
				</Empty.Root>
			{:else}
				{#each grouped as group (group.state)}
					<section class="flex flex-col gap-2">
						<Eyebrow>{stateLabel(group.state)} <span class="tabular-nums">{group.projects.length}</span></Eyebrow>
						<RowGroup as="ul" flat>
							{#each group.projects as project (project.id)}
								<li class="cursor-row" {...cursor.props(project)}>
									<Button href={projectPath(slug, project)} variant="row" size="entry">
										<Folder class="size-icon-row shrink-0 text-muted-foreground" aria-hidden="true" />
										<span class="min-w-0 flex-[1_1_140px] truncate text-issue font-medium text-foreground">
											{project.name}
										</span>
										{#if project.archived}
											<Tag name="Archived" />
										{/if}
										<span class="sm:w-24 max-sm:empty:hidden">
											{#if project.health}
												<Tag
													name={healthLabel(project.health)}
													color={project.health === "on_track" ? "cyan" : "orchid"}
												/>
											{/if}
										</span>
										<span class="truncate text-sm text-muted-foreground sm:w-32 max-sm:empty:hidden">{project.leadName ?? ""}</span>
										<span class="text-xs text-muted-foreground tabular-nums sm:w-36 sm:text-right max-sm:empty:hidden">
											{#if project.targetOn}
												Target {onCalendarDate(project.targetOn)}
											{/if}
										</span>
									</Button>
								</li>
							{/each}
						</RowGroup>
					</section>
				{/each}
			{/if}
		</div>
	</div>

	<ShortcutBar ids={["cursor-down", "cursor-open", "issue-new", "search", "help"]} />
</div>
