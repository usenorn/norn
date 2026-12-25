<script lang="ts">
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { attempt, outcomeLine, unknownLine } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import CircleCheck from "@lucide/svelte/icons/circle-check";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

	import { api } from "#lib/api/index.js";
	import { onDateAndTime } from "#lib/time.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import {
		brokenLabel,
		capabilityLabel,
		connectionLabel,
		failureMessage,
		refusalLine,
		providerLabel,
		routingLabel,
		sourceControlConnectPath,
		sourceControlPath,
		sourceControlRepositoryPath,
		type SourceControlConnection,
		type SourceControlDetailView,
	} from "#lib/source-control/source-control.js";
	import { replaceTokenSchema } from "#lib/source-control/source-control-schema.js";
	import { sourceControlDetailPreviewStates } from "./preview";
	import type { PageData } from "./$types";
	import SettingsBackBar from "#lib/settings/settings-back-bar.svelte";
	import SettingsBody from "#lib/settings/settings-body.svelte";

	let { data }: { data: PageData } = $props();

	const preview = $derived(
		import.meta.env.DEV
			? sourceControlDetailPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined,
	);

	let held = $state.raw<{ over: SourceControlDetailView; connection: SourceControlConnection } | null>(
		null
	);
	let checking = $state(false);
	let checkFailure = $state<string | null>(null);
	let tokenFailure = $state<string | null>(null);
	let confirming = $state(false);
	let token = "";

	const loaded = $derived<SourceControlDetailView>(preview?.view ?? data.view);
	const view = $derived<SourceControlDetailView>(
		held?.over === loaded && loaded.kind === "detail"
			? { ...loaded, connection: held.connection }
			: loaded
	);
	const workspace = $derived(page.data.workspace);
	const timezone = $derived(page.data.session?.account?.timezone ?? "UTC");

	const shown = $derived(checkFailure ?? (preview?.failure ? failureMessage(preview.failure) : null));
	const refresh = () => invalidate(keys.page(page.route.id));

	function replace(connection: SourceControlConnection) {
		held = { over: loaded, connection };
		void refresh();
	}

	// svelte-ignore state_referenced_locally
	const tokenForm = superForm(data.form, {
		validators: zod4Client(replaceTokenSchema),
		resetForm: true,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: ({ formData }) => {
			tokenFailure = null;
			token = String(formData.get("token") ?? "");
		},
		onUpdate: ({ form: answered }) => {
			if (answered.message?.kind !== "done") answered.data.token = token;

			token = "";
		},
		onUpdated: ({ form: answered }) => {
			if (answered.message?.kind !== "done") return;

			checkFailure = null;
			replace(answered.message.value);
			showSuccess(`Token replaced. Now using the one ending ${answered.message.value.tokenHint}`);
		},
		onError: () => {
			tokenFailure = unknownLine;
		},
	});

	const { form: tokenFields, enhance: tokenEnhance, submitting: replacing } = tokenForm;

	async function verify() {
		if (view.kind !== "detail" || checking) return;

		const { id } = view.connection;

		checking = true;
		checkFailure = null;

		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/source-control/connections/{connectionId}/verify", {
					params: { path: { workspaceId: workspace.id, connectionId: id } },
				}),
		});

		checking = false;

		if (outcome.kind === "done") {
			replace(outcome.value);
			showSuccess("Checked just now. It is working");

			return;
		}

		checkFailure = outcomeLine(
			outcome,
			outcome.kind === "refused" ? refusalLine(outcome.problem) : ""
		);
		void refresh();
	}

	async function disconnect(): Promise<string | null> {
		if (view.kind !== "detail") return null;

		const { connection } = view;
		const outcome = await attempt({
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/source-control/connections/{connectionId}", {
					params: { path: { workspaceId: workspace.id, connectionId: connection.id } },
				}),
		});

		if (outcome.kind !== "done") {
			return outcomeLine(outcome, outcome.kind === "refused" ? refusalLine(outcome.problem) : "");
		}

		await goto(sourceControlPath(workspace.slug));
		showSuccess(`${connectionLabel(connection)} is disconnected`);

		return null;
	}
</script>

<svelte:head>
	<title>
		{view.kind === "detail" ? connectionLabel(view.connection) : "Connection"} · Source control ·
		{workspace.name} · Norn
	</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<SettingsBody>
		{#snippet header()}
			<SettingsBackBar href={sourceControlPath(workspace.slug)} label="Source control" />
		{/snippet}
		<div class="flex flex-col gap-1">
			<Heading as="h1">
				{#if view.kind === "detail"}
					{providerLabel(view.connection.provider)} · {connectionLabel(view.connection)}
				{:else}
					Connection
				{/if}
			</Heading>
		</div>

		{#if view.kind === "loading"}
			<SupportingText>Reading this connection…</SupportingText>
		{:else if view.kind === "not_found"}
			<Alert.Root>
				<Alert.Title>That connection is gone</Alert.Title>
				<Alert.Description>
					It may have been removed. <a href={sourceControlPath(workspace.slug)} class="underline">
						Back to source control
					</a>.
				</Alert.Description>
			</Alert.Root>
		{:else if view.kind === "forbidden"}
			<Alert.Root>
				<Alert.Title>You cannot manage connections</Alert.Title>
				<Alert.Description>{failureMessage({ kind: "forbidden" })}</Alert.Description>
			</Alert.Root>
		{:else if view.kind === "unavailable"}
			<LoadFailure resource="this connection" retry />
		{:else}
			<SectionPanel>
				<Heading>Health</Heading>

				{#if view.connection.status === "broken"}
					<p class="flex items-start gap-1.5 text-sm text-destructive">
						<TriangleAlert class="mt-0.5 size-icon-row shrink-0" aria-hidden="true" />
						<span>
							Not working — {brokenLabel(view.connection)}.
							{#if view.connection.brokenDetail}
								{view.connection.brokenDetail}
							{/if}
						</span>
					</p>
				{:else}
					<p class="flex items-center gap-1.5 text-sm text-muted-foreground">
						<CircleCheck class="size-icon-row shrink-0 text-success" aria-hidden="true" />
						Working.
						{#if view.connection.verifiedAt}
							Last proved {onDateAndTime(view.connection.verifiedAt, timezone)}.
						{/if}
					</p>
				{/if}

				<dl class="flex flex-col gap-2 text-sm">
					{#if view.connection.identityLogin}
						<div class="flex flex-col gap-0.5">
							<dt class="text-muted-foreground">Acting as</dt>
							<dd class="text-ink-900">{view.connection.identityLogin}</dd>
						</div>
					{/if}
					{#if view.connection.authKind === "app"}
						<div class="flex flex-col gap-0.5">
							<dt class="text-muted-foreground">Credential</dt>
							<dd class="text-ink-900">
								An installation on {view.connection.accountLogin ?? "the platform"}. Norn mints a
								short-lived token as it works; nobody's personal token is held.
							</dd>
						</div>
					{:else}
						<div class="flex flex-col gap-0.5">
							<dt class="text-muted-foreground">Token</dt>
							<dd class="text-ink-900">Ending {view.connection.tokenHint}</dd>
						</div>
					{/if}
					{#if view.connection.baseUrl}
						<div class="flex flex-col gap-0.5">
							<dt class="text-muted-foreground">Address</dt>
							<dd class="font-mono text-xs break-all text-ink-900">{view.connection.baseUrl}</dd>
						</div>
					{/if}
				</dl>

				{#if view.connection.allowPrivateAddress || view.connection.caCertificateSet}
					<SupportingText size="caption">
						{#if view.connection.allowPrivateAddress}
							Reaching an address on your own network is allowed for this connection.
						{/if}
						{#if view.connection.caCertificateSet}
							It trusts a certificate authority you supplied.
						{/if}
					</SupportingText>
				{/if}

				{#if view.connection.missingCapabilities?.length}
					<div class="flex flex-col gap-1 rounded-md border border-line-subtle p-3">
						<p class="text-sm text-ink-900">This platform does not offer everything Norn uses</p>
						<ul class="flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-muted-foreground">
							{#each view.connection.missingCapabilities as capability (capability)}
								<li>{capabilityLabel(capability)}</li>
							{/each}
						</ul>
						<SupportingText size="caption">
							Everything else works as usual. Nothing here fails quietly — it is simply not
							available on this target.
						</SupportingText>
					</div>
				{/if}

				<div class="flex flex-wrap gap-2">
					<Button variant="secondary" onclick={verify} loading={checking}>
						{checking ? "Asking the platform" : "Check it now"}
					</Button>
				</div>
				<ControlFailure line={shown} />
			</SectionPanel>

			<SectionPanel>
				<Heading>Repositories</Heading>

				{#if view.repositoriesUnavailable}
					<LoadFailure resource="its repositories" retry />
				{:else if view.repositories.length === 0}
					<SupportingText>
						This credential reaches nothing yet, so every event it is sent is discarded.
					</SupportingText>
					<Button
						href={sourceControlConnectPath(workspace.slug) + `?connection=${view.connection.id}`}
						class="self-start"
					>
						Connect a repository
					</Button>
				{:else}
					<ul class="flex flex-col gap-2">
						{#each view.repositories as repository (repository.id)}
							<li class="flex items-start justify-between gap-2">
								<span class="flex min-w-0 flex-col">
									<a
										href={sourceControlRepositoryPath(workspace.slug, repository.id)}
										class="truncate text-sm text-ink-900 underline-offset-2 hover:underline"
									>
										{repository.fullName}
									</a>
									<Metadata>{routingLabel(repository)}</Metadata>
								</span>
								{#if !repository.hookInstalled}
									<span class="shrink-0 text-xs text-muted-foreground">no webhook</span>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
			</SectionPanel>

			{#if view.connection.authKind === "app"}
				<section class="flex flex-col gap-2 rounded-lg border border-line-subtle p-4">
					<Heading>Change what this reaches</Heading>
					<SupportingText>
						There is no token to replace. Widen or narrow what Norn sees by changing the
						repositories the installation is granted, on the platform.
					</SupportingText>
					{#if data.installUrl}
						<Button variant="secondary" href={data.installUrl} rel="external" class="self-start">
							Change it on {providerLabel(view.connection.provider)}
						</Button>
					{/if}
				</section>
			{:else}
			<form
				method="POST"
				action="?/replaceToken"
				use:tokenEnhance
				class="flex flex-col gap-4 rounded-lg border border-line-subtle p-4"
			>
				<Heading>Replace the token</Heading>
				<SupportingText>
					The new token is proved against the platform before the old one is discarded.
				</SupportingText>

				<Form.Field form={tokenForm} name="token">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Personal access token</Form.Label>
							<Input {...props} type="password" autocomplete="off" disabled={$replacing} bind:value={$tokenFields.token} />
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>

				<div class="flex flex-wrap gap-2">
					<Button type="submit" loading={$replacing}>
						{$replacing ? "Checking the token" : "Replace it"}
					</Button>
				</div>
				<ControlFailure line={tokenFailure} />
			</form>
			{/if}

			<SectionPanel tone="danger">
				<Heading>Stop using this credential</Heading>
				<SupportingText>
					Every repository under it is disconnected and its webhook removed. Links and mirrors
					already on issues stay exactly as readable.
				</SupportingText>

				<Button variant="secondary" onclick={() => (confirming = true)} class="self-start">
					Disconnect
				</Button>
			</SectionPanel>
		{/if}
	</SettingsBody>
</div>

{#if view.kind === "detail"}
	<ConfirmDialog
		bind:open={confirming}
		title="Disconnect {connectionLabel(view.connection)}?"
		description="Every repository under it is disconnected and its webhook removed. Links and mirrors already on issues stay exactly as readable."
		action="Disconnect"
		onconfirm={disconnect}
	/>
{/if}
