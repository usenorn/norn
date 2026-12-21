<script lang="ts">
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { Button } from "#lib/components/ui/button/index.js";
	import { api } from "#lib/api/index.js";
	import { goto, invalidate } from "$app/navigation";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { keys } from "#lib/api/keys.js";
	import { agentsPath, type ProposalQueue } from "#lib/agents/agents.js";
	import ProposalCard from "#lib/agents/proposal-card.svelte";
	import type { ChangePart } from "#lib/agents/agents.js";
	import { approvalsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? approvalsPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	let deciding = $state<string | null>(null);
	let failed = $state<string | null>(null);

	const workspace = $derived(data.workspace);
	const queue = $derived<ProposalQueue>(preview?.queue ?? data.queue);
	const waiting = $derived(queue.kind === "ready" ? queue.proposals : []);
	const busy = $derived(preview?.busy || deciding !== null);

	const cursor = listCursor(() => ({
		rows: waiting,
		open: (proposal) => {
			if (!proposal.issueReference) return;

			void goto(workspacePath(workspace.slug, `/issues/${proposal.issueReference}`));
		},
	}));

	async function decide(
		proposalId: string,
		verdict: "approve" | "reject",
		accept?: ChangePart[]
	) {
		deciding = proposalId;
		failed = null;

		try {
			const { data: decided, error } =
				verdict === "approve"
					? await api.POST("/workspaces/{workspaceId}/agent-proposals/{proposalId}/approve", {
							params: { path: { workspaceId: workspace.id, proposalId } },
							body: { accept },
						})
					: await api.POST("/workspaces/{workspaceId}/agent-proposals/{proposalId}/reject", {
							params: { path: { workspaceId: workspace.id, proposalId } },
						});

			if (error) {
				failed = "That could not be decided. Reload and try again.";

				return;
			}

			if (decided?.status === "failed") {
				failed =
					decided.failure ||
					"The issue has moved on since the agent asked, so the change no longer applies.";
			}

			await invalidate(keys.page(page.route.id));
		} catch {
			failed = "We could not reach the server. Try again in a moment.";
		} finally {
			deciding = null;
		}
	}
</script>

<svelte:head><title>Waiting for approval · {workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<PageBar divided class="justify-between">
		<Heading as="h1" size="section">Waiting for approval</Heading>
		<a
			href={agentsPath(workspace.slug)}
			class="text-xs text-muted-foreground motion-control hover:text-ink-900"
		>
			Agents
		</a>
	</PageBar>

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "activity" })}
		>
			<SupportingText>
				Teams, and the workspace for its docs, hold some of what an agent does until a person
				agrees. Approving applies the
				change as the agent, so the record still says which one did it.
			</SupportingText>

			{#if failed}
				<Notice variant="destructive" title="Couldn’t record your decision">
					{failed}
				</Notice>
			{/if}

			{#if queue.kind === "forbidden"}
				<Notice variant="muted" title="You may not approve agent actions here">
					Ask an administrator of {workspace.name}.
				</Notice>
			{:else if queue.kind === "unavailable"}
				<Notice variant="destructive" title="Could not load what is waiting">
					Check your connection and reload.
				</Notice>
			{:else if queue.kind === "loading"}
				<SupportingText>Loading…</SupportingText>
			{:else if waiting.length === 0}
				<div class="flex flex-col items-center gap-3 py-10 text-center">
					<Illustration subject="review" />
					<Heading size="title">Nothing is waiting.</Heading>
				</div>
			{:else}
				<ul class="flex flex-col gap-2">
					{#each waiting as proposal (proposal.id)}
						<ProposalCard
							{proposal}
							slug={workspace.slug}
							timezone={workspace.timezone}
							{busy}
							cursor={cursor.holds(proposal)}
							{deciding}
							ondecide={decide}
						/>
					{/each}
				</ul>
			{/if}
		</div>
	</div>

	<ShortcutBar ids={["cursor-down", "cursor-open", "issue-new", "search", "help"]} />
</div>
