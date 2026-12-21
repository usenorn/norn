<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import { keys } from "#lib/api/keys.js";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import KeyRound from "@lucide/svelte/icons/key-round";
	import ShieldCheck from "@lucide/svelte/icons/shield-check";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { api } from "#lib/api/index.js";
	import { onDate } from "#lib/time.js";
	import { ssoConnectionSchema } from "#lib/workspace/sso-schema.js";
	import DomainsPanel from "#lib/workspace/domains-panel.svelte";
	import EnforcementPanel from "#lib/workspace/enforcement-panel.svelte";
	import SamlPanel from "#lib/workspace/saml-panel.svelte";
	import {
		failureMessage,
		failureTitle,
		saveFailure,
		scopeText,
		stageAdvice,
		type OidcConnection,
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
	let samlBusy = $state(false);
	let policyBusy = $state(false);
	let domainsBusy = $state(false);
	let liveOutcome = $state<SsoOutcome>(
		page.url.searchParams.get("tested") === "1" ? { kind: "verified" } : { kind: "idle" }
	);
	let discovering = $state(false);
	let testing = $state(false);
	let removing = $state(false);

	const configuration = $derived<SsoProviderConfiguration>(
		preview?.configuration ?? data.configuration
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
	const failure = $derived<SsoFailure | null>(
		outcome.kind === "failed" ? outcome.failure : null
	);

	// svelte-ignore state_referenced_locally
	const form = superForm(data.oidcForm, {
		id: formId,
		validators: zod4Client(ssoConnectionSchema),
		resetForm: false,
		onSubmit: () => {
			liveOutcome = { kind: "idle" };
		},
	});
	const { form: formData, errors, enhance, submitting, message } = form;

	$effect(() => {
		const posted = $message;

		if (posted) liveOutcome = posted;
	});

	const busy = $derived(
		discovering ||
			testing ||
			removing ||
			samlBusy ||
			policyBusy ||
			domainsBusy ||
			(preview?.discovering ?? false) ||
			$submitting
	);

	$effect(() => {
		if (!connection) return;

		formData.update(
			(current) => ({
				...current,
				issuer: connection.endpoints.issuer,
				manual: !connection.discovered,
				authorizationEndpoint: connection.endpoints.authorizationEndpoint,
				tokenEndpoint: connection.endpoints.tokenEndpoint,
				jwksUri: connection.endpoints.jwksUri,
				userinfoEndpoint: connection.endpoints.userinfoEndpoint ?? "",
				clientId: connection.clientId,
				scopes: scopeText(connection.scopes),
				groupsClaim: connection.groupsClaim ?? "",
				adminGroup: connection.adminGroup ?? "",
				provisioning: connection.provisioning,
			}),
			{ taint: false }
		);
	});

	async function discover() {
		if (!$formData.issuer) {
			$errors.issuer = ["Enter the issuer URL from your provider."];

			return;
		}

		discovering = true;
		liveOutcome = { kind: "idle" };

		try {
			const { data: endpoints, error } = await api.POST(
				"/workspaces/{workspaceId}/sso/oidc/discover",
				{
					params: { path: { workspaceId: workspace.id } },
					body: { issuer: $formData.issuer },
				}
			);

			if (error) {
				liveOutcome = { kind: "failed", failure: saveFailure(error) };

				return;
			}

			if (!endpoints) return;

			formData.update((current) => ({
				...current,
				manual: false,
				issuer: endpoints.issuer || current.issuer,
				authorizationEndpoint: endpoints.authorizationEndpoint,
				tokenEndpoint: endpoints.tokenEndpoint,
				jwksUri: endpoints.jwksUri,
				userinfoEndpoint: endpoints.userinfoEndpoint ?? "",
			}));
		} catch {
			liveOutcome = { kind: "failed", failure: { kind: "unavailable" } };
		} finally {
			discovering = false;
		}
	}

	async function test() {
		testing = true;
		liveOutcome = { kind: "idle" };

		try {
			const { data: authorization, error } = await api.POST(
				"/workspaces/{workspaceId}/sso/oidc/test",
				{ params: { path: { workspaceId: workspace.id } } }
			);

			if (error) {
				liveOutcome = { kind: "failed", failure: saveFailure(error) };

				return;
			}

			if (authorization) window.location.assign(authorization.authorizationUrl);
		} catch {
			liveOutcome = { kind: "failed", failure: { kind: "unavailable" } };
		} finally {
			testing = false;
		}
	}

	async function remove() {
		removing = true;
		liveOutcome = { kind: "idle" };

		try {
			const { error } = await api.DELETE("/workspaces/{workspaceId}/sso", {
				params: { path: { workspaceId: workspace.id } },
			});

			if (error) {
				liveOutcome = { kind: "failed", failure: saveFailure(error) };

				return;
			}

			await invalidate(keys.page(page.route.id));
			liveOutcome = { kind: "removed" };
		} catch {
			liveOutcome = { kind: "failed", failure: { kind: "unavailable" } };
		} finally {
			removing = false;
		}
	}
</script>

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
				{#if outcome.kind === "verified"}
					<Alert.Root variant="success">
						<ShieldCheck aria-hidden="true" />
						<Alert.Title>The connection works</Alert.Title>
						<Alert.Description>
							Norn completed a full round trip to your provider and read a valid identity back.
						</Alert.Description>
					</Alert.Root>
				{/if}

				{#if outcome.kind === "saved"}
					<Notice variant="success" title="Provider saved">
						Test the connection to confirm it works end to end. Saving always clears the last
						test, because a changed setting can break a connection that worked a moment ago.
					</Notice>
				{/if}

				{#if outcome.kind === "removed"}
					<Alert.Root>
						<Stitch />
						<Alert.Title>Provider removed</Alert.Title>
						<Alert.Description>
							Nobody can sign into {workspace.name} through single sign-on any more. Existing
							sessions are untouched.
						</Alert.Description>
					</Alert.Root>
				{/if}

				{#if failure}
					<Notice variant="destructive" title={failureTitle(failure)}>
						<span class="block">{failureMessage(failure)}</span>
						{#if failure.kind === "stage"}
							<span class="mt-1 block">{stageAdvice[failure.stage]}</span>
							{#if failure.providerMessage}
								<span class="mt-2 block font-mono text-xs break-all">
									{failure.providerMessage}
								</span>
							{/if}
						{/if}
					</Notice>
				{/if}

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
						{busy}
						onbusy={(working) => (policyBusy = working)}
					/>
				{/if}

				<SectionDisclosure title="Provider configuration" expanded={!anyConnection || Boolean(failure) || replacing}>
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

					{#if protocol === "saml"}
						<SamlPanel
							{workspace}
							connection={samlConnection}
							form={data.samlForm}
							{busy}
							onoutcome={(next) => (liveOutcome = next)}
							onbusy={(working) => (samlBusy = working)}
						/>
					{:else}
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
												onclick={discover}
											>
												{discovering || preview?.discovering ? "Reading" : "Discover"}
											</Button>
										</div>
									{/snippet}
								</Form.Control>
								<Form.Description>
									Discover reads /.well-known/openid-configuration and fills in the endpoints below.
								</Form.Description>
								<Form.FieldErrors />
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
							{:else if connection}
								<div class="flex flex-col gap-1 rounded-lg border border-line-subtle p-3">
									<Eyebrow class="text-ink-600">Discovered endpoints</Eyebrow>
									<dl class="flex flex-col gap-1">
										<div class="flex flex-col">
											<dt class="text-sm text-muted-foreground">Authorization</dt>
											<dd class="font-mono text-xs break-all text-ink-900">
												{connection.endpoints.authorizationEndpoint}
											</dd>
										</div>
										<div class="flex flex-col">
											<dt class="text-sm text-muted-foreground">Token</dt>
											<dd class="font-mono text-xs break-all text-ink-900">
												{connection.endpoints.tokenEndpoint}
											</dd>
										</div>
										<div class="flex flex-col">
											<dt class="text-sm text-muted-foreground">JWKS</dt>
											<dd class="font-mono text-xs break-all text-ink-900">
												{connection.endpoints.jwksUri}
											</dd>
										</div>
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
							<Button type="submit" form={formId} disabled={busy}>
								{$submitting ? "Saving" : connection ? "Save changes" : "Save provider"}
							</Button>

							{#if connection}
								<Button type="button" variant="secondary" disabled={busy} onclick={test}>
									{testing ? "Opening your provider" : "Test connection"}
								</Button>
							{/if}
						</div>

					{/if}
				</SectionDisclosure>

				{#if anyConnection}
					<DomainsPanel
						{workspace}
						domains={preview?.domains ?? data.domains}
						tested={Boolean(connection?.verifiedAt ?? samlConnection?.verifiedAt)}
						{busy}
						onbusy={(working) => (domainsBusy = working)}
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
							<Button variant="destructive" disabled={busy} onclick={remove}>
								{removing ? "Removing" : "Remove provider"}
							</Button>
						</div>
					</SectionPanel>
				{/if}
			{/if}
</SettingsPage>
