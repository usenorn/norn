<script lang="ts">
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import TeamMembers from "#lib/team/team-members.svelte";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine, retryLine } from "#lib/api/attempt.js";
	import { Tentative } from "#lib/api/tentative.svelte.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import LeaveGuard from "#lib/components/norn/leave-guard.svelte";
	import { showSuccess } from "#lib/toast/toasts.js";
	import { keys } from "#lib/api/keys.js";
	import { teamIssuesPath } from "#lib/issues/listing.js";
	import { teamProjectsPath } from "#lib/projects/projects.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { teamPath, teamSettingsPath, type Team, type TeamOverview } from "#lib/team/teams.js";
	import { teamProfileSchema } from "#lib/team/team-profile-schema.js";
	import { managesTeams } from "#lib/workspace/members.js";
	import { teamOverviewPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: Pick<PageProps, "data"> = $props();

	const slug = $derived(data.workspace.slug);
	const preview = $derived(
		import.meta.env.DEV
			? teamOverviewPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);
	const base = $derived(preview?.overview ?? data.overview);
	const saved = new Tentative<Team>();
	const overview = $derived.by((): TeamOverview => {
		const team = saved.over(base).at(-1);

		return base.kind === "ready" && team ? { kind: "ready", team } : base;
	});
	const team = $derived(overview.kind === "ready" ? overview.team : null);
	const here = $derived(team ? teamPath(slug, team.key) : "");
	const readOnly = $derived(!managesTeams(data.members, data.member.id));

	let editing = $state(false);
	let opened = $state.raw({ name: "", description: "" });
	let discarding = $state(false);

	const form = superForm(defaults(zod4(teamProfileSchema)), {
		id: "team-profile",
		SPA: true,
		validators: zod4Client(teamProfileSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid || !team) return;

			const { id } = team;
			const outcome = await attempt({
				run: () =>
					api.PATCH("/workspaces/{workspaceId}/teams/{teamId}", {
						params: { path: { workspaceId: data.workspace.id, teamId: id } },
						body: { name: pending.data.name, description: pending.data.description },
					}),
			});

			if (outcome.kind !== "done") {
				setError(
					pending,
					"",
					outcomeLine(
						outcome,
						outcome.kind === "refused" && outcome.status === 403
							? "Only workspace admins can change a team."
							: retryLine
					)
				);

				return;
			}

			saved.settle(saved.begin(outcome.value), base);
			editing = false;
			showSuccess(`Saved ${outcome.value.name}`);
			void invalidate(keys.teams(data.workspace.id));
		},
	});

	const { form: formData, enhance, submitting, errors } = form;

	const unsaved = $derived(
		editing &&
			($formData.name !== opened.name || $formData.description !== opened.description)
	);

	function edit() {
		if (!team) return;

		opened = { name: team.name, description: team.description };
		form.reset({ keepMessage: false, data: opened });
		editing = true;
	}

	function cancel() {
		if (unsaved) discarding = true;
		else editing = false;
	}
</script>

<svelte:head>
	<title>{team ? team.name : "Team"} · {data.workspace.name} · Norn</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			{#if team?.visibility === "private"}
				<Chisel name="private" class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
			{:else}
				<Chisel name="teams" class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
			{/if}
			<Heading as="h1" class="min-w-0 truncate">
				{team ? team.name : "Team"}
			</Heading>
			{#if team}
				<TeamKey key={team.key} />
				<div class="min-w-2 flex-1"></div>
				<Button variant="outline" size="sm" href={teamSettingsPath(slug, team.key)}>
					<Chisel name="settings" />
					Team settings
				</Button>
			{/if}
		</PageBar>

		{#if team && data.tab === "members"}
			<nav class="flex items-center gap-1 px-3 pb-1" aria-label="Team">
				<a
					href={here}
					class="inline-flex items-center rounded-sm px-2 py-1 text-sm text-muted-foreground motion-control hover:bg-accent hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring aria-[current=page]:bg-accent aria-[current=page]:text-ink-900 pointer-coarse:min-h-10 pointer-coarse:px-3"
				>
					Overview
				</a>
				<a
					href="{here}?tab=members"
					aria-current="page"
					class="inline-flex items-center rounded-sm px-2 py-1 text-sm text-muted-foreground motion-control hover:bg-accent hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring aria-[current=page]:bg-accent aria-[current=page]:text-ink-900 pointer-coarse:min-h-10 pointer-coarse:px-3"
				>
					Members
				</a>
			</nav>
		{/if}
	</div>

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "collection" })}
		>
			{#if overview.kind === "loading"}
				<Skeleton class="h-24" aria-busy="true" />
			{:else if overview.kind === "not_found"}
				<div class="flex flex-col gap-2">
					<Heading size="label">No team here</Heading>
					<SupportingText>
						There is no team at this address in {data.workspace.name}, or it is private and you are
						not on it.
					</SupportingText>
					<div>
						<Button variant="secondary" size="sm" href={workspacePath(slug, "/settings/teams")}>
							Back to teams
						</Button>
					</div>
				</div>
			{:else if overview.kind === "unavailable"}
				<LoadFailure resource="this team" retry />
			{:else if data.tab === "members"}
				<section class="flex flex-col gap-4">
					<div class="flex flex-col gap-1">
						<Heading size="label">Members</Heading>
						<SupportingText>
							Belonging to {data.workspace.name} does not put somebody on this team.
						</SupportingText>
					</div>

					<TeamMembers
						workspace={{ id: data.workspace.id, name: data.workspace.name, slug }}
						team={{ id: overview.team.id, name: overview.team.name }}
						roster={preview?.roster ?? data.roster}
						archived={overview.team.status === "archived"}
						{readOnly}
					/>
				</section>
			{:else}
				<section class="flex flex-col gap-4">
					{#if editing}
						<form method="POST" use:enhance class="flex flex-col gap-4">
							<Form.Field {form} name="name">
								<Form.Control>
									{#snippet children({ props })}
										<Form.Label>Team name</Form.Label>
										<Input {...props} disabled={$submitting} bind:value={$formData.name} />
									{/snippet}
								</Form.Control>
								<Form.FieldErrors />
							</Form.Field>

							<Form.Field {form} name="description">
								<Form.Control>
									{#snippet children({ props })}
										<Form.Label>Description</Form.Label>
										<Textarea
											{...props}
											rows={3}
											disabled={$submitting}
											placeholder="What this team looks after."
											bind:value={$formData.description}
										/>
									{/snippet}
								</Form.Control>
								<Form.FieldErrors />
							</Form.Field>

							{#if $errors._errors}
								<Notice variant="destructive" title="Couldn’t update the team">
									{$errors._errors.join(" ")}
								</Notice>
							{/if}

							<div class="flex flex-wrap gap-2">
								<Button type="submit" size="sm" loading={$submitting}>Save</Button>
								<Button
									type="button"
									variant="ghost"
									size="sm"
									disabled={$submitting}
									onclick={cancel}
								>
									Cancel
								</Button>
							</div>
						</form>
					{:else}
						<div class="flex items-start gap-2">
							<div class="flex min-w-0 flex-1 flex-col gap-1">
								<Heading>About</Heading>
								<SupportingText>
									{overview.team.description || "No description yet."}
								</SupportingText>
							</div>
							{#if !readOnly}
								<Button variant="ghost" size="sm" onclick={edit}>
									<Chisel name="edit" />
									Edit
								</Button>
							{/if}
						</div>
					{/if}

					<RowGroup>
						<DirectoryRow title="Issues" glyph="list" href={teamIssuesPath(slug, overview.team.key)} />
						<DirectoryRow title="Projects" glyph="projects" href={teamProjectsPath(slug, overview.team.key)} />
						<DirectoryRow title="Members" glyph="teams" href="{here}?tab=members" />
					</RowGroup>
				</section>
			{/if}
		</div>
	</div>
</div>

<LeaveGuard {unsaved} description="What you wrote about this team has not been saved. Leaving now throws it away." />

<ConfirmDialog
	bind:open={discarding}
	title="Discard your changes?"
	description="What you wrote about this team has not been saved."
	action="Discard changes"
	onconfirm={async () => {
		editing = false;

		return null;
	}}
/>
