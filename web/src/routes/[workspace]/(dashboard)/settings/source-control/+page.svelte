<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import Retry from "#lib/components/norn/retry.svelte";
	import { unknownLine } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import { pollWhileVisible } from "#lib/api/polling.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { untrack } from "svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import GitBranch from "@lucide/svelte/icons/git-branch";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import GithubAppPanel from "#lib/source-control/github-app-panel.svelte";
	import VerdictBanner from "#lib/source-control/verdict-banner.svelte";
	import {
		brokenLabel,
		connectionLabel,
		failureMessage,
		providerLabel,
		routingLabel,
		sourceControlConnectPath,
		sourceControlConnectionPath,
		sourceControlIdentitiesPath,
		sourceControlRepositoryPath,
		sourceControlVerdict,
		type SourceControlConnection,
		type SourceControlOutcome,
		type SourceControlView,
	} from "#lib/source-control/source-control.js";
	import { connectSourceControlSchema } from "#lib/source-control/source-control-schema.js";
	import { sourceControlPreviewStates } from "./preview";
	import type { PageData } from "./$types";

	let { data }: { data: PageData } = $props();

	const preview = $derived(
		import.meta.env.DEV
			? sourceControlPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined,
	);

	let connected = $state.raw<{ over: SourceControlView; connection: SourceControlConnection } | null>(
		null
	);
	let failure = $state<string | null>(null);
	let token = "";

	const loaded = $derived<SourceControlView>(preview?.view ?? data.view);
	const view = $derived.by<SourceControlView>(() => {
		if (connected?.over !== loaded) return loaded;
		if (loaded.kind !== "list") {
			return { kind: "list", connections: [connected.connection], repositories: [] };
		}

		return { ...loaded, connections: [connected.connection, ...loaded.connections] };
	});
	const workspace = $derived(page.data.workspace);

	const connections = $derived(view.kind === "list" ? view.connections : []);
	const githubConnection = $derived(
		connections.find((connection) => connection.provider === "github") ?? null,
	);
	const repositories = $derived(view.kind === "list" ? view.repositories : []);
	const repositoriesUnavailable = $derived(
		view.kind === "list" ? Boolean(view.repositoriesUnavailable) : false,
	);

	const shown = $derived(failure ?? (preview?.failure ? failureMessage(preview.failure) : null));
	const shownApplication = $derived(preview?.application ?? data.application);
	const shownNotice = $derived(preview?.notice ?? data.notice);

	const verdict = $derived(
		sourceControlVerdict({
			slug: workspace.slug,
			application: shownApplication,
			connections,
			repositories,
			repositoriesUnavailable,
		}),
	);

	const installRecheckMs = 15_000;

	function deliversCentrally(connectionId: string): boolean {
		return connections.some(
			(connection) => connection.id === connectionId && connection.authKind === "app",
		);
	}

	const refresh = () => invalidate(keys.page(page.route.id));

	// svelte-ignore state_referenced_locally
	const connectForm = superForm(data.form, {
		validators: zod4Client(connectSourceControlSchema),
		resetForm: true,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: ({ formData }) => {
			failure = null;
			token = String(formData.get("token") ?? "");
		},
		onUpdate: ({ form: answered }) => {
			if (answered.message?.kind !== "done") answered.data.token = token;

			token = "";
		},
		onUpdated: ({ form: answered }) => settle(answered.message),
		onError: () => {
			failure = unknownLine;
		},
	});

	const {
		form: connectFields,
		enhance: connectEnhance,
		submitting: connecting,
		message: answered,
		errors: refusedFields,
	} = connectForm;

	let composing = $state(
		untrack(() => $answered?.kind === "failed" || Object.keys($refusedFields).length > 0 || Boolean(preview?.failure))
	);

	if ($answered?.kind === "failed") failure = $answered.line;

	function settle(outcome: SourceControlOutcome<SourceControlConnection> | undefined) {
		if (outcome?.kind === "failed") failure = outcome.line;
		if (outcome?.kind !== "done") return;

		connected = { over: loaded, connection: outcome.value };
		composing = false;
		showSuccess(`${connectionLabel(outcome.value)} is connected`);
		void refresh();
	}

	const awaitingInstall = $derived(
		!preview && data.application.kind === "registered" && !data.application.installed
	);

	$effect(() => {
		if (awaitingInstall) return pollWhileVisible(refresh, installRecheckMs);
	});
</script>

<svelte:head><title>Source control · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Source control"
	description="Connections and repositories that attach code activity to issues."
	Icon={GitBranch}
	meta={`${connections.length} connections / ${repositories.length} repositories`}
>

	{#if view.kind === "loading"}
		<LoadingStack label="Loading source control">
			<Skeleton class="h-24 w-full" />
			<Skeleton class="h-32 w-full" />
		</LoadingStack>
	{:else if view.kind === "forbidden"}
		<Alert.Root>
			<Alert.Title>You cannot manage connections</Alert.Title>
			<Alert.Description>{failureMessage({ kind: "forbidden" })}</Alert.Description>
		</Alert.Root>
	{:else if view.kind === "sealing_unavailable"}
		<Alert.Root variant="destructive">
			<Alert.Title>A token cannot be stored</Alert.Title>
			<Alert.Description>{failureMessage({ kind: "sealing_unavailable" })}</Alert.Description>
		</Alert.Root>
	{:else if view.kind === "unavailable"}
		<LoadFailure resource="source control" retry />
	{:else}
		<VerdictBanner {verdict} />

		<section class="flex flex-col gap-3">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<Heading>Repositories</Heading>
				{#if connections.length > 0 && repositories.length > 0}
					<Button variant="secondary" href={sourceControlConnectPath(workspace.slug)}>
						Connect a repository
					</Button>
				{/if}
			</div>

			{#if repositoriesUnavailable}
				<Alert.Root variant="destructive">
					<TriangleAlert class="size-icon-row shrink-0" aria-hidden="true" />
					<Alert.Title>The connected repositories could not be read</Alert.Title>
					<Alert.Description>
						This is not the same as having none. Until this loads, what Norn watches is unknown —
						check your connection and try again.
					</Alert.Description>
					<Alert.Action placement="below"><Retry /></Alert.Action>
				</Alert.Root>
			{:else if repositories.length === 0}
				<Empty.Root>
					<Empty.Media variant="icon"><Chisel name="branch" /></Empty.Media>
					<Empty.Header>
						<Empty.Title>No repositories connected</Empty.Title>
						<Empty.Description>
						Norn is watching nothing yet, so every event GitHub sends is discarded. Connect a
						repository and its branches, commits and pull requests start reaching their issues.
						</Empty.Description>
					</Empty.Header>
					{#if connections.length > 0}
						<Empty.Content>
							<Button href={sourceControlConnectPath(workspace.slug)}>Connect a repository</Button>
						</Empty.Content>
					{/if}
				</Empty.Root>
			{:else}
				<ul class="flex flex-col gap-3">
					{#each repositories as repository (repository.id)}
						<li
							class="flex flex-col gap-2 rounded-lg border border-line-subtle p-4 sm:flex-row sm:items-start sm:justify-between"
						>
							<div class="flex min-w-0 flex-col gap-1">
								<p class="truncate text-sm font-medium text-ink-900">
									{providerLabel(repository.provider)} · {repository.fullName}
								</p>
								<SupportingText>
									Watching for “{repository.mirrorLabel}”. {routingLabel(repository)}.
								</SupportingText>
								{#if !repository.hookInstalled && !deliversCentrally(repository.connectionId)}
									<p class="flex items-center gap-1.5 text-sm text-warning">
										<TriangleAlert class="size-icon-row shrink-0" aria-hidden="true" />
										The webhook is not installed yet — the sweep is carrying it.
									</p>
								{/if}
							</div>
							<Button
								variant="secondary"
								href={sourceControlRepositoryPath(workspace.slug, repository.id)}
							>
								Manage
							</Button>
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<section class="flex flex-col gap-3">
			<Heading>Connections</Heading>

			{#if connections.length === 0}
				<SupportingText>
					No credential is held yet. Add one below, then attach the repositories it reaches.
				</SupportingText>
			{:else}
				<ul class="flex flex-col gap-3">
					{#each connections as connection (connection.id)}
						<li
							class="flex flex-col gap-2 rounded-lg border border-line-subtle p-4 sm:flex-row sm:items-start sm:justify-between"
						>
							<div class="flex min-w-0 flex-col gap-1">
								<p class="truncate text-sm font-medium text-ink-900">
									{providerLabel(connection.provider)} · {connectionLabel(connection)}
								</p>
								{#if connection.status === "broken"}
									<p class="flex items-center gap-1.5 text-sm text-destructive">
										<TriangleAlert class="size-icon-row shrink-0" aria-hidden="true" />
										Not working — {brokenLabel(connection)}.
									</p>
								{:else if connection.verifiedAt && connection.authKind === "app"}
									<SupportingText>
										Working. Acting as {connection.identityLogin ?? "an installation"}.
									</SupportingText>
								{:else if connection.verifiedAt}
									<SupportingText>
										Working. Token ending {connection.tokenHint}.
									</SupportingText>
								{/if}
							</div>
							<Button
								variant="secondary"
								href={sourceControlConnectionPath(workspace.slug, connection.id)}
							>
								Manage
							</Button>
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<section class="flex flex-col gap-2 rounded-lg border border-line-subtle p-4">
			<Heading>Platform identities</Heading>
			<SupportingText>
				Say who each member is on each platform. Until somebody is mapped, an assignee does not
				cross in either direction — Norn will not guess from a handle that resembles a name.
			</SupportingText>
			<Button
				variant="secondary"
				href={sourceControlIdentitiesPath(workspace.slug)}
				class="self-start"
			>
				Manage identities
			</Button>
		</section>

		<GithubAppPanel
			workspaceId={workspace.id}
			workspaceSlug={workspace.slug}
			application={shownApplication}
			notice={shownNotice}
			connectedTo={githubConnection ? connectionLabel(githubConnection) : null}
			repositoryCount={repositories.length}
			connectHref={sourceControlConnectPath(workspace.slug)}
		/>

		<details bind:open={composing} class="rounded-lg border border-line-subtle p-4">
			<summary
				class="cursor-pointer text-md font-medium tracking-snug text-ink-900 marker:text-muted-foreground"
			>
				Connect without the application
			</summary>

			<form method="POST" action="?/connect" use:connectEnhance class="mt-4 flex flex-col gap-4">
				<SupportingText>
					GitLab and Gitea have no application to install, so they are reached with a token. GitHub
					accepts one too, until an application is set up.
				</SupportingText>

			<Form.Field form={connectForm} name="provider">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Platform</Form.Label>
						<NativeSelect.Root
							{...props}
							disabled={$connecting}
							bind:value={$connectFields.provider}
						>
							<NativeSelect.Option value="github">GitHub</NativeSelect.Option>
							<NativeSelect.Option value="gitlab">GitLab</NativeSelect.Option>
						</NativeSelect.Root>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Field form={connectForm} name="baseUrl">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Address</Form.Label>
						<Input
							{...props}
							disabled={$connecting}
							bind:value={$connectFields.baseUrl}
							placeholder="Leave empty for the public platform"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					Set this for GitHub Enterprise or a self-hosted GitLab.
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Field form={connectForm} name="label">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Name</Form.Label>
						<Input
							{...props}
							disabled={$connecting}
							bind:value={$connectFields.label}
							placeholder="Whose account this token belongs to"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					Left empty, the account the token belongs to is used.
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Field form={connectForm} name="token">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Personal access token</Form.Label>
						<Input
							{...props}
							disabled={$connecting}
							type="password"
							autocomplete="off"
							bind:value={$connectFields.token}
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					The connection reaches exactly as far as this token does. It is stored encrypted and
					never shown again.
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

				{#if shown}
					<Notice variant="destructive" title="Couldn’t update source control">{shown}</Notice>
				{/if}

				<div class="flex flex-wrap gap-2">
					<Button type="submit" loading={$connecting}>
						{$connecting ? "Checking the token" : "Hold it"}
					</Button>
				</div>
			</form>
		</details>
	{/if}
</SettingsPage>
