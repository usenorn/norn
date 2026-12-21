<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import { api } from "#lib/api/index.js";
	import HoldRule from "#lib/agents/hold-rule.svelte";
	import { approvalsPath, holdLabels, type AgentSettings } from "#lib/agents/agents.js";
	import type { Team } from "#lib/team/teams.js";

	let {
		workspace,
		team,
		settings,
		locked = false,
	}: {
		workspace: { id: string; slug: string };
		team: Team;
		settings: AgentSettings | null;
		locked?: boolean;
	} = $props();

	let saved = $state<AgentSettings | null>(null);
	let failed = $state(false);
	let working = $state(false);

	const current = $derived<AgentSettings>(
		saved ??
			settings ?? {
				holdComments: "never",
				holdStateChanges: "never",
				holdIssueEdits: "never",
				holdIssueCreation: "never",
			}
	);
	const disabled = $derived(locked || working);
	const holding = $derived(holdLabels.some((rule) => current[rule.key] !== "never"));

	async function save(next: Partial<AgentSettings>) {
		working = true;
		failed = false;

		try {
			const { data, error } = await api.PUT(
				"/workspaces/{workspaceId}/teams/{teamId}/agent-settings",
				{
					params: { path: { workspaceId: workspace.id, teamId: team.id } },
					body: { ...current, ...next },
				}
			);

			if (error || !data) {
				failed = true;

				return;
			}

			saved = data;
			await invalidate(keys.page(page.route.id));
		} catch {
			failed = true;
		} finally {
			working = false;
		}
	}
</script>

<section class="flex flex-col gap-4">
	<div class="flex flex-col gap-1">
		<Heading>Agents</Heading>
		<SupportingText>
			Actions set to Never hold run immediately for agents with permission. Approval applies the
			change as the agent, so the record still says which one did it.
		</SupportingText>
	</div>

	{#if failed}
		<Notice variant="destructive" title="Couldn’t update team access">
			Try again in a moment.
		</Notice>
	{/if}

	{#if settings === null}
		<SupportingText>
			We could not read this team's agent settings.
		</SupportingText>
	{:else}
		<div class="flex flex-col divide-y divide-line-subtle [&>div]:py-3">
			{#each holdLabels as rule (rule.key)}
				<HoldRule
					title={rule.title}
					detail={rule.detail}
					options={rule.options}
					value={current[rule.key]}
					{disabled}
					onchange={(hold) => save({ [rule.key]: hold })}
				/>
			{/each}
		</div>

		{#if holding}
			<SupportingText>
				Held actions wait on the
				<a
					href={approvalsPath(workspace.slug)}
					class="text-ink-900 underline underline-offset-2"
				>
					approvals screen
				</a>
				until somebody decides.
			</SupportingText>
		{:else}
			<SupportingText>
				Nothing is held. An agent with the right permissions acts in {team.name} straight away.
			</SupportingText>
		{/if}
	{/if}
</section>
