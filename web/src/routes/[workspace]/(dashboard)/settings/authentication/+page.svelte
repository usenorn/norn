<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { afterNavigate, goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { keys } from "#lib/api/keys.js";
	import { page } from "$app/state";
	import { defaultValues, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import KeyRound from "@lucide/svelte/icons/key-round";
	import ShieldCheck from "@lucide/svelte/icons/shield-check";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SsoNotice from "#lib/workspace/sso-notice.svelte";
	import { attempt, unknownLine, type Outcome } from "#lib/api/attempt.js";
	import { api } from "#lib/api/index.js";
	import { onDate } from "#lib/time.js";
	import { ssoConnectionSchema } from "#lib/workspace/sso-schema.js";
	import DomainsPanel from "#lib/workspace/domains-panel.svelte";
	import EnforcementPanel from "#lib/workspace/enforcement-panel.svelte";
	import SamlPanel from "#lib/workspace/saml-panel.svelte";
	import {
		failureMessage,
		oidcValues,
		saveFailure,
		stageAdvice,
		type OidcConnection,
		type SaveProblem,
		type SamlConnection,
		type SsoFailure,
		type SsoOutcome,
		type SsoProtocol,
		type SsoProviderConfiguration,
	} from "#lib/workspace/sso.js";
	import { authenticationPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const formId = "sso-connection-form";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? authenticationPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let chosen = $state<SsoProtocol | null>(null);
	let entry = $state.raw<SsoOutcome>({ kind: "idle" });
	let liveOutcome = $state.raw<SsoOutcome>({ kind: "idle" });
	let changed = $state.raw<{
		over: SsoProviderConfiguration;
		value: SsoProviderConfiguration;
	} | null>(null);
	let discovered = $state("");
	let confirmingRemove = $state(false);
	let discovering = $state(false);
	let testing = $state(false);
	let holdingCodes = $state(false);
	let samlDraft = $state(0);

	const configuration = $derived<SsoProviderConfiguration>(
		preview?.configuration ??
			(changed?.over === data.configuration ? changed.value : data.configuration)
	);
	const outcome = $derived<SsoOutcome>(preview?.outcome ?? liveOutcome);
	const workspace = $derived(data.workspace);
	const connection = $derived<OidcConnection | null>(
		configuration.kind === "oidc" ? configuration.connection : null
	);
	const samlConnection = $derived<SamlConnection | null>(
		configuration.kind === "saml" ? configuration.connection : null
	);
	const configured = $derived<SsoProtocol | null>(
		configuration.kind === "oidc" ? "oidc" : configuration.kind === "saml" ? "saml" : null
	);
	const protocol = $derived<SsoProtocol>(chosen ?? configured ?? "oidc");
	const replacing = $derived(configured !== null && configured !== protocol);
	const redirectUri = $derived(
		connection?.redirectUri ?? `${page.url.origin}/v1/sso/oidc/callback`
	);
	const entryPoint = $derived(`${page.url.origin}/sso?workspace=${workspace.slug}`);
	const anyConnection = $derived(connection !== null || samlConnection !== null);
	// svelte-ignore state_referenced_locally
	const form = superForm(data.oidcForm, {
		id: formId,
		validators: zod4Client(ssoConnectionSchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: () => {
			quieten();
		},
		onUpdated: ({ form: posted }) => {
			liveOutcome = posted.message ?? { kind: "idle" };
			if (posted.message?.kind === "saved") void saved();
		},
		onError: () => {
			liveOutcome = { kind: "failed", failure: { kind: "unavailable" } };
		},
	});
	const { form: formData, errors, enhance, submitting, tainted } = form;

	const busy = $derived(
		discovering || testing || (preview?.discovering ?? false) || $submitting
	);
	const unsaved = $derived(form.isTainted($tainted));
	const endpoints = $derived(
		[
			["Authorization", $formData.authorizationEndpoint],
			["Token", $formData.tokenEndpoint],
			["JWKS", $formData.jwksUri],
		].filter(([, value]) => value)
	);

	$effect(() => {
		if (preview && connection) formData.set(oidcValues(connection), { taint: false });
	});

	afterNavigate(() => {
		if (page.url.searchParams.get("tested") !== "1") return;

		const next = new URL(page.url.href);

		entry = { kind: "verified" };
		next.searchParams.delete("tested");
		void goto(next, { replace: true, reset: false });
	});

	function quieten() {
		entry = { kind: "idle" };
		liveOutcome = { kind: "idle" };
		discovered = "";
	}

	async function saved() {
		await invalidate(keys.page(page.route.id));
		chosen = null;
	}

	async function discover() {
		if (!$formData.issuer) {
			$errors.issuer = ["Enter the issuer URL from your provider."];

			return;
		}

		discovering = true;
		quieten();

		const answer = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/sso/oidc/discover", {
					params: { path: { workspaceId: workspace.id } },
					body: { issuer: $formData.issuer },
				}),
		});

		discovering = false;

		if (answer.kind !== "done") {
			const failure = failureOf(answer);

			$errors.issuer = [
				failure.kind === "stage"
					? `${failureMessage(failure)} ${stageAdvice[failure.stage]}`
					: failureMessage(failure),
			];

			return;
		}

		const read = answer.value;

		formData.update((current) => ({
			...current,
			manual: false,
			issuer: read.issuer || current.issuer,
			authorizationEndpoint: read.authorizationEndpoint,
			tokenEndpoint: read.tokenEndpoint,
			jwksUri: read.jwksUri,
			userinfoEndpoint: read.userinfoEndpoint ?? "",
		}));
		$errors.issuer = undefined;
		discovered = read.issuer || $formData.issuer;
	}

	function failureOf(answer: Exclude<Outcome<unknown>, { kind: "done" }>): SsoFailure {
		return answer.kind === "refused"
			? saveFailure(answer.problem as SaveProblem)
			: { kind: "unavailable" };
	}

	async function test() {
		testing = true;
		quieten();

		const answer = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/sso/oidc/test", {
					params: { path: { workspaceId: workspace.id } },
				}),
		});

		if (answer.kind === "done") {
			window.location.assign(answer.value.authorizationUrl);

			return;
		}

		testing = false;
		liveOutcome = { kind: "failed", failure: failureOf(answer) };
	}

	async function remove(): Promise<string | null> {
		const answer = await attempt({
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/sso", {
					params: { path: { workspaceId: workspace.id } },
				}),
		});

		if (answer.kind === "unknown") return unknownLine;
		if (answer.kind === "refused") return failureMessage(failureOf(answer));

		quieten();
		entry = { kind: "removed" };
		chosen = null;
		changed = { over: data.configuration, value: { kind: "unconfigured" } };
		form.reset({ data: defaultValues(zod4(ssoConnectionSchema)) });
		await invalidate(keys.page(page.route.id));
		samlDraft += 1;

		return null;
	}
</script>

<svelte:window
	onpageshow={(event) => {
		if (event.persisted) testing = false;
	}}
/>

<svelte:head><title>Authentication · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Authentication"
	description="How members prove who they are when they enter this workspace."
	Icon={KeyRound}
	meta={anyConnection ? "provider connected" : "password sign-in"}
>
			{#if configuration.kind === "loading"}
				<LoadingStack label="Loading authentication settings">
					<Skeleton class="h-8 w-56" />
					<Skeleton class="h-48 w-full" />
				</LoadingStack>
			{:else if configuration.kind === "forbidden"}
				<Notice variant="destructive" title="You cannot change this">
					Only an administrator of {workspace.name} can set up single sign-on.
				</Notice>
			{:else if configuration.kind === "unavailable"}
				<LoadFailure resource="the single sign-on settings" retry />
			{:else}
				<SsoNotice outcome={entry} workspaceName={workspace.name} />

				{#if anyConnection}
					<div class="flex flex-col gap-1 rounded-lg border border-line-subtle p-3">
						<Eyebrow class="text-ink-600">Status</Eyebrow>
						{#if connection?.verifiedAt ?? samlConnection?.verifiedAt}
							<p class="text-md leading-normal text-ink-900">
								Tested successfully on {onDate((connection?.verifiedAt ?? samlConnection?.verifiedAt)!, workspace.timezone)}.
							</p>
						{:else}
							<p class="text-md leading-normal text-ink-900">Not tested yet.</p>
							<SupportingText>
								Test the connection before you tell anyone to use it. A test is a real round trip
								through your provider and back.
							</SupportingText>
						{/if}
					</div>
				{/if}

				{#if anyConnection}
					<EnforcementPanel
						{workspace}
						enforcement={preview?.enforcement ?? data.enforcement}
						codes={preview?.codes ?? { kind: "none" }}
						bind:holding={holdingCodes}
					/>
				{/if}

				<SectionDisclosure title="Provider configuration" expanded={!anyConnection || outcome.kind === "failed" || chosen !== null}>
					<section class="flex flex-col gap-2">
						<div class="flex flex-col gap-1">
							<Heading>Protocol</Heading>
							<SupportingText>
								A workspace uses one provider. Choosing the other protocol replaces the one
								configured now.
							</SupportingText>
						</div>

						<div class="flex flex-wrap gap-2">
							{#each [["oidc", "OpenID Connect"], ["saml", "SAML 2.0"]] as [value, label] (value)}
								<Button
									variant={protocol === value ? "default" : "secondary"}
									size="sm"
									disabled={busy}
									onclick={() => (chosen = value as SsoProtocol)}
								>
									{label}
								</Button>
							{/each}
						</div>

						{#if replacing}
							<Notice variant="warning" title="This replaces your current provider">
								Saving {protocol === "saml" ? "a SAML" : "an OpenID Connect"} provider removes the
								{configured === "saml" ? "SAML" : "OpenID Connect"} one. People already signed in
								stay signed in.
							</Notice>
						{/if}
					</section>

					<section class="flex flex-col gap-2">
						<div class="flex flex-col gap-1">
							<Heading>
								{protocol === "saml"
									? "Single sign-on with SAML 2.0"
									: "Single sign-on with OpenID Connect"}
							</Heading>
							<SupportingText>
								Members of {workspace.name} sign in through your identity provider instead of a Norn
								password. This is available on every Norn instance, including self-hosted, at no
								cost.
							</SupportingText>
						</div>

						<div class="flex flex-col gap-1 rounded-lg border border-line-subtle p-3">
							<Eyebrow class="text-ink-600">Redirect URI</Eyebrow>
							<span class="font-mono text-sm break-all text-ink-900">{redirectUri}</span>
							<SupportingText>
								Register this exactly, in your provider's app configuration, before testing.
							</SupportingText>
						</div>

						{#if connection}
							<div class="flex flex-col gap-1 rounded-lg border border-line-subtle p-3">
								<Eyebrow class="text-ink-600">Sign-in address</Eyebrow>
								<span class="font-mono text-sm break-all text-ink-900">{entryPoint}</span>
								<SupportingText>
									Send members here to sign in through your provider.
								</SupportingText>
							</div>
						{/if}
					</section>

					<div hidden={protocol !== "saml"}>
						{#key samlDraft}
							<div class="flex min-w-0 flex-col gap-5">
								<SamlPanel
									{workspace}
									connection={samlConnection}
									form={data.samlForm}
									previewed={preview !== undefined}
									onoutcome={(next) => {
										entry = { kind: "idle" };
										liveOutcome = next;
									}}
									onsaved={saved}
								/>
							</div>
						{/key}
					</div>

					{#if protocol === "oidc"}
						<form
							id={formId}
							method="POST"
							action="?/oidc"
							use:enhance
							class="flex flex-col gap-4"
						>
							<Form.Field {form} name="issuer">
								<Form.Control>
									{#snippet children({ props })}
										<Form.Label>Issuer URL</Form.Label>
										<div class="flex gap-2">
											<Input
												{...props}
												class="flex-1"
												placeholder="https://login.example.com"
												autocapitalize="none"
												spellcheck="false"
												disabled={busy}
												bind:value={$formData.issuer}
											/>
											<Button
												type="button"
												variant="secondary"
												disabled={busy}
												loading={discovering || preview?.discovering}
												onclick={discover}
											>
												Discover
											</Button>
										</div>
									{/snippet}
								</Form.Control>
								<Form.Description>
									Discover reads /.well-known/openid-configuration and fills in the endpoints below.
								</Form.Description>
								<Form.FieldErrors />
								{#if discovered}
									<p class="flex items-center gap-1.5 text-sm text-ink-900" role="status">
										<ShieldCheck class="size-icon-row shrink-0 text-success" aria-hidden="true" />
										Found the endpoints of {discovered}.
									</p>
								{/if}
							</Form.Field>

							<Form.Field {form} name="manual">
								<Form.Control>
									{#snippet children({ props })}
										<div class="flex items-start gap-2">
											<Checkbox
												{...props}
												disabled={busy}
												bind:checked={$formData.manual}
											/>
											<div class="flex flex-col gap-0.5">
												<Form.Label>Enter the endpoints by hand</Form.Label>
												<span class="text-sm leading-normal text-muted-foreground text-pretty">
													For a provider that does not publish a discovery document.
												</span>
											</div>
										</div>
									{/snippet}
								</Form.Control>
							</Form.Field>

							{#if $formData.manual}
								<Form.Field {form} name="authorizationEndpoint">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label>Authorization endpoint</Form.Label>
											<Input
												{...props}
												autocapitalize="none"
												spellcheck="false"
												disabled={busy}
												bind:value={$formData.authorizationEndpoint}
											/>
										{/snippet}
									</Form.Control>
									<Form.FieldErrors />
								</Form.Field>

								<Form.Field {form} name="tokenEndpoint">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label>Token endpoint</Form.Label>
											<Input
												{...props}
												autocapitalize="none"
												spellcheck="false"
												disabled={busy}
												bind:value={$formData.tokenEndpoint}
											/>
										{/snippet}
									</Form.Control>
									<Form.FieldErrors />
								</Form.Field>

								<Form.Field {form} name="jwksUri">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label>JWKS URI</Form.Label>
											<Input
												{...props}
												autocapitalize="none"
												spellcheck="false"
												disabled={busy}
												bind:value={$formData.jwksUri}
											/>
										{/snippet}
									</Form.Control>
									<Form.FieldErrors />
								</Form.Field>

								<Form.Field {form} name="userinfoEndpoint">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label>Userinfo endpoint</Form.Label>
											<Input
												{...props}
												autocapitalize="none"
												spellcheck="false"
												disabled={busy}
												bind:value={$formData.userinfoEndpoint}
											/>
										{/snippet}
									</Form.Control>
									<Form.Description>
										Optional. Norn reads identities from the ID token.
									</Form.Description>
									<Form.FieldErrors />
								</Form.Field>
							{:else if endpoints.length > 0}
								<div class="flex flex-col gap-1 rounded-lg border border-line-subtle p-3">
									<Eyebrow class="text-ink-600">Discovered endpoints</Eyebrow>
									<dl class="flex flex-col gap-1">
										{#each endpoints as [name, value] (name)}
											<div class="flex flex-col">
												<dt class="text-sm text-muted-foreground">{name}</dt>
												<dd class="font-mono text-xs break-all text-ink-900">{value}</dd>
											</div>
										{/each}
									</dl>
								</div>
							{/if}

							<Form.Field {form} name="clientId">
								<Form.Control>
									{#snippet children({ props })}
										<Form.Label>Client ID</Form.Label>
										<Input
											{...props}
											autocapitalize="none"
											spellcheck="false"
											disabled={busy}
											bind:value={$formData.clientId}
										/>
									{/snippet}
								</Form.Control>
								<Form.FieldErrors />
							</Form.Field>

							<Form.Field {form} name="clientSecret">
								<Form.Control>
									{#snippet children({ props })}
										<Form.Label>Client secret</Form.Label>
										<Input
											{...props}
											type="password"
											autocomplete="off"
											placeholder={connection?.secretSet ? "Stored — leave blank to keep it" : ""}
											disabled={busy}
											bind:value={$formData.clientSecret}
										/>
									{/snippet}
								</Form.Control>
								<Form.Description>
									{connection?.secretSet
										? "The stored secret is never shown again. Leave this blank unless you are replacing it."
										: "Stored encrypted. It is never returned by the API."}
								</Form.Description>
								<Form.FieldErrors />
							</Form.Field>

							<SectionDisclosure title="Scopes and group mapping" expanded={Boolean($errors.scopes || $errors.groupsClaim || $errors.adminGroup)}>
								<Form.Field {form} name="scopes">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label>Scopes</Form.Label>
											<Input
												{...props}
												autocapitalize="none"
												spellcheck="false"
												disabled={busy}
												bind:value={$formData.scopes}
											/>
										{/snippet}
									</Form.Control>
									<Form.Description>
										Space separated. openid is always requested whether or not you list it.
									</Form.Description>
									<Form.FieldErrors />
								</Form.Field>

								<Form.Field {form} name="groupsClaim">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label>Groups claim</Form.Label>
											<Input
												{...props}
												autocapitalize="none"
												spellcheck="false"
												placeholder="groups"
												disabled={busy}
												bind:value={$formData.groupsClaim}
											/>
										{/snippet}
									</Form.Control>
									<Form.Description>
										Optional. Which claim your provider releases group names under.
									</Form.Description>
									<Form.FieldErrors />
								</Form.Field>

								<Form.Field {form} name="adminGroup">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label>Administrator group</Form.Label>
											<Input
												{...props}
												autocapitalize="none"
												spellcheck="false"
												placeholder="norn-admins"
												disabled={busy}
												bind:value={$formData.adminGroup}
											/>
										{/snippet}
									</Form.Control>
									<Form.Description>
										Optional. Members of this group become administrators on every sign-in, and
										everyone else becomes a member. Norn will not demote the last administrator.
									</Form.Description>
									<Form.FieldErrors />
								</Form.Field>
							</SectionDisclosure>

							<Form.Field {form} name="provisioning">
								<Form.Control>
									{#snippet children({ props })}
										<div class="flex items-start gap-2">
											<Checkbox
												{...props}
												disabled={busy}
												bind:checked={$formData.provisioning}
											/>
											<div class="flex flex-col gap-0.5">
												<Form.Label>Create accounts on first sign-in</Form.Label>
												<span class="text-sm leading-normal text-muted-foreground text-pretty">
													Anyone your provider vouches for gets a Norn account and joins {workspace.name}
													as a member. With this off, only people already invited can sign in.
												</span>
											</div>
										</div>
									{/snippet}
								</Form.Control>
							</Form.Field>
						</form>

						<div class="flex flex-wrap gap-2">
							<Button type="submit" form={formId} loading={$submitting} disabled={busy}>
								{connection ? "Save changes" : "Save provider"}
							</Button>

							{#if connection}
								<Button
									type="button"
									variant="secondary"
									loading={testing}
									disabled={busy || unsaved}
									onclick={test}
								>
									{testing ? "Opening your provider" : "Test connection"}
								</Button>
								{#if unsaved}
									<Metadata size="label">Save your changes before testing.</Metadata>
								{/if}
							{/if}
						</div>

					{/if}
				</SectionDisclosure>

				<SsoNotice {outcome} workspaceName={workspace.name} />

				{#if anyConnection}
					<DomainsPanel
						{workspace}
						domains={preview?.domains ?? data.domains}
						tested={Boolean(connection?.verifiedAt ?? samlConnection?.verifiedAt)}
						paused={holdingCodes}
					/>
				{/if}

				{#if anyConnection}
					<SectionPanel tone="danger">
						<div class="flex flex-col gap-1">
							<Heading>Remove this provider</Heading>
							<SupportingText>
								Single sign-on stops working for {workspace.name} immediately. Anyone who has no
								password will need one before they can sign in again.
							</SupportingText>
						</div>

						<div>
							<Button
								variant="destructive"
								disabled={busy}
								onclick={() => (confirmingRemove = true)}
							>
								Remove provider
							</Button>
						</div>
					</SectionPanel>
				{/if}
			{/if}
</SettingsPage>

<ConfirmDialog
	bind:open={confirmingRemove}
	title="Remove this provider?"
	description="Single sign-on stops working for {workspace.name} immediately, and its settings are deleted. Anyone who has no password will need one before they can sign in again."
	action="Remove provider"
	onconfirm={remove}
/>
