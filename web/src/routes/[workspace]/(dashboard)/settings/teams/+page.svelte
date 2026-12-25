<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import CreateAction from "#lib/components/norn/create-action.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { retryLine, unknownLine } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import Tag from "#lib/components/norn/tag.svelte";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import LeaveGuard from "#lib/components/norn/leave-guard.svelte";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { createTeamSchema } from "#lib/team/create-team-schema.js";
	import {
		teamKeyFromName,
		teamListTabs,
		teamSettingsPath,
		teamsIn,
		visibilityLabels,
		visibilityNotes,
		type Team,
		type TeamCreationFailure,
		type TeamListTab,
		type TeamListing,
		type TeamVisibility,
	} from "#lib/team/teams.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { teamsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const formId = "create-team-form";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? teamsPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const slug = $derived(page.params.workspace ?? "");

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		validators: zod4Client(createTeamSchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: () => {
			created = null;
			lost = false;
		},
		onUpdated: async ({ form: result }) => {
			if (result.message?.kind !== "created") return;

			created = result.message.team;
			reset();
			keyEdited = false;
			await goto(workspacePath(slug, "/settings/teams"), {
				replace: true,
				invalidate: [keys.teams(data.workspace.id)],
			});
		},
		onError: () => {
			lost = true;
		},
	});
	const { form: formData, enhance, submitting, message, reset, tainted, isTainted } = form;

	let created = $state.raw<Team | null>(null);
	let lost = $state(false);

	const loaded = $derived<TeamListing>(preview?.listing ?? data.listing);
	const outcome = $derived(created ? { kind: "created" as const, team: created } : ($message ?? null));

	const listing = $derived<TeamListing>(
		outcome?.kind === "created" && "teams" in loaded
			? { kind: "created", teams: loaded.teams, team: outcome.team }
			: loaded
	);
	const failure = $derived<TeamCreationFailure | null>(
		preview?.failure ?? (outcome && outcome.kind !== "created" ? outcome : null)
	);

	const teams = $derived("teams" in listing ? listing.teams : []);
	const tab = $derived<TeamListTab>(
		page.url.searchParams.get("tab") === "archived" ? "archived" : "active"
	);
	const shown = $derived(teamsIn(teams, tab));

	const creating = $derived(
		listing.kind === "empty" || preview?.view === "create" || page.url.searchParams.has("new")
	);

	let keyEdited = $state(false);

	$effect(() => {
		const prefill = preview?.form;
		if (prefill) formData.update((current) => ({ ...current, ...prefill }), { taint: false });
	});

	const busy = $derived(preview?.busy || $submitting);
	const keyTaken = $derived(
		failure?.kind === "key_taken" && failure.key === $formData.key.toUpperCase()
	);
	const visibilities: TeamVisibility[] = ["public", "private"];

	function tabHref(candidate: TeamListTab): string {
		return workspacePath(slug, `/settings/teams${candidate === "archived" ? "?tab=archived" : ""}`);
	}

	function teamHref(team: Team): string {
		return teamSettingsPath(slug, team.key);
	}

	function keyFieldValue(event: Event) {
		return (event.currentTarget as HTMLInputElement).value;
	}

	function deriveKey(event: Event) {
		if (keyEdited) return;
		$formData.key = teamKeyFromName(keyFieldValue(event));
	}

	function claimKey(event: Event) {
		keyEdited = keyFieldValue(event).trim() !== "";
	}

	function abandon() {
		reset();
		message.set(undefined);
		keyEdited = false;
	}

	function pickKey(key: string) {
		keyEdited = true;
		$formData.key = key;
	}
</script>

<svelte:head><title>Teams · {data.workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Teams"
	description="Team identity and visibility"
	meta={listing.kind === "loading" ? "loading" : String(teams.length)}
>
	{#snippet actions()}
		{#if !creating}
			<CreateAction href={workspacePath(slug, "/settings/teams?new")}>New team</CreateAction>
		{/if}
	{/snippet}
			{#if listing.kind === "created"}
				<Alert.Root variant="success">
					<Stitch />
					<Alert.Title>{listing.team.name} is ready</Alert.Title>
					<Alert.Description>
						Its issues will be numbered {listing.team.key}-1, {listing.team.key}-2, and so on.
					</Alert.Description>
					<Alert.Action>
						<Button variant="secondary" size="sm" href={teamHref(listing.team)}>
							Open {listing.team.name}
						</Button>
					</Alert.Action>
				</Alert.Root>
			{/if}

			{#if listing.kind === "unavailable"}
				<LoadFailure resource="teams" retry source={keys.teams(data.workspace.id)} />
			{/if}

			{#if lost || failure?.kind === "unavailable"}
				<Notice variant="destructive" title="Couldn’t create the team">
					{lost ? unknownLine : retryLine}
				</Notice>
			{/if}

			{#if failure?.kind === "forbidden"}
				<Notice variant="destructive" title="Only admins can create teams">
					Ask a workspace administrator to create it for you.
				</Notice>
			{/if}

			<LeaveGuard
				unsaved={creating && isTainted($tainted)}
				description="The team you were filling in has not been created. Leaving now throws it away."
			/>

			{#if creating}
				<SectionPanel>
					<div class="flex flex-col gap-1">
						<Heading>Create a team</Heading>
						<SupportingText>
							Teams own issues. The key is stamped on every issue the team raises, and it is
							permanent.
						</SupportingText>
					</div>

					<form id={formId} method="POST" use:enhance class="flex flex-col gap-4">
						<input type="hidden" name="workspaceId" value={data.workspace.id} />
						<div class="flex flex-wrap gap-3">
							<div class="min-w-[150px] flex-[1_1_180px]">
								<Form.Field {form} name="name">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label>Team name</Form.Label>
											<Input
											{...props}
											disabled={busy}
											oninput={deriveKey}
											bind:value={$formData.name}
										/>
										{/snippet}
									</Form.Control>
									<Form.FieldErrors />
								</Form.Field>
							</div>
							<div class="min-w-20 flex-[0_1_92px]">
								<Form.Field {form} name="key">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label>Key</Form.Label>
											<Input
												{...props}
												maxlength={5}
												autocapitalize="characters"
												spellcheck="false"
												disabled={busy}
												aria-invalid={keyTaken ? "true" : undefined}
												variant="key"
												oninput={claimKey}
												bind:value={$formData.key}
											/>
										{/snippet}
									</Form.Control>
									<Form.FieldErrors />
								</Form.Field>
							</div>
						</div>

						{#if keyTaken && failure?.kind === "key_taken"}
							<div class="flex flex-col gap-1.5">
								<p class="flex items-center gap-1.5 text-sm text-destructive" role="alert">
									<CircleAlert class="size-icon-row shrink-0" aria-hidden="true" />
									{failure.key} is already used in this workspace.
								</p>
								{#if failure.suggestions.length > 0}
									<div class="flex flex-wrap items-center gap-1.5">
										<Metadata size="label">Free:</Metadata>
										{#each failure.suggestions as suggestion (suggestion)}
											<Button
												variant="chip"
												size="chip"
												onclick={() => pickKey(suggestion)}
											>
												{suggestion}
											</Button>
										{/each}
									</div>
								{/if}
							</div>
						{:else}
							<SupportingText>
								Issues will be numbered
								<span class="font-mono text-ink-600">{$formData.key || "MOB"}-1</span>,
								<span class="font-mono text-ink-600">{$formData.key || "MOB"}-2</span>, and so on.
								Archiving a team never releases its key.
							</SupportingText>
						{/if}

						<Form.Field {form} name="visibility">
							<Form.Control>
								{#snippet children({ props })}
									<Form.Label>Who can see it</Form.Label>
									<Select.Root
										type="single"
										name={props.name}
										value={$formData.visibility}
										disabled={busy}
										onValueChange={(value) =>
											($formData.visibility = value as TeamVisibility)}
									>
										<Select.Trigger {...props}>
											{visibilityLabels[$formData.visibility]}
										</Select.Trigger>
										<Select.Content>
											{#each visibilities as visibility (visibility)}
												<Select.Item value={visibility} label={visibilityLabels[visibility]}>
													{visibilityLabels[visibility]}
												</Select.Item>
											{/each}
										</Select.Content>
									</Select.Root>
								{/snippet}
							</Form.Control>
							<Form.Description>
								{visibilityNotes[$formData.visibility]}
							</Form.Description>
							<Form.FieldErrors />
						</Form.Field>
					</form>

					<div class="flex flex-wrap gap-2">
						<Button type="submit" form={formId} loading={busy}>
							Create team
						</Button>
						{#if listing.kind !== "empty"}
							<Button
								variant="ghost"
								href={workspacePath(slug, "/settings/teams")}
								disabled={busy}
								onclick={abandon}
							>
								Cancel
							</Button>
						{/if}
					</div>
				</SectionPanel>
			{/if}

			{#if listing.kind === "loading"}
				<ul class="flex flex-col gap-px" aria-busy="true" aria-label="Loading teams">
					{#each [0, 1, 2] as row (row)}
						<li class="flex h-12 items-center gap-3 px-3">
							<Skeleton class="size-7 shrink-0" />
							<Skeleton class="h-3 w-40" />
						</li>
					{/each}
				</ul>
			{:else if listing.kind === "empty"}
				<SupportingText>
					This workspace has no teams yet. Every issue belongs to one, so start with the group you
					work in most.
				</SupportingText>
			{:else if listing.kind !== "unavailable"}
				<section class="flex flex-col gap-3">
					<div class="flex items-center gap-3 border-b border-line-default">
						{#each teamListTabs as candidate (candidate)}
							<a
								href={tabHref(candidate)}
								data-active={tab === candidate}
								aria-current={tab === candidate ? "page" : undefined}
								class="relative -mb-px border-b-2 border-transparent pb-1.5 text-sm font-medium text-muted-foreground motion-control hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring data-[active=true]:border-primary data-[active=true]:text-ink-900"
							>
								{candidate === "active" ? "Active" : "Archived"}
							</a>
						{/each}
					</div>

					{#if shown.length === 0}
						<SupportingText>
							{tab === "archived" ? "Nothing is archived." : "No active teams."}
						</SupportingText>
					{:else}
						<RowGroup as="ul">
							{#each shown as team (team.id)}
								<li>
									<DirectoryRow
										href={teamHref(team)}
										title={team.name}
										glyph={team.visibility === "private" ? "private" : "teams"}
										description={visibilityLabels[team.visibility]}
									>
										{#snippet trailing()}
											<TeamKey key={team.key} />
											{#if team.status === "archived"}<Tag name="Archived" />{/if}
										{/snippet}
									</DirectoryRow>
								</li>
							{/each}
						</RowGroup>
					{/if}
				</section>
			{/if}
</SettingsPage>
