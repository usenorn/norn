<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import CommandSnippet from "#lib/components/norn/command-snippet.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import CopyButton from "#lib/components/norn/copy-button.svelte";
	import OneTimeSecret from "#lib/components/norn/one-time-secret.svelte";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { invalidate } from "#lib/api/invalidate.js";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import KeyRound from "@lucide/svelte/icons/key-round";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import { attempt, outcomeLine, retryLine } from "#lib/api/attempt.js";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { onDate } from "#lib/time.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import { mcpAddCommand, mcpServerUrl } from "#lib/agents/agents.js";
	import { mintTokenSchema, type GrantInput } from "#lib/account/mint-token-schema.js";
	import {
		daysUntil,
		defaultExpiryDays,
		expiringSoonDays,
		failureMessage,
		scopeGroups,
		scopeLabels,
		writes,
		type APIScope,
		type APIToken,
		type MintOutcome,
		type TokenFailure,
		type TokenListing,
	} from "#lib/account/tokens.js";
	import { tokensPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const formId = "mint-token-form";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? tokensPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	let revoked = $state.raw<string[]>([]);
	let asked = $state.raw<APIToken | null>(null);
	let confirming = $state(false);
	let outcome = $state.raw<MintOutcome | null>(null);
	let copied = $state(false);

	const dropped = new Dropped();

	const listing = $derived<TokenListing>(preview?.listing ?? data.listing);
	const workspaces = $derived(preview?.workspaces ?? data.workspaces);

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		dataType: "json",
		validators: zod4Client(mintTokenSchema),
		resetForm: false,
		applyAction: "never",
		invalidateAll: false,
		...dropped.events,
		onSubmit() {
			dropped.events.onSubmit();
			outcome = null;
		},
		onUpdated({ form: answered }) {
			outcome = answered.message ?? null;

			if (outcome?.kind !== "minted") return;

			copied = false;
			void invalidate(keys.page(page.route.id));
		},
	});
	const { form: formData, enhance, submitting } = form;

	$effect(() => {
		if ($formData.expiresInDays === 0) {
			formData.update((entered) => ({ ...entered, expiresInDays: defaultExpiryDays }));
		}
	});

	const failure = $derived<TokenFailure | null>(
		outcome && outcome.kind !== "minted" ? outcome : null
	);

	const minted = $derived.by(() => {
		if (copied) return null;
		if (outcome?.kind === "minted") return outcome;

		return listing.kind === "minted" ? listing : null;
	});

	const serverUrl = $derived(mcpServerUrl(page.url.origin));
	const addCommand = $derived(
		minted ? mcpAddCommand(minted.token.name, page.url.origin, minted.value) : ""
	);

	const busy = $derived(preview?.busy || $submitting);

	const current = $derived(
		(listing.kind === "ready" || listing.kind === "minted" ? listing.tokens : []).filter(
			(token) => !revoked.includes(token.id)
		)
	);

	const showForm = $derived(listing.kind !== "forbidden" && listing.kind !== "unavailable");

	function grantFor(workspaceId: string): GrantInput | undefined {
		return $formData.grants.find((grant) => grant.workspaceId === workspaceId);
	}

	function toggleWorkspace(workspaceId: string, checked: boolean) {
		formData.update((entered) => ({
			...entered,
			grants: checked
				? [...entered.grants, { workspaceId, allTeams: true, teamIds: [] }]
				: entered.grants.filter((grant) => grant.workspaceId !== workspaceId),
		}));
	}

	function setAllTeams(workspaceId: string, allTeams: boolean) {
		formData.update((entered) => ({
			...entered,
			grants: entered.grants.map((grant) =>
				grant.workspaceId === workspaceId ? { ...grant, allTeams, teamIds: [] } : grant
			),
		}));
	}

	function toggleTeam(workspaceId: string, teamId: string, checked: boolean) {
		formData.update((entered) => ({
			...entered,
			grants: entered.grants.map((grant) => {
				if (grant.workspaceId !== workspaceId) return grant;

				const teamIds = checked
					? [...grant.teamIds, teamId]
					: grant.teamIds.filter((id) => id !== teamId);

				return { ...grant, teamIds };
			}),
		}));
	}

	function toggleScope(scope: APIScope, checked: boolean) {
		const next = new Set($formData.scopes);

		if (checked) {
			next.add(scope);
		} else {
			next.delete(scope);
		}

		formData.update((entered) => ({ ...entered, scopes: [...next] }));
	}

	function ask(token: APIToken) {
		asked = token;
		confirming = true;
	}

	async function revoke(): Promise<string | null> {
		if (!asked) return null;

		const { id: tokenId, name } = asked;
		const answered = await attempt({
			run: () => api.DELETE("/tokens/{tokenId}", { params: { path: { tokenId } } }),
		});

		if (answered.kind !== "done" && !(answered.kind === "refused" && answered.status === 404)) {
			return outcomeLine(
				answered,
				answered.kind === "refused" && answered.status === 403
					? "You may not manage tokens."
					: retryLine
			);
		}

		revoked = [...revoked, tokenId];
		if (minted?.token.id === tokenId) copied = true;
		showSuccess(`${name} was revoked.`);
		void invalidate(keys.page(page.route.id));

		return null;
	}

	function formatted(instant: string | undefined): string | null {
		if (!instant) return null;

		return onDate(instant, "UTC");
	}

	function reaches(token: APIToken): string {
		return token.grants
			.map((grant) => {
				const workspace = workspaces.find((candidate) => candidate.id === grant.workspaceId);
				const name = workspace?.name ?? "a workspace you have left";

				if (grant.allTeams) return name;

				return `${name} (${grant.teamIds?.length ?? 0} team${grant.teamIds?.length === 1 ? "" : "s"})`;
			})
			.join(" · ");
	}

	function expiringSoon(token: APIToken): number | null {
		const days = daysUntil(token.expiresAt, data.now);

		return days !== null && days <= expiringSoonDays ? days : null;
	}
</script>

<svelte:head><title>API tokens · Norn</title></svelte:head>

<SettingsPage
	title="API tokens"
	description="Personal credentials for scripts, CLIs and MCP clients."
	Icon={KeyRound}
	meta={listing.kind === "loading" ? "loading" : `${current.length} active`}
>
			{#if listing.kind === "forbidden"}
				<Notice variant="muted" title="You may not manage tokens">
					Ask an administrator if you need one.
				</Notice>
			{:else if listing.kind === "unavailable"}
				<Notice variant="destructive" title="Could not load your tokens">
					Check your connection and reload.
				</Notice>
			{/if}

			{#if minted}
				<OneTimeSecret
					title={`Copy ${minted.token.name} now`}
					value={minted.value}
					label="Copy token"
					ondone={() => (copied = true)}
				>
					This is the only time the token is shown. If you lose it, revoke it and mint another.
				</OneTimeSecret>

				<SectionPanel>
					<div class="flex flex-col gap-2">
						<Heading as="h3" size="small">Connect an AI client</Heading>
						<SupportingText>
							A token reaches Norn's MCP server as you, in the workspaces and teams you granted it.
							To have an AI client act under its own name, with its own limits and approvals,
							register an agent in a workspace instead.
						</SupportingText>
						<CommandSnippet command={addCommand} label="Copy command" />
						<CopyButton text={serverUrl} label="Copy server URL" variant="ghost" />
					</div>
				</SectionPanel>
			{/if}

			{#if listing.kind === "loading"}
				<LoadingStack label="Loading API tokens" class="gap-2">
					<Skeleton class="h-14 w-full" />
					<Skeleton class="h-14 w-full" />
				</LoadingStack>
			{:else if current.length === 0 && showForm}
				<Empty.Root>
					<Empty.Media variant="icon"><Chisel name="api-key" /></Empty.Media>
					<Empty.Header>
						<Empty.Title>No live tokens</Empty.Title>
						<Empty.Description>Mint a token below when a tool needs access to your account.</Empty.Description>
					</Empty.Header>
				</Empty.Root>
			{:else if current.length > 0}
				<section class="flex flex-col gap-2">
					<Heading size="label">Your tokens</Heading>
					<RowGroup as="ul">
						{#each current as token (token.id)}
							{@const soon = expiringSoon(token)}
							<li
								class="flex flex-col gap-2 border-b border-line-subtle p-3 last:border-b-0 sm:flex-row sm:items-start sm:justify-between"
							>
								<div class="flex min-w-0 flex-col gap-1.5">
									<div class="flex items-center gap-2">
										<Chisel name="api-key" class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
										<span class="truncate text-sm text-ink-900">{token.name}</span>
									</div>
									<div class="flex flex-wrap gap-1">
										{#each token.scopes as scope (scope)}
											<Tag name={scope} />
										{/each}
									</div>
									<SupportingText size="caption">Reaches {reaches(token)}</SupportingText>
									<SupportingText size="caption">
										Created {formatted(token.createdAt)}
										{#if token.lastUsedAt}&middot; Last used {formatted(token.lastUsedAt)}{/if}
										{#if token.expiresAt}&middot; Expires {formatted(token.expiresAt)}{/if}
									</SupportingText>
									{#if soon !== null}
										<p class="text-xs text-destructive">
											{soon <= 0
												? "Expired"
												: `Expires in ${soon} day${soon === 1 ? "" : "s"} — mint a replacement`}
										</p>
									{/if}
								</div>
								<div class="flex-none">
									<Button
										variant="secondary"
										size="sm"
										onclick={() => ask(token)}
									>
										Revoke
									</Button>
								</div>
							</li>
						{/each}
					</RowGroup>
				</section>
			{/if}

			{#if showForm}
		<SectionDisclosure title="Mint a token" expanded={current.length === 0 || Boolean(failure)}>
					<form method="POST" id={formId} use:enhance class="flex flex-col gap-5">
						<div class="flex flex-col gap-1">
							<SupportingText>
								A token acts for you and can never do more than you can. If your access changes, the
								token's changes with it.
							</SupportingText>
						</div>

						<Form.Field {form} name="name">
							<Form.Control>
								{#snippet children({ props })}
									<Form.Label>Name</Form.Label>
									<Input
										{...props}
										bind:value={$formData.name}
										disabled={busy}
										placeholder="CI pipeline"
										autocomplete="off"
									/>
								{/snippet}
							</Form.Control>
							<Form.FieldErrors />
						</Form.Field>

						<Form.Fieldset {form} name="grants">
							<Form.Legend>Where it reaches</Form.Legend>
							<div class="flex flex-col gap-3">
								{#each workspaces as workspace (workspace.id)}
									{@const grant = grantFor(workspace.id)}
									<div class="rounded-md border border-line-subtle p-3">
										<div class="flex items-start gap-2">
											<Checkbox
												id={`workspace-${workspace.id}`}
												disabled={busy}
												checked={grant !== undefined}
												onCheckedChange={(checked) =>
													toggleWorkspace(workspace.id, checked === true)}
											/>
											<label
												for={`workspace-${workspace.id}`}
												class="text-sm leading-normal text-ink-900"
											>
												{workspace.name}
											</label>
										</div>

										{#if grant}
											<div class="mt-3 flex flex-col gap-2 pl-6">
												<div class="flex items-center gap-2">
													<Checkbox
														id={`all-teams-${workspace.id}`}
														disabled={busy}
														checked={grant.allTeams}
														onCheckedChange={(checked) =>
															setAllTeams(workspace.id, checked === true)}
													/>
													<label
														for={`all-teams-${workspace.id}`}
														class="text-sm leading-normal text-muted-foreground"
													>
														Every team you can see
													</label>
												</div>

												{#if !grant.allTeams}
													{@const teams = data.teams[workspace.id]}
													{#if !teams}
														<LoadFailure resource="the teams of {workspace.name}" retry />
													{:else if teams.length === 0}
														<SupportingText size="caption">
															No teams you can see in this workspace.
														</SupportingText>
													{:else}
														<div class="flex flex-col gap-1.5">
															{#each teams as team (team.id)}
																<div class="flex items-center gap-2">
																	<Checkbox
																		id={`team-${workspace.id}-${team.id}`}
																		disabled={busy}
																		checked={grant.teamIds.includes(team.id)}
																		onCheckedChange={(checked) =>
																			toggleTeam(workspace.id, team.id, checked === true)}
																	/>
																	<label
																		for={`team-${workspace.id}-${team.id}`}
																		class="text-sm leading-normal text-ink-600"
																	>
																		{team.name}
																	</label>
																</div>
															{/each}
														</div>
													{/if}
												{/if}
											</div>
										{/if}
									</div>
								{/each}
							</div>
							<Form.FieldErrors />
						</Form.Fieldset>

						<Form.Fieldset {form} name="scopes">
							<Form.Legend>Permissions</Form.Legend>
							<div class="grid gap-4 sm:grid-cols-2">
								{#each scopeGroups as group (group.resource)}
									<div class="flex flex-col gap-1.5">
										<p class="text-xs font-medium tracking-snug text-ink-900">{group.title}</p>
										{#each group.scopes as scope (scope)}
											<div class="flex items-start gap-2">
												<Checkbox
													id={`scope-${scope}`}
													disabled={busy}
													checked={$formData.scopes.includes(scope)}
													onCheckedChange={(checked) => toggleScope(scope, checked === true)}
												/>
												<label
													for={`scope-${scope}`}
													class="text-sm leading-normal text-pretty text-ink-600"
												>
													{scopeLabels[scope] ?? scope}
													<Metadata format="code">{scope}</Metadata>
													{#if writes(scope)}
														<Metadata>· admins only</Metadata>
													{/if}
												</label>
											</div>
										{/each}
									</div>
								{/each}
							</div>
							<Form.FieldErrors />
						</Form.Fieldset>

						<Form.Field {form} name="expiresInDays">
							<Form.Control>
								{#snippet children({ props })}
									<Form.Label>Expires after</Form.Label>
									<Input
										{...props}
										type="number"
										min="1"
										max="365"
										disabled={busy}
										bind:value={$formData.expiresInDays}
									/>
									<Form.Description>
										Days. A token cannot outlive a year, and cannot be extended.
									</Form.Description>
								{/snippet}
							</Form.Control>
							<Form.FieldErrors />
						</Form.Field>

						<DroppedSubmission {dropped} />

						{#if failure}
							<Notice variant="destructive" title="Couldn’t mint the token">
								{failureMessage(failure)}
							</Notice>
						{/if}

						<div>
							<Form.Button loading={$submitting} disabled={busy}>
								{$submitting ? "Minting…" : "Mint token"}
							</Form.Button>
						</div>
					</form>
		</SectionDisclosure>
			{/if}
</SettingsPage>

<ConfirmDialog
	bind:open={confirming}
	title={`Revoke ${asked?.name ?? "this token"}?`}
	description="Anything using it stops working at once. A revoked token cannot be brought back."
	action="Revoke token"
	onconfirm={revoke}
/>
