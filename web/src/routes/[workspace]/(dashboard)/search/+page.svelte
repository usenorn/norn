<script lang="ts">
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { beforeNavigate, goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import CircleDot from "@lucide/svelte/icons/circle-dot";
	import FileText from "@lucide/svelte/icons/file-text";
	import Layers from "@lucide/svelte/icons/layers";
	import MessageSquare from "@lucide/svelte/icons/message-square";
	import Search from "@lucide/svelte/icons/search";
	import UserRound from "@lucide/svelte/icons/user-round";
	import Users from "@lucide/svelte/icons/users";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Progress } from "#lib/components/ui/progress/index.js";
	import { keys } from "#lib/api/keys.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import {
		kindLabels,
		resultPath,
		searchDebounceMs,
		searchPath,
		type SearchKind,
		type SearchListing,
	} from "#lib/search/search.js";
	import { onDate, onDateAndTime } from "#lib/time.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { searchPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? searchPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const slug = $derived(data.workspace.slug);
	const listing = $derived<SearchListing>(preview?.listing ?? data.listing);
	const query = $derived(preview?.query ?? data.query);

	let typed = $state("");
	let committed: string | null = null;
	let retrying = $state(false);
	let timer: ReturnType<typeof setTimeout> | undefined;

	const rows = $derived(
		listing.kind === "results" ? listing.groups.flatMap((group) => group.results) : []
	);

	const cursor = listCursor(() => ({
		rows,
		open: (result) => void goto(resultPath(slug, result)),
	}));

	$effect(() => {
		if (query !== committed) typed = query;

		committed = null;
	});

	const pending = $derived(!preview && (retrying || typed.trim() !== query.trim()));

	async function retry() {
		retrying = true;

		try {
			await invalidate(keys.page(page.route.id));
		} finally {
			retrying = false;
		}
	}

	const glyphs: Record<SearchKind, typeof CircleDot> = {
		issue: CircleDot,
		comment: MessageSquare,
		project: Layers,
		team: Users,
		person: UserRound,
		doc: FileText,
	};

	function type(value: string) {
		typed = value;
		clearTimeout(timer);
		timer = setTimeout(commit, searchDebounceMs);
	}

	function commit() {
		clearTimeout(timer);
		committed = typed;

		void goto(searchPath(slug, typed), {
			replace: true,
			reset: false,
		});
	}

	beforeNavigate(({ from, to }) => {
		if (to?.url.pathname !== from?.url.pathname) clearTimeout(timer);
	});

	function steer(event: KeyboardEvent) {
		if (event.key === "ArrowDown" || event.key === "ArrowUp") {
			if (rows.length === 0) return;

			event.preventDefault();
			cursor.move(event.key === "ArrowDown" ? 1 : -1);

			return;
		}

		if (event.key !== "Enter") return;

		event.preventDefault();

		if (typed !== query || !cursor.row) {
			commit();

			return;
		}

		cursor.open();
	}
</script>

<svelte:head><title>{query ? `${query} · Search` : "Search"} · {data.workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<Chisel name="search" class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
			<Heading as="h1" class="shrink-0">Search</Heading>
		</PageBar>
	</div>

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "activity" })}
		>
			<Input
				type="search"
				variant="search"
				value={typed}
				placeholder="Search issues, comments, projects, docs, teams and people…"
				aria-label="Search this workspace"
				oninput={(event) => type(event.currentTarget.value)}
				onkeydown={steer}
			/>

			<div class="h-0.5 flex-none">
				{#if pending}
					<Progress indeterminate class="h-full" aria-label="Searching" />
				{/if}
			</div>

			{#if listing.kind === "idle" && pending}
				<Skeleton class="h-40" aria-busy="true" />
			{:else if listing.kind === "idle"}
				<SupportingText size="body">
					Type a word, part of a word, an issue reference like
					<span class="font-mono text-sm">ENG-412</span>, or just its number.
				</SupportingText>
			{:else if listing.kind === "searching"}
				<Skeleton class="h-40" aria-busy="true" />
			{:else if listing.kind === "unavailable"}
				<SupportingText size="body">
					We could not run that search. Nothing changed &mdash; wait a moment and try again.
				</SupportingText>
				<Button variant="secondary" size="sm" class="self-start" loading={retrying} onclick={retry}>
					Try again
				</Button>
			{:else if listing.kind === "no_matches" && pending}
				<Skeleton class="h-40" aria-busy="true" />
			{:else if listing.kind === "no_matches"}
				<div class="flex flex-col items-center gap-3 px-6 py-12 text-center">
					<Illustration subject="spool" />
					<p class="text-md font-medium tracking-snug text-ink-900">
						Nothing matches &ldquo;{query}&rdquo;
					</p>
					<p class="max-w-90 text-md leading-normal text-muted-foreground text-pretty">
						{listing.fuzzy
							? "Not even approximately. Try fewer words, or a different one."
							: "Try fewer words, or part of one."}
					</p>
					<Button href={workspacePath(slug, "/issues")} variant="secondary" size="sm">
						Browse issues instead
					</Button>
				</div>
			{:else}
				{#if listing.fuzzy}
					<SupportingText>
						Nothing matched &ldquo;{query}&rdquo; exactly. These are the closest titles.
					</SupportingText>
				{/if}

				{#each listing.groups as group (group.kind)}
					{@const Glyph = glyphs[group.kind]}
					<section class="flex flex-col" aria-label={kindLabels[group.kind]}>
						<div class="flex h-9 items-center gap-2 px-2">
							<span
								class="caption text-ink-600"
							>
								{kindLabels[group.kind]}
							</span>
							<span class="h-px flex-1 bg-line-default" aria-hidden="true"></span>
							{#if group.more}
								<Metadata size="label">more available</Metadata>
							{/if}
						</div>

						<ul>
							{#each group.results as result (result.id)}
								<li class="cursor-row rounded-md px-3 hover:bg-surface-hover" {...cursor.props(result)}>
									<a
										href={resultPath(slug, result)}
										class="flex min-w-0 items-center gap-2 py-2 focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring"
									>
										<Glyph
											class="size-icon-row shrink-0 text-muted-foreground"
											aria-hidden="true"
										/>
										<span class="min-w-0 flex-1">
											<span class="flex min-w-0 items-center gap-2">
												{#if result.reference}
													<span class="shrink-0 tabular-nums text-sm text-muted-foreground">
														{result.reference}
													</span>
												{/if}
												<span class="min-w-0 truncate text-issue font-medium text-ink-900">
													{result.title}
												</span>
											</span>
											{#if result.excerpt}
												<span class="block min-w-0 truncate text-sm text-muted-foreground">
													{result.excerpt}
												</span>
											{/if}
										</span>
										<time
											class="shrink-0 text-sm whitespace-nowrap text-muted-foreground"
											datetime={result.updatedAt}
										>
											<span class="sm:hidden">{onDate(result.updatedAt, data.workspace.timezone)}</span>
											<span class="hidden sm:inline">{onDateAndTime(result.updatedAt, data.workspace.timezone)}</span>
										</time>
									</a>
								</li>
							{/each}
						</ul>
					</section>
				{/each}
			{/if}
		</div>
	</div>

	<ShortcutBar ids={["cursor-down", "cursor-open", "issue-new", "help"]} />
</div>
