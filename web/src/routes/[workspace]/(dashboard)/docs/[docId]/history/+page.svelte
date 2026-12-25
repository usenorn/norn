<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import RotateCcw from "@lucide/svelte/icons/rotate-ccw";
	import { navigating, page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import RevisionByline from "#lib/docs/revision-byline.svelte";
	import RevisionDiff from "#lib/docs/revision-diff.svelte";
	import DocsHeader from "#lib/docs/docs-header.svelte";
	import { revisionDiff } from "#lib/docs/diff.js";
	import { restoreFormId } from "#lib/docs/doc-schema.js";
	import {
		ancestry,
		docFailureMessage,
		docHistoryPath,
		docPath,
		docsPath,
		revisionActionLabels,
		revisionSourceLabels,
	} from "#lib/docs/docs.js";
	import Editor from "#lib/editor/editor.svelte";
	import { asDocument } from "#lib/editor/document.js";
	import { onDateAndTime } from "#lib/time.js";
	import { cn } from "#lib/utils.js";
	import { docHistoryPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const slug = $derived(data.workspace.slug);
	const timezone = $derived(data.workspace.timezone);
	const preview = $derived(
		import.meta.env.DEV ? docHistoryPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);
	const history = $derived(preview?.history ?? data.history);
	const ready = $derived(history.kind === "ready" ? history : null);
	const doc = $derived(ready?.doc ?? null);
	const known = $derived(data.tree.kind === "ready" ? data.tree.docs : []);
	const trail = $derived(doc ? [...ancestry(known, doc.id), doc] : []);
	const opened = $derived(preview ? preview.chosen : data.chosen);
	const chosen = $derived(opened && "revision" in opened ? opened : null);
	const heading = $derived(
		navigating.to?.url.pathname === page.url.pathname ? navigating.to.url.searchParams.get("revision") : null
	);
	const marked = $derived(heading ?? chosen?.revision.id);
	const snapshot = $derived(page.url.searchParams.get("view") === "snapshot");
	const diff = $derived(chosen ? revisionDiff(chosen.before?.markdown ?? "", chosen.revision.markdown) : null);
	const restorable = $derived(
		Boolean(doc?.viewer.canEdit) && doc?.status === "active" && chosen !== null && chosen.revision.version !== doc?.version
	);
	const cursor = $derived(page.url.searchParams.get("cursor"));

	const dropped = new Dropped();

	// svelte-ignore state_referenced_locally
	const restore = superForm(data.restoreForm, {
		id: restoreFormId,
		resetForm: false,
		invalidateAll: false,
		...dropped.events,
	});

	const { enhance, message, submitting } = restore;

	const failure = $derived(preview?.failure ?? $message);
	const restoring = $derived(preview?.restoring ?? $submitting);

	function viewPath(revisionId: string, view?: "snapshot"): string {
		const params = new URLSearchParams();

		if (cursor) params.set("cursor", cursor);
		params.set("revision", revisionId);

		const before = ready?.revisions[ready.revisions.findIndex((revision) => revision.id === revisionId) + 1];

		if (before) params.set("before", before.id);
		if (view) params.set("view", view);

		return `${docHistoryPath(slug, doc?.id ?? "")}?${params}`;
	}

	function pagePath(next?: string): string {
		return next ? `${docHistoryPath(slug, doc?.id ?? "")}?cursor=${encodeURIComponent(next)}` : docHistoryPath(slug, doc?.id ?? "");
	}
</script>

<svelte:head>
	<title>History of {doc ? doc.title : "doc"} · {data.workspace.name} · Norn</title>
</svelte:head>

<DocsHeader workspace={slug} {trail} title="History" />

<div class="@container/history flex-1 overflow-y-auto">
	<div class={indexBody({ layout: "compare" })}>
		{#if history.kind === "loading"}
			<Skeleton class="h-60" aria-busy="true" />
		{:else if history.kind === "not_found"}
			<div class="flex flex-col gap-2">
				<Heading size="label">No doc here</Heading>
				<SupportingText>
					There is no doc at this address in {data.workspace.name}, or it is not shared with you.
				</SupportingText>
				<div>
					<Button variant="secondary" size="sm" href={docsPath(slug)}>All docs</Button>
				</div>
			</div>
		{:else if history.kind === "unavailable" || !ready || !doc}
			<LoadFailure resource="doc history" retry />
		{:else}
			<div class="flex flex-col gap-1">
				<Heading>Version history for “{doc.title}”</Heading>
				<SupportingText>
					Restoring a version creates a new one. Earlier versions stay in the history.
				</SupportingText>
			</div>

			{#if failure}
				<Notice variant="destructive" title="Couldn’t restore this version">
					{docFailureMessage(failure)}
				</Notice>
			{/if}

			<div class="grid min-w-0 gap-5 @min-[40rem]/history:grid-cols-[16rem_minmax(0,1fr)] @min-[40rem]/history:items-start">
				<div class="flex min-w-0 flex-col gap-2">
					<Eyebrow class="text-ink-600">Versions</Eyebrow>
					<ul class="grid grid-flow-col auto-cols-[74%] gap-1 overflow-x-auto @min-[40rem]/history:flex @min-[40rem]/history:flex-col @min-[40rem]/history:overflow-visible" aria-label="Versions">
						{#each ready.revisions as revision (revision.id)}
							{@const current = revision.id === marked}
							<li>
								<a
									href={viewPath(revision.id, snapshot ? "snapshot" : undefined)}
									aria-current={current ? "true" : undefined}
									class={cn(
										"flex min-w-0 flex-col gap-0.5 rounded-md px-2 py-1.5 motion-control hover:bg-accent focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring",
										current && "bg-accent"
									)}
								>
									<span class="flex items-center gap-1.5 text-sm text-ink-900">
										<Metadata size="micro" format="code">v{revision.version}</Metadata>
										<span class="min-w-0 truncate">{revisionActionLabels[revision.action]}</span>
									</span>
									<span class="flex min-w-0 items-center gap-1 text-xs text-muted-foreground">
										<RevisionByline {revision} agents={ready.agents} />
									</span>
									<time datetime={revision.createdAt} class="text-2xs text-muted-foreground">
										{onDateAndTime(revision.createdAt, timezone)}
									</time>
								</a>
							</li>
						{/each}
					</ul>
					<div class="flex flex-wrap gap-2">
						{#if cursor}
							<Button variant="ghost" size="sm" href={pagePath()}>Newest versions</Button>
						{/if}
						{#if ready.nextCursor}
							<Button variant="secondary" size="sm" href={pagePath(ready.nextCursor)}>Older versions</Button>
						{/if}
					</div>
				</div>

				<section class="flex min-w-0 flex-col gap-3 motion-reveal" aria-label="Chosen version" aria-busy={heading !== null || undefined}>
					{#if opened && !chosen}
						<Notice variant="destructive" title="We could not open this version">
							Pick it again in a moment.
						</Notice>
					{:else if chosen && diff}
						<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
							<Eyebrow class="text-ink-600">Version {chosen.revision.version}</Eyebrow>
							<Metadata>
								{revisionSourceLabels[chosen.revision.source]}
								{#if chosen.revision.version === doc.version}· what it says now{/if}
							</Metadata>
							<nav aria-label="How to show it" class="ml-auto flex items-center gap-1">
								<Button
									variant={snapshot ? "ghost" : "secondary"}
									size="xs"
									href={viewPath(chosen.revision.id)}
									aria-current={snapshot ? undefined : "page"}
								>
									Changes
								</Button>
								<Button
									variant={snapshot ? "secondary" : "ghost"}
									size="xs"
									href={viewPath(chosen.revision.id, "snapshot")}
									aria-current={snapshot ? "page" : undefined}
								>
									Snapshot
								</Button>
							</nav>
						</div>

						{#if chosen.before && chosen.before.title !== chosen.revision.title}
							<p class="text-sm text-ink-900">
								Retitled from “{chosen.before.title}” to “{chosen.revision.title}”.
							</p>
						{/if}

						<div class="min-w-0 overflow-hidden rounded-sm border border-line-default bg-card">
							{#if snapshot}
								<div class="p-3">
									<Editor
										document={asDocument(chosen.revision.content)}
										workspaceId={data.workspace.id}
										workspace={slug}
										disabled
										minHeight="min-h-0"
										label="What the doc said in version {chosen.revision.version}"
									/>
								</div>
							{:else}
								<RevisionDiff {diff} first={!chosen.before} />
							{/if}
						</div>

						{#if restorable}
							<DroppedSubmission {dropped} />
							<form method="POST" use:enhance>
								<input type="hidden" name="workspaceId" value={data.workspace.id} />
								<input type="hidden" name="revisionId" value={chosen.revision.id} />
								<input type="hidden" name="expectedVersion" value={doc.version} />
								<Button type="submit" size="sm" loading={restoring}>
									{#if !restoring}<RotateCcw aria-hidden="true" />{/if}
									{restoring ? "Putting it back" : "Put this version back"}
								</Button>
							</form>
						{:else if !doc.viewer.canEdit}
							<SupportingText size="caption">
								Only its author, the people who have written in it, and its maintainers can put an
								earlier version back.
							</SupportingText>
						{/if}
					{/if}
					<div>
						<Button variant="ghost" size="sm" href={docPath(slug, doc.id)}>Back to the doc</Button>
					</div>
				</section>
			</div>
		{/if}
	</div>
</div>
