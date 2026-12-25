<script lang="ts">
	import { keepsFocus } from "#lib/keep-focus.js";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { api } from "#lib/api/index.js";
	import { attempt } from "#lib/api/attempt.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { keys } from "#lib/api/keys.js";
	import {
		agentsPath,
		decisionFailureLine,
		type AgentProposal,
		type ChangePart,
		type ProposalQueue,
	} from "#lib/agents/agents.js";
	import ProposalCard from "#lib/agents/proposal-card.svelte";
	import { approvalsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? approvalsPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const workspace = $derived(data.workspace);
	const base = $derived<ProposalQueue>(preview?.queue ?? data.queue);
	const settled = new Tentative<string>();
	const waiting = $derived.by(() => {
		if (base.kind !== "ready") return [];

		const gone = settled.over(base);

		return base.proposals.filter((proposal) => !gone.includes(proposal.id));
	});

	const cursor = listCursor(() => ({
		rows: waiting,
		open: (proposal) => {
			if (!proposal.issueReference) return;

			void goto(workspacePath(workspace.slug, `/issues/${proposal.issueReference}`));
		},
	}));

	async function decide(
		proposal: AgentProposal,
		verdict: "approve" | "reject",
		accept?: ChangePart[]
	): Promise<string | null> {
		const path = { workspaceId: workspace.id, proposalId: proposal.id };
		const outcome = await attempt({
			run: () =>
				verdict === "approve"
					? api.POST("/workspaces/{workspaceId}/agent-proposals/{proposalId}/approve", {
							params: { path },
							body: { accept },
						})
					: api.POST("/workspaces/{workspaceId}/agent-proposals/{proposalId}/reject", {
							params: { path },
						}),
		});

		if (outcome.kind !== "done") return decisionFailureLine(outcome);

		settled.settle(settled.begin(proposal.id), base);
		void invalidate(keys.page(page.route.id));

		const { agentName, issueReference } = proposal;
		const href = issueReference
			? workspacePath(workspace.slug, `/issues/${issueReference}`)
			: undefined;

		if (outcome.value.status === "failed") {
			showFailure(`${agentName}’s change could not be applied`, {
				detail:
					outcome.value.failure ||
					"The issue has moved on since the agent asked, so the change no longer applies.",
				href,
			});
		} else {
			showSuccess(
				verdict === "approve"
					? `Approved what ${agentName} asked for`
					: `Rejected what ${agentName} asked for`,
				{ href }
			);
		}

		return null;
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
			{@attach keepsFocus}
			class={indexBody({ layout: "activity" })}
		>
			<SupportingText>
				Teams, and the workspace for its docs, hold some of what an agent does until a person
				agrees. Approving applies the
				change as the agent, so the record still says which one did it.
			</SupportingText>

			{#if base.kind === "forbidden"}
				<Notice variant="muted" title="You may not approve agent actions here">
					Ask an administrator of {workspace.name}.
				</Notice>
			{:else if base.kind === "unavailable"}
				<LoadFailure resource="what is waiting" retry />
			{:else if base.kind === "loading"}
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
							busy={preview?.busy}
							cursor={cursor.holds(proposal)}
							ondecide={(verdict, accept) => decide(proposal, verdict, accept)}
						/>
					{/each}
				</ul>
			{/if}
		</div>
	</div>

	<ShortcutBar ids={["cursor-down", "cursor-open", "issue-new", "search", "help"]} />
</div>
