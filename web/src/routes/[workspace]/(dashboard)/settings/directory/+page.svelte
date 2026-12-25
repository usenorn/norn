<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import OneTimeSecret from "#lib/components/norn/one-time-secret.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Pill from "#lib/components/norn/pill.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import Network from "@lucide/svelte/icons/network";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { LastGood } from "#lib/settings/last-good.js";
	import StaleNotice from "#lib/settings/stale-notice.svelte";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import AdminGroupForm from "#lib/directory/admin-group-form.svelte";
	import RunChanges from "#lib/directory/run-changes.svelte";
	import type { ApiResult } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import { pollWhileVisible } from "#lib/api/polling.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import { api } from "#lib/api/index.js";
	import {
		absentPolicies,
		directoryFailure,
		failureMessage,
		operationLabel,
		unknownPolicies,
		type DirectoryAbsentPolicy,
		type DirectoryConnection,
		type DirectorySettings,
		type DirectoryUnknownPolicy,
		type DirectoryView,
		withConnection,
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

	const awaitedSyncMs = 15_000;

	let issued = $state<string | null>(null);
	let secretPanel = $state<HTMLElement | null>(null);
	let connecting = $state(false);
	let connectFailure = $state<string | null>(null);
	let confirmation = $state<"rotate" | "disconnect">("rotate");
	let confirming = $state(false);
	let expanded = $state<string | null>(null);

	const refresh = () => invalidate(keys.page(page.route.id));
	const edits = new SettingEdits<DirectoryView>(refresh);
	const workspace = $derived(page.data.workspace);
	const lastGood = new LastGood<DirectoryView>((read, last) =>
		read.kind === "connected" && last.kind === "connected" && read.runs === null
			? { ...read, runs: last.runs }
			: read
	);
	const reading = $derived(lastGood.read(workspace.id, preview?.view ?? data.view));
	const loaded = $derived(reading.view);
	const view = $derived(edits.over(loaded));
	const token = $derived(issued ?? (view.kind === "issued" ? view.token : null));
	const awaiting = $derived(view.kind === "connected" && !view.connection.lastSyncAt);
	const live = $derived(view.kind === "connected" || view.kind === "issued" ? view : null);
	const origin = $derived(page.url.origin);

	$effect(() => {
		if (awaiting && !token && !preview) return pollWhileVisible(refresh, awaitedSyncMs);
	});

	const refusedLine = (problem: unknown) =>
		failureMessage(directoryFailure((problem as { status?: number })?.status ?? 0));

	function connectedTo(settings: DirectorySettings) {
		return (held: DirectoryView): DirectoryView =>
			settings.connection
				? {
						kind: "connected",
						connection: settings.connection,
						scimBaseUrl: settings.scimBaseUrl,
						runs: held.kind === "connected" || held.kind === "issued" ? held.runs : [],
					}
				: held;
	}

	function keepToken(run: () => Promise<ApiResult<DirectorySettings>>) {
		return edits.perform({
			control: "credential",
			loaded: () => loaded,
			run,
			confirmed: (settings) => {
				issued = settings.token ?? null;

				return connectedTo(settings);
			},
			refused: refusedLine,
		});
	}

	async function connect() {
		connecting = true;
		connectFailure = await keepToken(() =>
			api.POST("/workspaces/{workspaceId}/directory", {
				params: { path: { workspaceId: workspace.id } },
			})
		);
		connecting = false;
	}

	function rotate() {
		return keepToken(() =>
			api.POST("/workspaces/{workspaceId}/directory/token", {
				params: { path: { workspaceId: workspace.id } },
			})
		);
	}

	function disconnect() {
		return edits.perform({
			control: "disconnect",
			loaded: () => loaded,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/directory", {
					params: { path: { workspaceId: workspace.id } },
				}),
			confirmed: () => {
				issued = null;

				return (): DirectoryView => ({ kind: "disconnected" });
			},
			refused: refusedLine,
		});
	}

	type Handling = Pick<DirectoryConnection, "onUnknown" | "onAbsent" | "adminGroup">;

	function configure(control: keyof Handling, change: Partial<Handling>) {
		return edits.perform({
			control,
			loaded: () => loaded,
			change: withConnection((held) => ({ ...held, ...change })),
			run: (held) => {
				if (held.kind !== "connected" && held.kind !== "issued") {
					return Promise.resolve({ error: { status: 409 } });
				}

				const { enabled, onUnknown, onAbsent, adminGroup } = held.connection;

				return api.PATCH("/workspaces/{workspaceId}/directory", {
					params: { path: { workspaceId: workspace.id } },
					body: { enabled, onUnknown, onAbsent, adminGroup, ...change },
				});
			},
			confirmed: connectedTo,
			refused: refusedLine,
		});
	}

	function ask(next: typeof confirmation) {
		confirmation = next;
		confirming = true;
	}
</script>

<svelte:head><title>Directory · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Directory"
	description="Provision members and team membership from your identity provider."
	Icon={Network}
	meta={view.kind.replaceAll("_", " ")}
>
			{#if preview?.failure}
				<Notice variant="destructive" title="Couldn’t update directory settings">
					{failureMessage(preview.failure)}
				</Notice>
			{/if}

			{#if reading.missed}
				<StaleNotice />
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
				<LoadFailure resource="the directory settings" retry />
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
						<Button onclick={connect} loading={connecting || preview?.busy}>Connect a directory</Button>
						<ControlFailure line={connectFailure} />
					</div>
				</SectionPanel>
			{:else if live}
				{#if token}
					<OneTimeSecret
						title="Copy this credential now"
						value={token}
						label="Copy credential"
						ondone={() => (issued = null)}
						bind:panel={secretPanel}
					>
						This is the only time it is shown. If you lose it, replace it below.
					</OneTimeSecret>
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

					{#if live.runs === null}
						<LoadFailure resource="what the directory changed" retry />
					{:else if live.runs.length === 0}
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
										onclick={() => (expanded = expanded === run.id ? null : run.id)}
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
										<RunChanges workspaceId={workspace.id} runId={run.id} />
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
						<Button variant="secondary" size="sm" onclick={() => ask("rotate")}>
							Replace the credential
						</Button>
						<Button variant="ghost" size="sm" onclick={() => ask("disconnect")}>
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
							onValueChange={(value) => configure("onUnknown", { onUnknown: value as DirectoryUnknownPolicy })}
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
						<ControlFailure line={edits.failure("onUnknown")} />
					</div>

					<div class="flex flex-col gap-1.5">
						<Label for="on-absent">Somebody is removed upstream</Label>
						<Select.Root
							type="single"
							value={live.connection.onAbsent}
							onValueChange={(value) => configure("onAbsent", { onAbsent: value as DirectoryAbsentPolicy })}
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
						<ControlFailure line={edits.failure("onAbsent")} />
					</div>

					<AdminGroupForm
						adminGroup={live.connection.adminGroup}
						onsave={async (adminGroup) => {
							const line = await configure("adminGroup", { adminGroup });

							if (!line) showSuccess("Administrator group saved.");

							return line;
						}}
					/>
				</SectionDisclosure>
			{/if}
</SettingsPage>

<ConfirmDialog
	bind:open={confirming}
	title={confirmation === "rotate" ? "Replace the credential?" : "Disconnect the directory?"}
	description={confirmation === "rotate"
		? "Your provider cannot make changes here until you paste the new credential into it. The one it has now stops working at once."
		: "Your provider stops creating, updating and removing people here. Everybody who is here now stays as they are."}
	action={confirmation === "rotate" ? "Replace credential" : "Disconnect"}
	onconfirm={() => (confirmation === "rotate" ? rotate() : disconnect())}
	landing={() => secretPanel}
/>
