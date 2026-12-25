<script lang="ts">
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { api } from "#lib/api/index.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import {
		readTriageFailure,
		triageFailureMessage,
		type TriageSetting,
		type TriageRoutes,
	} from "#lib/triage/triage.js";
	import type { Team } from "#lib/team/teams.js";

	let {
		workspace,
		team,
		setting,
		locked = false,
	}: {
		workspace: { id: string; slug: string };
		team: Team;
		setting: TriageSetting;
		locked?: boolean;
	} = $props();

	const edits = new SettingEdits<TriageSetting>(refresh);
	const defaultRules: TriageRoutes = { routeAgents: true, routeIntegrations: true, routeNonMembers: false };

	const current = $derived(edits.over(setting));
	const rules = $derived(current.kind === "on" ? current.settings : null);
	const path = $derived({ workspaceId: workspace.id, teamId: team.id });

	const routes: { key: keyof TriageRoutes; label: string; note: string }[] = [
		{
			key: "routeIntegrations",
			label: "Filed by an integration",
			note: "Anything arriving through an API token waits for someone to look at it.",
		},
		{
			key: "routeAgents",
			label: "Filed by an agent",
			note: "An agent cannot fill this team's backlog without a person agreeing first.",
		},
		{
			key: "routeNonMembers",
			label: "Filed by someone not on this team",
			note: "Work handed over from elsewhere in the workspace waits here first.",
		},
	];

	async function refresh() {
		await Promise.all([
			invalidate(keys.page(page.route.id)),
			invalidate(keys.triage(workspace.id)),
		]);
	}

	function hold(control: string, next: Partial<TriageRoutes>) {
		return edits.perform({
			control,
			loaded: () => setting,
			change: (value) => ({
				kind: "on",
				settings: { teamId: team.id, ...(value.kind === "on" ? value.settings : defaultRules), ...next },
			}),
			run: (value) => {
				const { routeAgents, routeIntegrations, routeNonMembers } =
					value.kind === "on" ? value.settings : { ...defaultRules, ...next };

				return api.PUT("/workspaces/{workspaceId}/teams/{teamId}/triage", {
					params: { path },
					body: { routeAgents, routeIntegrations, routeNonMembers },
				});
			},
			confirmed: (answer) => () => ({ kind: "on", settings: answer }),
			refused: (problem) => triageFailureMessage(readTriageFailure(problem)),
		});
	}

	async function stop() {
		const held = rules ?? defaultRules;
		const line = await edits.perform({
			control: "stop",
			loaded: () => setting,
			change: () => ({ kind: "off" }),
			run: () => api.DELETE("/workspaces/{workspaceId}/teams/{teamId}/triage", { params: { path } }),
			refused: (problem) => triageFailureMessage(readTriageFailure(problem)),
		});

		if (line !== null) return;

		showSuccess(`${team.name} no longer holds incoming issues`, {
			action: "Undo",
			onaction: () => void restore(held),
		});
	}

	async function restore(held: TriageRoutes) {
		const line = await hold("start", held);

		if (line) showFailure(line);
	}
</script>

<section class="flex flex-col gap-4">
	<div class="flex flex-col gap-1">
		<Heading>Triage</Heading>
		{#if rules}
			<SupportingText>Selected sources go to triage for review. Other issues go straight to the backlog.</SupportingText>
		{/if}
	</div>

	{#if current.kind === "loading"}
		<Skeleton class="h-24" aria-busy="true" />
	{:else if current.kind === "unavailable"}
		<LoadFailure resource="triage settings" retry />
	{:else if !rules}
		<div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-line-default p-4">
			<SupportingText size="body">
				Everything filed into {team.name} goes straight to its backlog.
			</SupportingText>
			<Button
				variant="secondary"
				size="sm"
				disabled={locked}
				onclick={() => hold("start", defaultRules)}
			>
				Hold incoming issues for review
			</Button>
			<ControlFailure line={edits.failure("start")} />
		</div>
	{:else}
		<div class="flex flex-col gap-3 rounded-lg border border-line-default p-4">
			{#each routes as route (route.key)}
				<div class="flex items-start gap-3">
					<Checkbox
						id="triage-{route.key}"
						checked={rules[route.key]}
						disabled={locked}
						onCheckedChange={(checked) => hold(route.key, { [route.key]: checked === true })}
					/>
					<div class="flex min-w-0 flex-col gap-0.5">
						<Label for="triage-{route.key}" class="text-md text-ink-900">{route.label}</Label>
						<SupportingText>{route.note}</SupportingText>
						<ControlFailure line={edits.failure(route.key)} />
					</div>
				</div>
			{/each}
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<Button variant="ghost" size="sm" disabled={locked} onclick={stop}>
				Stop holding anything
			</Button>
			<ControlFailure line={edits.failure("stop")} />
		</div>
	{/if}
</section>
