<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Folder from "@lucide/svelte/icons/folder";
	import { api } from "#lib/api/index.js";
	import { attempt, unknownLine, type Outcome } from "#lib/api/attempt.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import PropertyPicker, { type PickerOption } from "#lib/issues/property-picker.svelte";
	import IssuePicker from "#lib/issues/issue-picker.svelte";
	import type { ProjectSummary } from "#lib/projects/projects.js";
	import { keepsFocus } from "#lib/keep-focus.js";
	import { presence } from "#lib/presence.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import LinkRow from "./link-row.svelte";
	import { docFailureMessage, readDocFailure, unlinkedProjects, type DocLink, type DocLinks } from "./docs";

	let {
		links,
		workspaceId,
		projects,
		workspace,
		editable,
		docId,
	}: {
		links: DocLinks;
		workspaceId: string;
		projects: ProjectSummary[];
		workspace: string;
		editable: boolean;
		docId: string;
	} = $props();

	type Change = { kind: "added"; link: DocLink; arriving: boolean } | { kind: "removed"; linkId: string };
	type Target = Pick<DocLink, "issue" | "project">;

	type Unsettled = Exclude<Outcome<unknown>, { kind: "done" }>;

	const changes = new Tentative<Change>();
	const present = presence();

	let projectOpen = $state(false);
	let failure = $state<string | null>(null);

	const current = $derived(changes.over(links));
	const arriving = $derived(
		new Set(current.flatMap((change) => (change.kind === "added" && change.arriving ? [change.link.id] : [])))
	);
	const held = $derived.by(() => {
		let shown = links.kind === "ready" ? links.links : [];

		for (const change of current) {
			shown =
				change.kind === "added"
					? [...shown.filter((link) => link.id !== change.link.id), change.link]
					: shown.filter((link) => link.id !== change.linkId);
		}

		return shown;
	});

	function failureLine(outcome: Unsettled): string {
		return outcome.kind === "unknown" ? unknownLine : docFailureMessage(readDocFailure(outcome.problem));
	}

	function nameOf(target: Target): string {
		return target.issue?.reference ?? target.project?.name ?? "It";
	}

	function refuse(missed: string, line: string) {
		if (present.here) failure = line;
		else showFailure(`${missed} ${line}`);
	}

	async function link(target: Target, at = { workspaceId, docId }) {
		const added: DocLink = { id: crypto.randomUUID(), createdAt: new Date().toISOString(), target: target.issue ? "issue" : "project", ...target };
		const change = changes.begin({ kind: "added", link: added, arriving: true });

		failure = null;

		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/docs/{docId}/links", {
					params: { path: at },
					body: target.issue ? { issueId: target.issue.id } : { projectId: target.project?.id },
				}),
		});

		if (outcome.kind === "done") {
			changes.settle(change, links, { kind: "added", link: outcome.value, arriving: false });

			return;
		}

		changes.drop(change);
		refuse(`${nameOf(target)} is not linked.`, failureLine(outcome));
	}

	async function unlink(removed: DocLink) {
		const at = { workspaceId, docId };
		const change = changes.begin({ kind: "removed", linkId: removed.id });

		failure = null;

		const outcome = await attempt({
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/docs/{docId}/links/{linkId}", {
					params: { path: { ...at, linkId: removed.id } },
				}),
		});

		if (outcome.kind === "done") {
			changes.settle(change, links);
			showSuccess(`${nameOf(removed)} is unlinked`, {
				action: "Undo",
				onaction: () => void link({ issue: removed.issue, project: removed.project }, at),
			});

			return;
		}

		changes.drop(change);
		refuse(`${nameOf(removed)} is still linked.`, failureLine(outcome));
	}

	const linkedIssues = $derived(held.flatMap((link) => (link.issue ? [link.issue.id] : [])));

	function linkProject(projectId: string) {
		const project = projects.find((candidate) => candidate.id === projectId);

		if (project) void link({ project });
	}

	const projectOptions = $derived(
		unlinkedProjects(held, projects).map((project): PickerOption => ({ value: project.id, label: project.name }))
	);
</script>

<div class="flex flex-col gap-1.5" {@attach keepsFocus}>
	{#if links.kind === "unavailable"}
		<LoadFailure resource="what this doc links to" retry />
	{:else if held.length > 0}
		<ul class="flex flex-col">
			{#each held as link (link.issue?.id ?? link.project?.id ?? link.id)}
				{#if link.issue}
					<LinkRow
						href={workspacePath(workspace, `/issues/${link.issue.reference}`)}
						removeLabel="Unlink {link.issue.reference}"
						onremove={editable && !arriving.has(link.id) ? () => void unlink(link) : undefined}
					>
						<StatusIcon category={link.issue.state.category} name={link.issue.state.name} />
						<Metadata format="code">{link.issue.reference}</Metadata>
						<span class="min-w-0 flex-1 truncate text-md text-ink-900">{link.issue.title}</span>
					</LinkRow>
				{:else if link.project}
					<LinkRow
						href={workspacePath(workspace, `/projects/${link.project.slug}`)}
						removeLabel="Unlink {link.project.name}"
						onremove={editable && !arriving.has(link.id) ? () => void unlink(link) : undefined}
					>
						<Folder class="size-icon-row shrink-0 text-muted-foreground" aria-hidden="true" />
						<span class="min-w-0 flex-1 truncate text-md text-ink-900">{link.project.name}</span>
						{#if link.project.archived}
							<span class="shrink-0 caption text-muted-foreground">Archived</span>
						{/if}
					</LinkRow>
				{/if}
			{/each}
		</ul>
	{:else if !editable}
		<SupportingText>
			This doc does not link to any issue or project.
		</SupportingText>
	{/if}

	<ControlFailure line={failure} />

	{#if editable && links.kind === "ready"}
		<div class="flex flex-wrap items-center gap-1.5 pt-0.5">
			<IssuePicker
				{workspaceId}
				placeholder="Link an issue…"
				excluded={linkedIssues}
				onpick={(candidate) => void link({ issue: candidate })}
			>
				{#snippet trigger(props)}
					<Button {...props} variant="ghost" size="sm">
						<Chisel name="link" />
						Link an issue
					</Button>
				{/snippet}
			</IssuePicker>
			<PropertyPicker
				options={projectOptions}
				placeholder="Link a project…"
				empty="No projects left to link"
				bind:open={projectOpen}
				onpick={linkProject}
			>
				{#snippet trigger(props)}
					<Button {...props} variant="ghost" size="sm">
						<Folder aria-hidden="true" />
						Link a project
					</Button>
				{/snippet}
			</PropertyPicker>
		</div>
	{/if}
</div>
