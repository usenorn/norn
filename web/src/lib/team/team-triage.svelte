<script lang="ts">
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { api } from "#lib/api/index.js";
	import {
		readTriageFailure,
		triageFailureMessage,
		type TriageFailure,
		type TriageSetting,
		type TriageSettings,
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

	let saved = $state<TriageSetting | null>(null);
	let failure = $state<TriageFailure | null>(null);
	let working = $state(false);

	const current = $derived<TriageSetting>(saved ?? setting);
	const on = $derived(current.kind === "on");
	const rules = $derived(current.kind === "on" ? current.settings : null);
	const disabled = $derived(locked || working);

	const routes: { key: keyof TriageSettings; label: string; note: string }[] = [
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

	async function save(next: Partial<TriageSettings>) {
		working = true;
		failure = null;

		const body = {
			routeAgents: rules?.routeAgents ?? true,
			routeIntegrations: rules?.routeIntegrations ?? true,
			routeNonMembers: rules?.routeNonMembers ?? false,
			...next,
		};

		try {
			const { data, error } = await api.PUT(
				"/workspaces/{workspaceId}/teams/{teamId}/triage",
				{ params: { path: { workspaceId: workspace.id, teamId: team.id } }, body }
			);

			if (error || !data) {
				failure = readTriageFailure(error);

				return;
			}

			saved = { kind: "on", settings: data };
			await invalidate(keys.page(page.route.id));
		} catch {
			failure = { kind: "unavailable" };
		} finally {
			working = false;
		}
	}

	async function stop() {
		working = true;
		failure = null;

		try {
			const { error } = await api.DELETE("/workspaces/{workspaceId}/teams/{teamId}/triage", {
				params: { path: { workspaceId: workspace.id, teamId: team.id } },
			});

			if (error) {
				failure = readTriageFailure(error);

				return;
			}

			saved = { kind: "off" };
			await invalidate(keys.page(page.route.id));
		} catch {
			failure = { kind: "unavailable" };
		} finally {
			working = false;
		}
	}
</script>

<section class="flex flex-col gap-4">
	<div class="flex flex-col gap-1">
		<Heading>Triage</Heading>
		{#if on}
			<SupportingText>Selected sources go to triage for review. Other issues go straight to the backlog.</SupportingText>
		{/if}
	</div>

	{#if failure}
		<Notice variant="destructive" title="Couldn’t save the triage rules">
			{triageFailureMessage(failure)}
		</Notice>
	{/if}

	{#if current.kind === "loading"}
		<Skeleton class="h-24" aria-busy="true" />
	{:else if current.kind === "unavailable"}
		<SupportingText>
			We could not read this team's triage settings.
		</SupportingText>
	{:else if !on}
		<div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-line-default p-4">
			<SupportingText size="body">
				Everything filed into {team.name} goes straight to its backlog.
			</SupportingText>
			<Button
				variant="secondary"
				size="sm"
				{disabled}
				onclick={() => save({ routeAgents: true, routeIntegrations: true, routeNonMembers: false })}
			>
				{working ? "Turning on" : "Hold incoming issues for review"}
			</Button>
		</div>
	{:else}
		<div class="flex flex-col gap-3 rounded-lg border border-line-default p-4">
			{#each routes as route (route.key)}
				<div class="flex items-start gap-3">
					<Checkbox
						id="triage-{route.key}"
						checked={Boolean(rules?.[route.key])}
						{disabled}
						onCheckedChange={(checked) => save({ [route.key]: checked === true })}
					/>
					<div class="flex min-w-0 flex-col gap-0.5">
						<Label for="triage-{route.key}" class="text-md text-ink-900">{route.label}</Label>
						<SupportingText>{route.note}</SupportingText>
					</div>
				</div>
			{/each}
		</div>
		<div class="flex flex-wrap gap-2">
			<Button variant="ghost" size="sm" {disabled} onclick={stop}>
				{working ? "Working" : "Stop holding anything"}
			</Button>
		</div>
	{/if}
</section>
