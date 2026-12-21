<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { goto } from "$app/navigation";
	import Layers from "@lucide/svelte/icons/layers";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { cyclePath, type Cycle } from "#lib/cycles/cycles.js";
	import { cycleWindow } from "#lib/time.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { teamSettingsPath } from "#lib/team/teams.js";
	import { teamCyclesPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const slug = $derived(data.workspace.slug);
	const preview = $derived(
		import.meta.env.DEV
			? teamCyclesPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);
	const listing = $derived(preview?.listing ?? data.listing);

	const grouped = $derived.by(() => {
		if (listing.kind !== "ready") return [];

		const sections: { label: string; cycles: Cycle[] }[] = [
			{ label: "In progress", cycles: listing.cycles.filter((c) => c.phase === "current") },
			{ label: "Needs closing", cycles: listing.cycles.filter((c) => c.phase === "ended") },
			{ label: "Upcoming", cycles: listing.cycles.filter((c) => c.phase === "upcoming") },
			{
				label: "Past",
				cycles: listing.cycles.filter((c) => c.phase === "closed").reverse(),
			},
		];

		return sections.filter((section) => section.cycles.length > 0);
	});

	const rows = $derived(grouped.flatMap((section) => section.cycles));

	const cursor = listCursor(() => ({
		rows,
		open: (cycle) => void goto(cyclePath(slug, cycle)),
	}));
</script>

<svelte:head>
	<title>Cycles · {data.workspace.name} · Norn</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<Layers class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
			<Heading as="h1" class="min-w-0 truncate">
				{listing.kind === "ready" ? `${listing.teamName} cycles` : "Cycles"}
			</Heading>
		</PageBar>
	</div>

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "collection" })}
		>
			{#if listing.kind === "loading"}
				<Skeleton class="h-40" aria-busy="true" />
			{:else if listing.kind === "not_found"}
				<div class="flex flex-col gap-2">
					<Heading size="label">No team here</Heading>
					<SupportingText>
						There is no team at this address in {data.workspace.name}, or it is private and you are
						not on it.
					</SupportingText>
					<div>
						<Button variant="secondary" size="sm" href={workspacePath(slug, "/settings/teams")}>
							Back to teams
						</Button>
					</div>
				</div>
			{:else if listing.kind === "unavailable"}
				<div class="flex flex-col items-start gap-3">
					<LoadFailure resource="these cycles" retry />
				</div>
			{:else if listing.kind === "disabled"}
				<div class="flex flex-col gap-2">
					<Heading size="label">
						Cycles are off for {listing.teamName}
					</Heading>
					<SupportingText>
						Turn them on to batch work into two-week runs. Unfinished issues roll into the next
						cycle.
					</SupportingText>
					<div>
						<Button
							variant="secondary"
							size="sm"
							href={teamSettingsPath(slug, listing.teamKey, "cycles")}
						>
							Turn on cycles
						</Button>
					</div>
				</div>
			{:else}
				<div class="flex items-baseline justify-between gap-2">
					<SupportingText>
						Every cycle {listing.teamName} has run or has queued.
					</SupportingText>
					<Button
						variant="ghost"
						size="sm"
						href={teamSettingsPath(slug, listing.teamKey, "cycles")}
					>
						Change cadence
					</Button>
				</div>

				{#each grouped as section (section.label)}
					<section class="flex flex-col gap-2">
						<Eyebrow class="text-ink-600">{section.label}</Eyebrow>
						<RowGroup as="ul">
							{#each section.cycles as cycle (cycle.id)}
								<li
									class="cursor-row border-b border-line-subtle last:border-b-0"
									{...cursor.props(cycle)}
								>
									<a
										href={cyclePath(slug, cycle)}
										class="flex flex-col items-start justify-between gap-1 px-3 py-2.5 motion-control sm:flex-row sm:items-center sm:gap-3 hover:bg-paper-2 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring"
									>
										<span class="min-w-0 max-w-full truncate text-md text-ink-900">{cycle.name}</span>
										<Metadata format="number" class="shrink-0">{cycleWindow(cycle.startsOn, cycle.endsOn)}</Metadata>
									</a>
								</li>
							{/each}
						</RowGroup>
					</section>
				{/each}

				{#if grouped.length === 0}
					<SupportingText>
						No cycles yet. The next one appears as soon as the cadence is set.
					</SupportingText>
				{/if}
			{/if}
		</div>
	</div>

	<ShortcutBar ids={["cursor-down", "cursor-open", "issue-new", "search", "help"]} />
</div>
