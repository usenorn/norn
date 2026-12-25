<script lang="ts">
	import { api } from "#lib/api/index.js";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { bindShortcut, useShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import ChevronUp from "@lucide/svelte/icons/chevron-up";
	import X from "@lucide/svelte/icons/x";
	import Heading from "#lib/components/norn/heading.svelte";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import PriorityIcon from "#lib/components/norn/priority-icon.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { priorityLabel, type Issue } from "./issues.js";
	import Markdown from "./markdown.svelte";

	let {
		issue,
		assignee,
		href,
		index,
		total,
		onstep,
		selecting = false,
	}: {
		issue: Issue | undefined;
		assignee?: string;
		href: string;
		index: number;
		total: number;
		onstep: (delta: number) => void;
		selecting?: boolean;
	} = $props();

	type Described = { kind: "loading" } | { kind: "ready"; text: string } | { kind: "unavailable" };

	const shortcuts = useShortcuts();
	const holdMs = 300;
	const read = new Map<string, string>();
	let peeking = $state(false);
	let pressedAt = 0;
	let attempt = $state(0);
	let described = $state<Described>({ kind: "loading" });

	const wanted = $derived(peeking && issue ? { id: issue.id, workspaceId: issue.workspaceId, version: issue.version } : null);

	$effect(() => {
		if (!wanted) return;

		void attempt;

		const { id, workspaceId, version } = wanted;
		const key = `${id}:${version}`;
		const held = read.get(key);

		if (held !== undefined) {
			described = { kind: "ready", text: held };

			return;
		}

		const stale = new AbortController();

		described = { kind: "loading" };

		api.GET("/workspaces/{workspaceId}/issues/{issueId}", {
			params: { path: { workspaceId, issueId: id } },
			signal: stale.signal,
		})
			.then(({ data }) => {
				if (stale.signal.aborted) return;

				if (!data) {
					described = { kind: "unavailable" };

					return;
				}

				read.set(key, data.description);
				described = { kind: "ready", text: data.description };
			})
			.catch(() => {
				if (!stale.signal.aborted) described = { kind: "unavailable" };
			});

		return () => stale.abort();
	});

	function close() {
		peeking = false;
	}

	function release(event: KeyboardEvent) {
		if (event.key === " " && performance.now() - pressedAt >= holdMs) close();
	}

	bindShortcut("issue-preview", () => {
		if (selecting || !issue) return;
		pressedAt = performance.now();
		peeking = !peeking;
	});

	$effect(() => {
		if (selecting) close();
		else if (peeking) return shortcuts.register("preview-close", close);
	});
</script>

<svelte:window onkeyup={release} onblur={close} />

{#if peeking && issue}
	<button type="button" class="issue-shade" tabindex="-1" aria-label="Return to queue" onclick={close}></button>
	<aside class="issue-detail issue-preview" aria-label="Issue preview">
		<div class="issue-toolbar flex shrink-0 items-center border-b">
			<strong class="text-sm tabular-nums">{issue.reference}</strong>
			<Metadata class="min-w-0 flex-1 truncate">{issue.projectName ?? issue.teamKey}</Metadata>
			<Metadata format="number">{index + 1} / {total}</Metadata>
			<Button variant="ghost" size="icon-touch" aria-label="Previous issue" disabled={index === 0} onclick={() => onstep(-1)}>
				<ChevronUp />
			</Button>
			<Button variant="ghost" size="icon-touch" aria-label="Next issue" disabled={index + 1 === total} onclick={() => onstep(1)}>
				<ChevronDown />
			</Button>
			<Button variant="ghost" size="icon-touch" aria-label="Close preview" onclick={close}><X /></Button>
		</div>
		<div class="flex min-h-0 flex-1 flex-col gap-4 overflow-auto p-5">
			<Heading size="title" class="wrap-anywhere" aria-live="polite">{issue.title}</Heading>
			<div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm text-muted-foreground">
				<span class="flex items-center gap-2"><StatusIcon category={issue.state.category} decorative />{issue.state.name}</span>
				<span class="flex items-center gap-2"><PriorityIcon priority={issue.priority} />{priorityLabel(issue.priority)}</span>
				<span>{assignee || "Unassigned"}</span>
			</div>
			{#if described.kind === "loading"}
				<LoadingStack label="Loading the description">
					<Skeleton class="h-4 w-full" />
					<Skeleton class="h-4 w-full" />
					<Skeleton class="h-4 w-2/3" />
				</LoadingStack>
			{:else if described.kind === "unavailable"}
				<Notice variant="destructive" title="The description could not be loaded">
					The rest of this issue is as the list shows it.
					{#snippet actions()}
						<Button variant="outline" size="sm" onclick={() => (attempt += 1)}>Try again</Button>
					{/snippet}
				</Notice>
			{:else if described.text.trim()}
				<Markdown source={described.text} />
			{:else}
				<Metadata>No description</Metadata>
			{/if}
		</div>
		<div class="flex h-12 shrink-0 items-center justify-between border-t px-4">
			<Metadata><Kbd keys="J K" /> Move</Metadata>
			<Button {href} size="sm">Open issue <Kbd keys="↵" tone="inverse" /></Button>
		</div>
	</aside>
{/if}
