<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import CodeBlock from "#lib/components/norn/code-block.svelte";
	import Pill from "#lib/components/norn/pill.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import Network from "@lucide/svelte/icons/network";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { api } from "#lib/api/index.js";
	import {
		absentPolicies,
		changeLabel,
		detailPairs,
		failureMessage,
		operationLabel,
		unknownPolicies,
		type DirectoryAbsentPolicy,
		type DirectoryChange,
		type DirectoryFailure,
		type DirectoryUnknownPolicy,
		type DirectoryView,
	} from "#lib/directory/directory.js";
	import { onDateAndTime } from "#lib/time.js";
	import { directoryPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? directoryPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let loaded = $state<DirectoryView | null>(null);
	let localFailure = $state<DirectoryFailure | null>(null);
	let working = $state(false);
	let expanded = $state<string | null>(null);
	let changes = $state<Record<string, DirectoryChange[]>>({});

	const workspace = $derived(page.data.workspace);
	const view = $derived<DirectoryView>(loaded ?? preview?.view ?? data.view);
	const busy = $derived(preview?.busy ?? working);
	const failure = $derived(preview?.failure ?? localFailure);
	const live = $derived(view.kind === "connected" || view.kind === "issued" ? view : null);
	const origin = $derived(page.url.origin);

	function classify(status: number): DirectoryFailure {
		if (status === 503) return { kind: "unlicensed" };
		if (status === 403) return { kind: "forbidden" };

		return { kind: "unavailable" };
	}

	async function connect() {
		working = true;
		localFailure = null;

		const { data: settings, error, response } = await api.POST(
			"/workspaces/{workspaceId}/directory",
			{ params: { path: { workspaceId: workspace.id } } }
		);

		working = false;

		if (error || !settings?.connection) {
			localFailure = classify(response.status);

			return;
		}

		loaded = {
			kind: "issued",
			connection: settings.connection,
			scimBaseUrl: settings.scimBaseUrl,
			runs: live?.runs ?? [],
			token: settings.token ?? "",
		};
	}

	async function rotate() {
		working = true;
		localFailure = null;

		const { data: settings, error, response } = await api.POST(
			"/workspaces/{workspaceId}/directory/token",
			{ params: { path: { workspaceId: workspace.id } } }
		);

		working = false;

		if (error || !settings?.connection) {
			localFailure = classify(response.status);

			return;
		}

		loaded = {
			kind: "issued",
			connection: settings.connection,
			scimBaseUrl: settings.scimBaseUrl,
			runs: live?.runs ?? [],
			token: settings.token ?? "",
		};
	}

	async function configure(change: Partial<{
		enabled: boolean;
		onUnknown: DirectoryUnknownPolicy;
		onAbsent: DirectoryAbsentPolicy;
		adminGroup: string;
	}>) {
		if (!live) return;

		working = true;
		localFailure = null;

		const { data: settings, error, response } = await api.PATCH(
			"/workspaces/{workspaceId}/directory",
			{
				params: { path: { workspaceId: workspace.id } },
				body: {
					enabled: change.enabled ?? live.connection.enabled,
					onUnknown: change.onUnknown ?? live.connection.onUnknown,
					onAbsent: change.onAbsent ?? live.connection.onAbsent,
					adminGroup: change.adminGroup ?? live.connection.adminGroup,
				},
			}
		);

		working = false;

		if (error || !settings?.connection) {
			localFailure = classify(response.status);

			return;
		}

		loaded = {
			kind: "connected",
			connection: settings.connection,
			scimBaseUrl: settings.scimBaseUrl,
			runs: live.runs,
		};
	}

	async function disconnect() {
		working = true;
		localFailure = null;

		const { error, response } = await api.DELETE("/workspaces/{workspaceId}/directory", {
			params: { path: { workspaceId: workspace.id } },
		});

		working = false;

		if (error) {
			localFailure = classify(response.status);

			return;
		}

		loaded = { kind: "disconnected" };
	}

	async function inspect(runId: string) {
		if (expanded === runId) {
			expanded = null;

			return;
		}

		expanded = runId;

		if (changes[runId]) return;

		const { data: found } = await api.GET(
			"/workspaces/{workspaceId}/directory/runs/{runId}/changes",
			{ params: { path: { workspaceId: workspace.id, runId } } }
		);

		changes = { ...changes, [runId]: found ?? [] };
	}
</script>

<svelte:head><title>Directory · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Directory"
	description="Provision members and team membership from your identity provider."
	Icon={Network}
	meta={view.kind.replaceAll("_", " ")}
>
			{#if failure}
				<Notice variant="destructive" title="Couldn’t update directory settings">
					{failureMessage(failure)}
				</Notice>
			{/if}

			{#if view.kind === "loading"}
				<LoadingStack label="Loading directory settings">
					<Skeleton class="h-28 w-full" />
					<Skeleton class="h-40 w-full" />
				</LoadingStack>
			{:else if view.kind === "unlicensed"}
				<SectionPanel tone="inset">
					<div class="flex flex-col gap-1">
						<Heading>
							Directory synchronization is not part of this instance's licence
						</Heading>
						<SupportingText>
							Signing in through your identity provider stays free and keeps working. Having that
							provider create, update and remove members automatically needs a licence that covers
							it.
						</SupportingText>
					</div>
					<SupportingText>
						Provisioning is never charged per person, and members it already created keep their
						places.
					</SupportingText>
				</SectionPanel>
			{:else if view.kind === "forbidden"}
				<Notice variant="muted" title="You may not manage provisioning here">
					Ask an administrator of {workspace.name}.
				</Notice>
			{:else if view.kind === "unavailable"}
				<Notice variant="destructive" title="Could not load the directory settings">
					Check your connection and reload.
				</Notice>
			{:else if view.kind === "disconnected"}
				<SectionPanel tone="inset">
					<div class="flex flex-col gap-1">
						<Heading>
							Let your identity provider manage who is here
						</Heading>
						<SupportingText>
							Norn speaks SCIM 2.0. Connecting issues a credential you paste into your provider;
							from then on it creates, updates and removes members, and its groups drive team
							membership.
						</SupportingText>
					</div>
					<div>
						<Button onclick={connect} disabled={busy}>
							{busy ? "Connecting…" : "Connect a directory"}
						</Button>
					</div>
				</SectionPanel>
			{:else if live}
				{#if view.kind === "issued"}
					<SectionPanel tone="success">
						<div class="flex flex-col gap-1">
							<Heading>
								Copy this credential now
							</Heading>
							<SupportingText>
								This is the only time it is shown. If you lose it, replace it below.
							</SupportingText>
						</div>
						<CodeBlock value={view.token} />
					</SectionPanel>
				{/if}

				<section class="flex flex-col gap-3">
					<Heading>What the directory changed</Heading>
					<SupportingText>
						{#if live.connection.lastSyncAt}
							Last change from your provider {onDateAndTime(
								live.connection.lastSyncAt,
								workspace.timezone
							)}.
						{:else}
							Nothing has arrived from your provider yet.
						{/if}
					</SupportingText>

					{#if live.runs.length === 0}
						<div
							class="flex flex-col items-center gap-2 rounded-lg border border-line-default bg-paper-0 px-6 py-10 text-center"
						>
							<SupportingText>
								Nothing yet. Every change your provider makes is recorded here, so membership never
								moves without a trace.
							</SupportingText>
						</div>
					{:else}
						<ul class="flex flex-col gap-2">
							{#each live.runs as run (run.id)}
								<li class="rounded-lg border border-line-default bg-paper-0">
									<Button
										variant="row"
										size="entry"
										onclick={() => inspect(run.id)}
										aria-expanded={expanded === run.id}
									>
										<span class="text-sm text-ink-900">{operationLabel(run.operation)}</span>
										<Pill tone={run.outcome === "succeeded" ? "success" : run.outcome === "refused" ? "warning" : "danger"}>
											{run.outcome}
										</Pill>
										<span class="ml-auto text-xs text-muted-foreground">
											{onDateAndTime(run.startedAt, workspace.timezone)}
										</span>
										{#if run.detail}
											<span class="flex-[1_1_100%] text-xs text-muted-foreground">{run.detail}</span>
										{/if}
									</Button>

									{#if expanded === run.id}
										<div class="border-t border-line-subtle px-4 py-3">
											{#if (changes[run.id] ?? []).length === 0}
												<SupportingText size="caption">
													This run changed nothing in the workspace.
												</SupportingText>
											{:else}
												<ul class="flex flex-col gap-2">
													{#each changes[run.id] as change (change.id)}
														<li class="flex flex-wrap items-baseline gap-x-2 text-sm">
															<span class="text-ink-900">{changeLabel(change.kind)}</span>
															<Metadata>{change.subject}</Metadata>
															{#each detailPairs(change) as [key, value] (key)}
																<Metadata>{key}: {value}</Metadata>
															{/each}
														</li>
													{/each}
												</ul>
											{/if}
										</div>
									{/if}
								</li>
							{/each}
						</ul>
					{/if}
				</section>

				<SectionPanel tone="inset">
					<Heading>Point your provider here</Heading>
					<div class="flex flex-col gap-1.5">
						<Label for="scim-url">SCIM base URL</Label>
						<Input id="scim-url" readonly value={`${origin}${live.scimBaseUrl}`} />
					</div>
					<div class="flex flex-wrap gap-2">
						<Button variant="secondary" size="sm" onclick={rotate} disabled={busy}>
							Replace the credential
						</Button>
						<Button variant="ghost" size="sm" onclick={disconnect} disabled={busy}>
							Disconnect
						</Button>
					</div>
				</SectionPanel>

				<SectionDisclosure title="How changes are handled">

					<div class="flex flex-col gap-1.5">
						<Label for="on-unknown">Somebody arrives who is not here yet</Label>
						<Select.Root
							type="single"
							value={live.connection.onUnknown}
							onValueChange={(value) => configure({ onUnknown: value as DirectoryUnknownPolicy })}
							disabled={busy}
						>
							<Select.Trigger id="on-unknown">
								{unknownPolicies.find((p) => p.value === live.connection.onUnknown)?.label}
							</Select.Trigger>
							<Select.Content>
								{#each unknownPolicies as policy (policy.value)}
									<Select.Item value={policy.value} label={policy.label}>{policy.label}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
						<SupportingText size="caption">
							{unknownPolicies.find((p) => p.value === live.connection.onUnknown)?.note}
						</SupportingText>
					</div>

					<div class="flex flex-col gap-1.5">
						<Label for="on-absent">Somebody is removed upstream</Label>
						<Select.Root
							type="single"
							value={live.connection.onAbsent}
							onValueChange={(value) => configure({ onAbsent: value as DirectoryAbsentPolicy })}
							disabled={busy}
						>
							<Select.Trigger id="on-absent">
								{absentPolicies.find((p) => p.value === live.connection.onAbsent)?.label}
							</Select.Trigger>
							<Select.Content>
								{#each absentPolicies as policy (policy.value)}
									<Select.Item value={policy.value} label={policy.label}>{policy.label}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
						<SupportingText size="caption">
							{absentPolicies.find((p) => p.value === live.connection.onAbsent)?.note}
						</SupportingText>
					</div>

					<div class="flex flex-col gap-1.5">
						<Label for="admin-group">Group whose members administer this workspace</Label>
						<Input
							id="admin-group"
							value={live.connection.adminGroup}
							placeholder="norn-admins"
							disabled={busy}
							onchange={(event) => configure({ adminGroup: event.currentTarget.value })}
						/>
						<SupportingText size="caption">
							Everybody else the directory sends is an ordinary member. Leave this empty and the
							directory grants nobody administration. Sync will never remove the last
							administrator.
						</SupportingText>
					</div>
				</SectionDisclosure>
			{/if}
</SettingsPage>
