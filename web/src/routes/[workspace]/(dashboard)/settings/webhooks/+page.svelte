<script lang="ts">
	import FormActions from "#lib/components/norn/form-actions.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import OneTimeSecret from "#lib/components/norn/one-time-secret.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import DirectoryBack from "#lib/settings/directory-back.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import { settingsDetailHref } from "#lib/settings/navigation.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import WebhookIcon from "@lucide/svelte/icons/webhook";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import EventPicker from "#lib/webhooks/event-picker.svelte";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { keys } from "#lib/api/keys.js";
	import { onDateAndTime } from "#lib/time.js";
	import { createWebhookSchema } from "#lib/webhooks/webhook-schema.js";
	import {
		disableReasonLabel,
		failureMessage,
		webhookPath,
		type CreateWebhookOutcome,
		type IssuedWebhook,
		type Webhook,
		type WebhookFailure,
		type WebhooksView,
	} from "#lib/webhooks/webhooks.js";
	import { webhooksPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? webhooksPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let issued = $state.raw<IssuedWebhook | null>(null);
	let failure = $state.raw<WebhookFailure | null>(null);
	let added = $state.raw<{ over: WebhooksView; webhook: Webhook } | null>(null);

	const workspace = $derived(page.data.workspace);
	const loaded = $derived<WebhooksView>(preview?.view ?? data.view);
	const current = $derived.by(() => {
		const listed = loaded.kind === "list" || loaded.kind === "created" ? loaded.webhooks : [];

		return added?.over === loaded ? [added.webhook, ...listed] : listed;
	});
	const shownFailure = $derived(preview?.failure ?? failure);
	const adding = $derived(
		page.url.searchParams.get("section") === "new" || preview?.failure !== undefined
	);
	const composable = $derived(
		loaded.kind === "empty" || loaded.kind === "list" || loaded.kind === "created"
	);
	const created = $derived(issued ?? (loaded.kind === "created" ? loaded : null));

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		validators: zod4Client(createWebhookSchema),
		resetForm: true,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: () => {
			failure = null;
		},
		onUpdated: ({ form: posted }) => {
			settle(posted.message);
			if (posted.message?.kind === "created") void show(posted.message.webhook);
		},
		onError: () => {
			failure = { kind: "unavailable" };
		},
	});
	const { form: formData, enhance, submitting, message } = form;

	settle($message);

	const busy = $derived(preview?.busy || $submitting);

	function settle(outcome: CreateWebhookOutcome | undefined) {
		if (outcome?.kind === "created") issued = { webhook: outcome.webhook, secret: outcome.secret };
		if (outcome?.kind === "failed") failure = outcome.failure;
	}

	async function show(webhook: Webhook) {
		added = { over: loaded, webhook };
		await goto(settingsDetailHref(page.url), { reset: false, replace: true });
		await invalidate(keys.page(page.route.id));
	}
</script>

<svelte:head><title>Webhooks · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Webhooks"
	description="Event subscriptions and delivery"
	meta={loaded.kind === "loading" ? "loading" : String(current.length)}
>
	{#snippet actions()}
		{#if composable && !adding}
			<Button href={settingsDetailHref(page.url, "new")}><Chisel name="add" />Add webhook</Button>
		{/if}
	{/snippet}
	{#if loaded.kind === "signing_unavailable"}
		<SectionPanel tone="inset">
			<div class="flex flex-col gap-1">
				<Heading>
					This instance cannot sign a webhook yet
				</Heading>
				<SupportingText>
					Every request Norn sends carries a signature, and the secret behind it is stored
					encrypted. Without an encryption key there is nothing to sign with and nowhere safe to
					keep a secret, so subscriptions cannot be created.
				</SupportingText>
			</div>
			<SupportingText>
				An operator sets <span class="font-mono text-ink-900">NORN_SECURITY_ENCRYPTION_KEY</span>
				on the instance and restarts it. Nothing else here changes, and events raised meanwhile are
				not kept waiting.
			</SupportingText>
		</SectionPanel>
	{:else if loaded.kind === "forbidden"}
		<Notice variant="muted" title="You may not manage webhooks here">
			Ask an administrator of {workspace.name}.
		</Notice>
	{:else if loaded.kind === "unavailable"}
		<LoadFailure resource="the webhooks" retry />
	{:else if loaded.kind === "loading"}
		<LoadingStack label="Loading webhooks">
			<Skeleton class="h-20 w-full" />
			<Skeleton class="h-32 w-full" />
		</LoadingStack>
	{/if}

	{#if created}
		<OneTimeSecret
			title="Copy the signing secret for {created.webhook.name} now"
			value={created.secret}
			label="Copy secret"
			ondone={() => (issued = null)}
		>
			This is the only time it is shown. Your endpoint uses it to verify that a request really
			came from Norn. If you lose it, replace it from the subscription.
			{#snippet actions()}
				<Button variant="ghost" href={webhookPath(workspace.slug, created.webhook.id)}>
					Open the subscription
				</Button>
			{/snippet}
		</OneTimeSecret>
	{/if}

	{#if composable && !adding}
		<section class="flex flex-col gap-3">
			<div class="flex flex-col gap-1">
				<Heading>Subscriptions</Heading>
				<SupportingText>
					Norn signs each event and sends it to your endpoint. If delivery keeps failing after retries, Norn disables the subscription.
				</SupportingText>
			</div>

			{#if current.length === 0}
				<Empty.Root>
					<Empty.Media variant="icon"><WebhookIcon aria-hidden="true" /></Empty.Media>
					<Empty.Header>
						<Empty.Title>No subscriptions yet</Empty.Title>
						<Empty.Description>
							Add a webhook and Norn will send the events you choose as they happen.
						</Empty.Description>
					</Empty.Header>
				</Empty.Root>
			{:else}
				<RowGroup as="ul">
					{#each current as webhook (webhook.id)}
						<li>
							<DirectoryRow
								glyph="link"
								title={webhook.name}
								href={webhookPath(workspace.slug, webhook.id)}
								description={webhook.url}
								value={webhook.enabled ? "On" : "Off"}
							>
								{#snippet detail()}
									{#if webhook.failureStreak > 0}
										<span class="text-xs whitespace-normal text-destructive">
											{webhook.failureStreak} {webhook.failureStreak === 1 ? "delivery" : "deliveries"} in a row failed
										</span>
									{/if}
									{#if !webhook.enabled && webhook.disabledReason}
										<Metadata class="whitespace-normal">{disableReasonLabel(webhook.disabledReason)}</Metadata>
									{/if}
									<Metadata class="whitespace-normal">
										{#if webhook.lastDeliveredAt}
											Last delivered {onDateAndTime(webhook.lastDeliveredAt, workspace.timezone)}
										{:else}
											Nothing delivered yet
										{/if}
									</Metadata>
									<Metadata>{webhook.events.length} event{webhook.events.length === 1 ? "" : "s"}</Metadata>
								{/snippet}
							</DirectoryRow>
						</li>
					{/each}
				</RowGroup>
			{/if}
		</section>
	{:else if composable}
		<DirectoryBack label="Webhooks" href={settingsDetailHref(page.url)} />
		<form method="POST" action="?/create" use:enhance class="flex flex-col gap-5">
			<div class="flex flex-col gap-1">
				<Heading>Add a subscription</Heading>
				<SupportingText>
					The address has to be reachable from the internet. Norn refuses addresses inside its
					own network, so a subscription cannot be used to reach something private.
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
							placeholder="Deploy pipeline"
							autocomplete="off"
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Field {form} name="url">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Destination</Form.Label>
						<Input
							{...props}
							bind:value={$formData.url}
							disabled={busy}
							inputmode="url"
							placeholder="https://example.com/hooks/norn"
							autocomplete="off"
							spellcheck="false"
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Fieldset {form} name="events">
				<Form.Legend>Events</Form.Legend>
				<EventPicker name="events" bind:events={$formData.events} disabled={busy} />
				<Form.FieldErrors />
			</Form.Fieldset>

			<ControlFailure
				line={shownFailure && `The subscription was not added. ${failureMessage(shownFailure)}`}
			/>

			<FormActions>
				<Form.Button loading={$submitting} disabled={busy}>
					{$submitting ? "Adding…" : "Add subscription"}
				</Form.Button>
			</FormActions>
		</form>
	{/if}
</SettingsPage>
