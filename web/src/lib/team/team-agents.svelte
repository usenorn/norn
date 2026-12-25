<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import { api } from "#lib/api/index.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import HoldRule from "#lib/agents/hold-rule.svelte";
	import { approvalsPath, holdLabels, type AgentHold, type AgentSettings } from "#lib/agents/agents.js";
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

	const edits = new SettingEdits<AgentSettings>(() => invalidate(keys.page(page.route.id)));
	const none: AgentSettings = {
		holdComments: "never",
		holdStateChanges: "never",
		holdIssueEdits: "never",
		holdIssueCreation: "never",
	};

	const current = $derived(edits.over(settings ?? none));
	const holding = $derived(holdLabels.some((rule) => current[rule.key] !== "never"));

	function save(key: keyof AgentSettings, hold: AgentHold) {
		void edits.perform({
			control: key,
			loaded: () => settings ?? none,
			change: (value) => ({ ...value, [key]: hold }),
			run: (body) =>
				api.PUT("/workspaces/{workspaceId}/teams/{teamId}/agent-settings", {
					params: { path: { workspaceId: workspace.id, teamId: team.id } },
					body,
				}),
			confirmed: (answer) => () => answer,
			refused: () => "You cannot change what agents may do in this team.",
		});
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

	{#if settings === null}
		<LoadFailure resource="this team’s agent settings" retry />
	{:else}
		<div class="flex flex-col divide-y divide-line-subtle [&>div]:py-3">
			{#each holdLabels as rule (rule.key)}
				<HoldRule
					title={rule.title}
					detail={rule.detail}
					options={rule.options}
					value={current[rule.key]}
					disabled={locked}
					failure={edits.failure(rule.key)}
					onchange={(hold) => save(rule.key, hold)}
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
