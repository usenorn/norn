<script lang="ts">
	import FormActions from "#lib/components/norn/form-actions.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadMore from "#lib/components/norn/load-more.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import OneTimeSecret from "#lib/components/norn/one-time-secret.svelte";
	import Pill from "#lib/components/norn/pill.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { onDestroy, untrack } from "svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import ChevronRight from "@lucide/svelte/icons/chevron-right";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Table from "#lib/components/ui/table/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import EventPicker from "#lib/webhooks/event-picker.svelte";
	import { Input } from "#lib/components/ui/input/index.js";
	import Tag from "#lib/components/norn/tag.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { attempt, outcomeLine, retryLine, unknownLine } from "#lib/api/attempt.js";
	import { Further } from "#lib/api/further.svelte.js";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { pollWhileVisible } from "#lib/api/polling.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import DeliveryAttempts from "#lib/webhooks/delivery-attempts.svelte";
	import { onDateAndTime } from "#lib/time.js";
	import { editWebhookSchema } from "#lib/webhooks/webhook-schema.js";
	import {
		attemptDuration,
		attemptLine,
		deliveriesPage,
		deliverySummary,
		disableReasonLabel,
		eventLabel,
		failureMessage,
		outcomeLabel,
		settlingEvery,
		stateLabel,
		webhookFailure,
		webhooksPath,
		withEnabled,
		withQueued,
		withWebhook,
		type SaveWebhookOutcome,
		type WebhookDelivery,
		type WebhookDetailView,
		type WebhookFailure,
		type WebhookProblem,
	} from "#lib/webhooks/webhooks.js";
	import { webhookDetailPreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import { LastGood } from "#lib/settings/last-good.js";
	import SettingsBody from "#lib/settings/settings-body.svelte";
	import StaleNotice from "#lib/settings/stale-notice.svelte";
	import SettingsBackBar from "#lib/settings/settings-back-bar.svelte";

	const logColumns = 7;

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? webhookDetailPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let issued = $state<string | null>(null);
	let secretPanel = $state<HTMLElement | null>(null);
	let saveFailure = $state.raw<WebhookFailure | null>(null);
	let opened = $state.raw<string | null>(null);
	let testedId = $state.raw<string | null>(null);
	let confirmation = $state<"rotate" | "remove">("rotate");
	let confirming = $state(false);
	let left = false;

	onDestroy(() => (left = true));

	const refresh = () => invalidate(keys.page(page.route.id));
	const edits = new SettingEdits<WebhookDetailView>(refresh);

	const workspace = $derived(page.data.workspace);
	const path = $derived({ workspaceId: workspace.id, webhookId: page.params.webhookId ?? "" });
	const lastGood = new LastGood<WebhookDetailView>((read, last) =>
		read.kind === "detail" && last.kind === "detail" && read.deliveries === null
			? { ...read, deliveries: last.deliveries, nextCursor: last.nextCursor }
			: read
	);
	const reading = $derived(lastGood.read(path.webhookId, preview?.view ?? data.view));
	const loaded = $derived(reading.view);
	const view = $derived(edits.over(loaded));
	const live = $derived(view.kind === "detail" ? view : null);
	const secret = $derived(issued ?? live?.secret ?? null);
	const expanded = $derived(preview?.expanded ?? opened);

	const log = new Further<WebhookDelivery>(() => ({
		source: loaded,
		scope: path.webhookId,
		nextCursor: live?.nextCursor,
		read: readMore,
		keyOf: (delivery) => delivery.id,
	}));
	const deliveries = $derived(log.after(live?.deliveries ?? []));
	const tested = $derived(deliveries.find((delivery) => delivery.id === testedId));
	const lastFailed = $derived(
		deliveries.find((delivery) => delivery.state === "failed")?.lastAttempt
	);
	const settling = $derived(preview ? null : settlingEvery(deliveries));

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		validators: zod4Client(editWebhookSchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: () => {
			saveFailure = null;
		},
		onUpdated: ({ form: posted }) => {
			settle(posted.message);

			if (posted.message?.kind === "saved") {
				showSuccess("Subscription saved.");
				void refresh();
			}
		},
		onError: () => {
			saveFailure = { kind: "unavailable" };
		},
	});
	const { form: formData, enhance, submitting, tainted, message } = form;

	settle($message);

	const stored = $derived(
		live ? { url: live.webhook.url, events: live.webhook.events.join(" ") } : null
	);

	$effect(() => {
		if (!stored) return;

		const { url, events } = stored;

		untrack(() => {
			if (form.isTainted($tainted)) return;

			formData.set({ url, events: events ? events.split(" ") : [] }, { taint: false });
		});
	});

	$effect(() => {
		if (settling !== null && !secret) return pollWhileVisible(refresh, settling);
	});

	function settle(outcome: SaveWebhookOutcome | undefined) {
		if (outcome?.kind === "failed") saveFailure = outcome.failure;
	}

	const refusedLine = (problem: unknown) =>
		failureMessage(webhookFailure(problem as WebhookProblem));

	async function readMore(cursor: string) {
		const outcome = await attempt({
			run: () =>
				api.GET("/workspaces/{workspaceId}/webhooks/{webhookId}/deliveries", {
					params: { path, query: { limit: deliveriesPage, cursor } },
				}),
		});

		return outcome.kind === "done"
			? { rows: outcome.value.deliveries, nextCursor: outcome.value.nextCursor }
			: null;
	}

	async function setEnabled(control: "alert" | "state", enabled: boolean) {
		const turned = { path, at: page.url.pathname, key: keys.page(page.route.id) };
		const line = await edits.perform({
			control,
			loaded: () => loaded,
			change: withEnabled(enabled),
			run: () =>
				api.PATCH("/workspaces/{workspaceId}/webhooks/{webhookId}", {
					params: { path: turned.path },
					body: { enabled },
				}),
			confirmed: withWebhook,
			refused: refusedLine,
		});

		if (line !== null) return;

		if (enabled) showSuccess("Events are being sent again.");
		else {
			showSuccess("Subscription turned off.", {
				action: "Undo",
				onaction: () => void turnBackOn(turned),
			});
		}
	}

	async function turnBackOn(turnedOff: { path: typeof path; at: string; key: string }) {
		if (!left && page.url.pathname === turnedOff.at) return setEnabled("alert", true);

		const outcome = await attempt({
			run: () =>
				api.PATCH("/workspaces/{workspaceId}/webhooks/{webhookId}", {
					params: { path: turnedOff.path },
					body: { enabled: true },
				}),
		});

		if (outcome.kind === "done") showSuccess("Events are being sent again.");
		else {
			showFailure("The subscription is still turned off.", {
				detail: outcomeLine(
					outcome,
					outcome.kind === "refused" ? refusedLine(outcome.problem) : retryLine
				),
			});
		}

		void invalidate(turnedOff.key);
	}

	function rotate() {
		return edits.perform({
			control: "secret",
			loaded: () => loaded,
			run: () =>
				api.POST("/workspaces/{workspaceId}/webhooks/{webhookId}/secret", { params: { path } }),
			confirmed: (minted) => {
				issued = minted.secret;

				return withWebhook(minted.webhook);
			},
			refused: refusedLine,
		});
	}

	function sendTest() {
		testedId = null;

		return edits.perform({
			control: "test",
			loaded: () => loaded,
			run: () =>
				api.POST("/workspaces/{workspaceId}/webhooks/{webhookId}/test", { params: { path } }),
			confirmed: (queued) => {
				testedId = queued.id;

				return withQueued(queued);
			},
			refused: refusedLine,
		});
	}

	function replay(deliveryId: string) {
		return edits.perform({
			control: replaying(deliveryId),
			loaded: () => loaded,
			run: () =>
				api.POST(
					"/workspaces/{workspaceId}/webhooks/{webhookId}/deliveries/{deliveryId}/replay",
					{ params: { path: { ...path, deliveryId } } }
				),
			confirmed: withQueued,
			refused: refusedLine,
		});
	}

	async function remove(): Promise<string | null> {
		const outcome = await attempt({
			run: () => api.DELETE("/workspaces/{workspaceId}/webhooks/{webhookId}", { params: { path } }),
		});

		if (outcome.kind === "unknown") return unknownLine;
		if (outcome.kind === "refused" && outcome.status !== 404) return refusedLine(outcome.problem);

		const name = live?.webhook.name;

		await goto(webhooksPath(workspace.slug));
		showSuccess(name ? `${name} removed.` : "Subscription removed.");

		return null;
	}

	function ask(next: typeof confirmation) {
		confirmation = next;
		confirming = true;
	}

	const replaying = (deliveryId: string) => `replay:${deliveryId}`;

	const stateTone = (delivery: WebhookDelivery) =>
		delivery.state === "succeeded" ? "success" : delivery.state === "pending" ? "warning" : "danger";
</script>

<svelte:head>
	<title>{live?.webhook.name ?? "Webhook"} · {workspace.name} · Norn</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<SettingsBody>
		{#snippet header()}
			<SettingsBackBar href={webhooksPath(workspace.slug)} label="Webhooks" />
			{#if !live}<h1 class="sr-only">Webhook subscription</h1>{/if}
		{/snippet}
		{#if view.kind === "not_found"}
			<Notice variant="destructive" title="Subscription unavailable">
				It may already have been removed.
			</Notice>
		{:else if view.kind === "forbidden"}
			<Notice variant="muted" title="You may not manage webhooks here">
				Ask an administrator of {workspace.name}.
			</Notice>
		{:else if view.kind === "unavailable"}
			<LoadFailure resource="this subscription" retry />
		{:else if view.kind === "loading"}
			<LoadingStack label="Loading this subscription">
				<Skeleton class="h-14 w-full" />
				<Skeleton class="h-64 w-full" />
			</LoadingStack>
		{:else if live}
			{#if reading.missed}
				<StaleNotice />
			{/if}

			<section class="flex flex-col gap-2">
				<ActionGroup>
					<Heading as="h1">{live.webhook.name}</Heading>
					{#if live.webhook.enabled}
						<Tag name="On" />
					{:else}
						<Tag name="Off" color="magenta" />
					{/if}
				</ActionGroup>
				<p class="font-mono text-xs break-all text-muted-foreground">{live.webhook.url}</p>
				<SupportingText>
					Signing secret {live.webhook.secretHint}
					{#if live.webhook.lastDeliveredAt}
						· last delivered {onDateAndTime(live.webhook.lastDeliveredAt, workspace.timezone)}
					{:else}
						· nothing delivered yet
					{/if}
				</SupportingText>
			</section>

			{#if !live.webhook.enabled}
				<Alert.Root variant="warning">
					<TriangleAlert aria-hidden="true" />
					<Alert.Title>
						{live.webhook.disabledReason
							? disableReasonLabel(live.webhook.disabledReason)
							: "This subscription is turned off"}
					</Alert.Title>
					<Alert.Description>
						Nothing is being sent, and events raised while it is off are not held for it.
						{#if live.webhook.disabledAt}
							Turned off {onDateAndTime(live.webhook.disabledAt, workspace.timezone)}.
						{/if}
						{#if lastFailed}
							The last attempt reached {lastFailed.requestUrl} and {attemptLine(lastFailed)}.
						{/if}
						<ControlFailure line={edits.failure("alert")} />
					</Alert.Description>
					<Alert.Action>
						<Button
							variant="secondary"
							size="sm"
							onclick={() => setEnabled("alert", true)}
						>
							Resume
						</Button>
					</Alert.Action>
				</Alert.Root>
			{/if}

			<form method="POST" action="?/save" use:enhance class="flex flex-col gap-5">
				<div class="flex flex-col gap-1">
					<Heading>What is sent, and where</Heading>
					<SupportingText>
						Changing the destination or the events takes effect on the next event raised.
						Deliveries already queued keep the address they were queued with.
					</SupportingText>
				</div>

				<Form.Field {form} name="url">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Destination</Form.Label>
							<Input
								{...props}
								bind:value={$formData.url}
								disabled={$submitting}
								inputmode="url"
								autocomplete="off"
								spellcheck="false"
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>

				<Form.Fieldset {form} name="events">
					<Form.Legend>Events</Form.Legend>
					<EventPicker name="events" bind:events={$formData.events} disabled={$submitting} />
					<Form.FieldErrors />
				</Form.Fieldset>

				<ControlFailure
					line={saveFailure && `Your changes were not saved. ${failureMessage(saveFailure)}`}
				/>

				<FormActions>
					<Form.Button loading={$submitting}>
						{$submitting ? "Saving…" : "Save changes"}
					</Form.Button>
				</FormActions>
			</form>

			<SectionPanel>
				<div class="flex flex-col gap-1">
					<Heading>Secret and state</Heading>
					<SupportingText>
						Replacing the secret shows it once, and both secrets sign for a while so nothing is
						missed. Turning the subscription off stops delivery without losing what is already recorded.
					</SupportingText>
				</div>

				<div class="flex flex-wrap items-center gap-2">
					<Button variant="secondary" size="sm" onclick={() => ask("rotate")}>
						Replace the secret
					</Button>
					<Button
						variant="secondary"
						size="sm"
						loading={edits.saving("test")}
						disabled={!live.webhook.enabled}
						onclick={sendTest}
					>
						Send a test event
					</Button>
					<Button
						variant="ghost"
						size="sm"
						onclick={() => setEnabled("state", !live.webhook.enabled)}
					>
						{live.webhook.enabled ? "Turn off" : "Resume"}
					</Button>
				</div>
				<ControlFailure line={edits.failure("test")} />
				<ControlFailure line={edits.failure("state")} />
				<div role="status">
					{#if tested}
						<div class="flex flex-wrap items-center gap-2">
							<Pill tone={stateTone(tested)}>{stateLabel(tested.state)}</Pill>
							<SupportingText size="caption">
								Test event · {tested.lastAttempt
									? `${attemptLine(tested.lastAttempt)} · ${attemptDuration(tested.lastAttempt)}`
									: deliverySummary(tested)}
							</SupportingText>
						</div>
					{/if}
				</div>
			</SectionPanel>

			{#if secret}
				<OneTimeSecret
					title="Copy the new signing secret now"
					value={secret}
					label="Copy secret"
					ondone={() => (issued = null)}
					bind:panel={secretPanel}
				>
					This is the only time it is shown. Norn signs with the old secret as well for a while,
					so update your endpoint before that ends.
				</OneTimeSecret>
			{/if}

			<SectionPanel tone="danger">
				<div class="flex flex-col gap-1">
					<Heading>Remove this subscription</Heading>
					<SupportingText>
						Removing it stops delivery at once and takes its delivery log with it. Turning it off
						instead keeps the record.
					</SupportingText>
				</div>

				<div>
					<Button variant="secondary" size="sm" onclick={() => ask("remove")}>
						Remove subscription
					</Button>
				</div>
			</SectionPanel>

			<section class="flex flex-col gap-3">
				<div class="flex flex-col gap-1">
					<Heading>Delivery log</Heading>
					<SupportingText>
						Every attempt Norn made, newest first. Open one to see the exact request, what came
						back, and the payload that was sent.
					</SupportingText>
				</div>

				{#if live.deliveries === null}
					<LoadFailure resource="the delivery log" retry />
				{:else if deliveries.length === 0}
					<div
						class="flex flex-col items-center gap-2 rounded-lg border border-line-default bg-paper-0 px-6 py-10 text-center"
					>
						<p class="max-w-100 text-sm leading-normal text-muted-foreground text-pretty">
							Nothing has been sent yet. Send a test event to check the endpoint before the first
							real one arrives.
						</p>
					</div>
				{:else}
					<Table.Root layout="records">
						<Table.Header>
							<Table.Row>
								<Table.Head scope="col">Event</Table.Head>
								<Table.Head scope="col">When</Table.Head>
								<Table.Head scope="col">State</Table.Head>
								<Table.Head scope="col">Attempt</Table.Head>
								<Table.Head scope="col">Outcome</Table.Head>
								<Table.Head scope="col">Status</Table.Head>
								<Table.Head scope="col">Duration</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each deliveries as delivery (delivery.id)}
								{@const attempt = delivery.lastAttempt}
								{@const open = expanded === delivery.id}
								{@const again = deliveries.find((later) => later.replayOf === delivery.id)}
								<Table.Row>
									<Table.Cell field="Event">
										<Button
											variant="row"
											size="sm"
											onclick={() => (opened = open ? null : delivery.id)}
											aria-expanded={open}
											aria-controls={`delivery-${delivery.id}`}
										>
											{#if open}
												<ChevronDown class="size-3.5 text-muted-foreground" aria-hidden="true" />
											{:else}
												<ChevronRight class="size-3.5 text-muted-foreground" aria-hidden="true" />
											{/if}
											{eventLabel(delivery.event)}
										</Button>
									</Table.Cell>
									<Table.Cell field="When" class="text-muted-foreground">
										{onDateAndTime(delivery.createdAt, workspace.timezone)}
									</Table.Cell>
									<Table.Cell field="State">
										<Pill tone={stateTone(delivery)}>
											{stateLabel(delivery.state)}
										</Pill>
									</Table.Cell>
									<Table.Cell field="Attempt" class="text-muted-foreground">{delivery.attempt}</Table.Cell>
									<Table.Cell field="Outcome" class="text-muted-foreground">
										{attempt ? outcomeLabel(attempt.outcome) : "—"}
									</Table.Cell>
									<Table.Cell field="Status" class="text-muted-foreground">
										{attempt?.statusCode ?? "—"}
									</Table.Cell>
									<Table.Cell field="Duration" class="text-muted-foreground">
										{attempt ? attemptDuration(attempt) : "—"}
									</Table.Cell>
								</Table.Row>

								{#if open}
									<Table.Row>
										<Table.Cell colspan={logColumns} class="h-auto py-3 whitespace-normal">
											<div id={`delivery-${delivery.id}`} class="flex flex-col gap-3">
												<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
													<span class="text-sm text-ink-900">{deliverySummary(delivery)}</span>
													{#if delivery.subjectKind}
														<Metadata>
															{delivery.subjectKind}
															{delivery.subjectId ?? ""}
														</Metadata>
													{/if}
													{#if delivery.state === "pending" && delivery.nextAttemptAt}
														<Metadata>
															Next attempt {onDateAndTime(
																delivery.nextAttemptAt,
																workspace.timezone
															)}
														</Metadata>
													{/if}
													{#if delivery.state !== "pending"}
														<Button
															variant="secondary"
															size="sm"
															class="ml-auto"
															loading={edits.saving(replaying(delivery.id))}
															onclick={() => replay(delivery.id)}
														>
															Replay
														</Button>
													{/if}
												</div>
												<ControlFailure line={edits.failure(replaying(delivery.id))} />
												<div role="status">
													{#if again}
														<SupportingText size="caption">{deliverySummary(again)}</SupportingText>
													{/if}
												</div>

												<DeliveryAttempts
													workspaceId={workspace.id}
													webhookId={live.webhook.id}
													{delivery}
													timezone={workspace.timezone}
													preview={preview?.details?.[delivery.id]}
												/>
											</div>
										</Table.Cell>
									</Table.Row>
								{/if}
							{/each}
						</Table.Body>
					</Table.Root>

					{#if log.nextCursor}
						<LoadMore loading={log.loading} failed={log.failed} onmore={() => log.more()} />
					{/if}
				{/if}
			</section>
		{/if}
	</SettingsBody>
</div>

<ConfirmDialog
	bind:open={confirming}
	title={confirmation === "rotate" ? "Replace the signing secret?" : "Remove this subscription?"}
	description={confirmation === "rotate"
		? "The new secret is shown once. Norn signs with both for a while, then only with the new one, so give it to your endpoint soon."
		: "Delivery stops at once and the delivery log goes with it. This cannot be undone."}
	action={confirmation === "rotate" ? "Replace the secret" : "Remove subscription"}
	onconfirm={() => (confirmation === "rotate" ? rotate() : remove())}
	landing={() => secretPanel}
/>
