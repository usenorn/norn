<script lang="ts">
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import { superForm, type Infer, type SuperValidated } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { onDateAndTime } from "#lib/time.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import TelegramInvitation from "./telegram-invitation.svelte";
	import {
		askTelegram,
		telegramFailureLine,
		telegramFailureMessage,
		telegramFailureTitle,
		telegramHandle,
		telegramSettingsPath,
		type AgentTelegramBot,
		type TelegramLinkPurpose,
		type TelegramOutcome,
		type TelegramPanel,
	} from "./telegram";
	import { telegramConnectFormId, telegramConnectSchema } from "./telegram-schema";

	let {
		workspace,
		agentId,
		agentName,
		hosted,
		active,
		panel,
		connectForm,
		selfHosted,
		timezone,
		opened,
	}: {
		workspace: { id: string; slug: string };
		agentId: string;
		agentName: string;
		hosted: boolean;
		active: boolean;
		panel: TelegramPanel;
		connectForm: SuperValidated<Infer<typeof telegramConnectSchema>, TelegramOutcome>;
		selfHosted: boolean;
		timezone: string;
		opened?: TelegramOutcome;
	} = $props();

	type Asked =
		| { kind: "unlink" }
		| { kind: "disconnect"; handle: string }
		| { kind: "unbind"; groupId: string; title: string };

	const pending = new Pending();

	let liveOutcome = $state<TelegramOutcome>({ kind: "idle" });
	let kept = $state.raw<{ over: TelegramPanel; panel: TelegramPanel } | null>(null);
	let asked = $state.raw<Asked>({ kind: "unlink" });
	let confirming = $state(false);

	// svelte-ignore state_referenced_locally
	const form = superForm(connectForm, {
		id: telegramConnectFormId,
		validators: zod4Client(telegramConnectSchema),
		resetForm: true,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: () => {
			liveOutcome = { kind: "idle" };
		},
		onUpdated: ({ form: updated }) => {
			if (!updated.message) return;

			liveOutcome = updated.message;
			if (updated.message.kind === "connected") void refresh();
		},
		onError: () => {
			liveOutcome = { kind: "failed", failure: { kind: "unavailable" } };
		},
	});
	const { form: formData, enhance, submitting, message } = form;

	const outcome = $derived<TelegramOutcome>(opened ?? (liveOutcome.kind === "idle" ? ($message ?? liveOutcome) : liveOutcome));
	const shown = $derived(kept?.over === panel ? kept.panel : panel);
	const bot = $derived(shown.kind === "connected" ? shown.bot : null);

	async function refresh() {
		await Promise.all([invalidate(keys.agentTelegram(workspace.id, agentId)), invalidate(keys.telegramBots(workspace.id))]);
	}

	function invite(purpose: TelegramLinkPurpose) {
		return pending.once(purpose, async () => {
			liveOutcome = { kind: "idle" };

			const answer = await askTelegram(() =>
				api.POST("/workspaces/{workspaceId}/agents/{agentId}/telegram/links", {
					params: { path: { workspaceId: workspace.id, agentId } },
					body: { purpose },
				})
			);

			liveOutcome =
				"failure" in answer
					? { kind: "failed", failure: answer.failure }
					: { kind: "invited", purpose, invite: answer.value };
		});
	}

	async function arrived(purpose: TelegramLinkPurpose) {
		await refresh();
		liveOutcome = { kind: "idle" };
		showSuccess(
			purpose === "group"
				? `A group now receives ${agentName}'s questions.`
				: `Your Telegram is linked to ${agentName}.`
		);
	}

	function ask(next: Asked) {
		asked = next;
		confirming = true;
	}

	function withoutAsked(held: AgentTelegramBot): TelegramPanel {
		switch (asked.kind) {
			case "disconnect":
				return { kind: "disconnected" };
			case "unlink":
				return { kind: "connected", bot: { ...held, linked: false } };
			case "unbind": {
				const { groupId } = asked;

				return {
					kind: "connected",
					bot: { ...held, groups: held.groups.filter((group) => group.id !== groupId) },
				};
			}
		}
	}

	const question = $derived.by(() => {
		switch (asked.kind) {
			case "disconnect":
				return {
					title: `Disconnect ${asked.handle}?`,
					description: `${agentName} stops posting to Telegram, and everyone and every group linked to the bot is forgotten.`,
					action: "Disconnect bot",
				};
			case "unlink":
				return {
					title: `Unlink your Telegram from ${agentName}?`,
					description: "Its questions stop reaching you there. Linking again takes a new link from this page.",
					action: "Unlink",
				};
			case "unbind":
				return {
					title: `Disconnect ${asked.title || "this group"}?`,
					description: `It stops receiving ${agentName}'s questions. Connecting it again takes a new link.`,
					action: "Disconnect group",
				};
		}
	});

	async function confirm(): Promise<string | null> {
		const path = { workspaceId: workspace.id, agentId };
		const request = asked;

		const answer = await askTelegram<unknown>(() => {
			switch (request.kind) {
				case "disconnect":
					return api.DELETE("/workspaces/{workspaceId}/agents/{agentId}/telegram", { params: { path } });
				case "unlink":
					return api.DELETE("/workspaces/{workspaceId}/agents/{agentId}/telegram/links/me", {
						params: { path },
					});
				case "unbind":
					return api.DELETE("/workspaces/{workspaceId}/agents/{agentId}/telegram/groups/{groupId}", {
						params: { path: { ...path, groupId: request.groupId } },
					});
			}
		});

		if ("failure" in answer) return telegramFailureLine(answer.failure, selfHosted);

		if (bot) kept = { over: panel, panel: withoutAsked(bot) };

		liveOutcome =
			request.kind === "disconnect"
				? { kind: "disconnected" }
				: request.kind === "unlink"
					? { kind: "unlinked" }
					: { kind: "unbound", title: request.title };
		void refresh();

		return null;
	}
</script>

<div class="flex flex-col gap-4">
	<SupportingText>
		{hosted
			? `${agentName} posts its questions to Telegram through its own bot, and people answer with a tap or a reply. Its owner and workspace administrators can also talk to it there.`
			: `${agentName} posts its questions to Telegram through its own bot, and people answer with a tap or a reply. It works through its runner, so it does not chat there.`}
	</SupportingText>

	<div aria-live="polite" class="flex flex-col gap-3 empty:hidden">
		{#if outcome.kind === "connected"}
			<Notice variant="success" title="Bot connected">
				Link your own Telegram next, so the questions you delegate reach you.
			</Notice>
		{:else if outcome.kind === "disconnected"}
			<Alert.Root>
				<Stitch />
				<Alert.Title>Bot disconnected</Alert.Title>
				<Alert.Description>Norn no longer hears from it, and everyone linked to it was forgotten.</Alert.Description>
			</Alert.Root>
		{:else if outcome.kind === "invited"}
			{@const { purpose, invite } = outcome}
			<TelegramInvitation
				{purpose}
				{invite}
				{timezone}
				arrival={opened
					? undefined
					: {
							read: () =>
								api.GET("/workspaces/{workspaceId}/agents/{agentId}/telegram", {
									params: { path: { workspaceId: workspace.id, agentId } },
								}),
							arrived: (read) =>
								purpose === "group"
									? read.groups.some((group) => !bot?.groups.some((held) => held.id === group.id))
									: read.linked,
							onarrived: () => void arrived(purpose),
						}}
			/>
		{:else if outcome.kind === "unlinked"}
			<Alert.Root>
				<Stitch />
				<Alert.Title>Unlinked</Alert.Title>
				<Alert.Description>{agentName}'s questions no longer reach your Telegram.</Alert.Description>
			</Alert.Root>
		{:else if outcome.kind === "unbound"}
			<Alert.Root>
				<Stitch />
				<Alert.Title>Group disconnected</Alert.Title>
				<Alert.Description>{outcome.title || "The group"} no longer receives {agentName}'s questions.</Alert.Description>
			</Alert.Root>
		{:else if outcome.kind === "failed"}
			<Notice variant="destructive" title={telegramFailureTitle(outcome.failure)}>
				{telegramFailureMessage(outcome.failure, selfHosted)}
			</Notice>
		{/if}
	</div>

	{#if shown.kind === "loading"}
		<LoadingStack label="Loading the Telegram bot">
			<Skeleton class="h-28 w-full" />
			<Skeleton class="h-40 w-full" />
		</LoadingStack>
	{:else if shown.kind === "forbidden"}
		<Notice variant="muted" title="You cannot see this bot">
			Only the agent's owner and workspace administrators manage its bot.
		</Notice>
	{:else if shown.kind === "unavailable"}
		<LoadFailure resource="the bot" retry source={keys.agentTelegram(workspace.id, agentId)} />
	{:else}
		{#if bot}
			<SectionPanel aria-labelledby="telegram-bot">
				<div class="flex flex-col gap-1">
					<Heading id="telegram-bot">
						{telegramHandle(bot.username)}
					</Heading>
					<SupportingText>
						{bot.name}{bot.connectedBy ? ` · connected by ${bot.connectedBy}` : ""} · {onDateAndTime(
							bot.connectedAt,
							timezone
						)}
					</SupportingText>
				</div>

				<dl class="flex flex-col gap-2 text-sm">
					<div class="flex flex-col gap-0.5">
						<dt class="text-muted-foreground">Token</dt>
						<dd class="text-ink-900">{bot.tokenHint ? `Ending ${bot.tokenHint}` : "Stored"}</dd>
					</div>
					<div class="flex flex-col gap-0.5">
						<dt class="text-muted-foreground">Your Telegram</dt>
						<dd class="text-ink-900">{bot.linked ? "Linked" : "Not linked"}</dd>
					</div>
				</dl>

				<ActionGroup>
					{#if bot.linked}
						<Button variant="secondary" size="sm" onclick={() => ask({ kind: "unlink" })}>
							Unlink my Telegram
						</Button>
					{:else}
						<Button size="sm" disabled={!active} loading={pending.busy("private")} onclick={() => invite("private")}>
							{pending.busy("private") ? "Creating a link" : "Link my Telegram"}
						</Button>
					{/if}
					<Button
						variant="secondary"
						size="sm"
						disabled={!active}
						loading={pending.busy("group")}
						onclick={() => invite("group")}
					>
						{pending.busy("group") ? "Creating a link" : "Add to a group"}
					</Button>
					<Button
						variant="destructive"
						size="sm"
						onclick={() => ask({ kind: "disconnect", handle: telegramHandle(bot.username) })}
					>
						Disconnect
					</Button>
				</ActionGroup>
			</SectionPanel>

			<section class="flex flex-col gap-2" aria-labelledby="telegram-groups">
				<Heading id="telegram-groups" size="small">Groups</Heading>
				{#if bot.groups.length === 0}
					<SupportingText>
						No group receives {agentName}'s questions yet. Add the bot to one with a link from here.
					</SupportingText>
				{:else}
					<RowGroup as="ul">
						{#each bot.groups as group (group.id)}
							<li class="flex flex-col gap-2 p-2.5 sm:flex-row sm:items-center sm:justify-between sm:gap-3">
								<div class="min-w-0">
									<p class="truncate text-sm text-ink-900">{group.title || "Untitled group"}</p>
									<SupportingText size="caption">
										{group.boundBy ? `Connected by ${group.boundBy}` : "Connected"} · {onDateAndTime(
											group.boundAt,
											timezone
										)}
									</SupportingText>
								</div>
								<Button
									variant="secondary"
									size="sm"
									class="self-start sm:self-auto"
									aria-label="Disconnect {group.title || "Untitled group"}"
									onclick={() => ask({ kind: "unbind", groupId: group.id, title: group.title })}
								>
									Disconnect
								</Button>
							</li>
						{/each}
					</RowGroup>
				{/if}
			</section>

			<section class="flex flex-col gap-2" aria-labelledby="telegram-members">
				<Heading id="telegram-members" size="small">Linked people</Heading>
				{#if bot.members.length === 0}
					<SupportingText>
						Nobody has linked their Telegram yet. Members link theirs from their
						<Button href={telegramSettingsPath(workspace.slug)} variant="link" size="inline"
							>notification settings</Button>.
					</SupportingText>
				{:else}
					<RowGroup as="ul">
						{#each bot.members as member (member.accountId)}
							<li class="flex flex-col gap-0.5 p-2.5 sm:flex-row sm:items-center sm:justify-between sm:gap-3">
								<span class="truncate text-sm text-ink-900">{member.name}</span>
								<Metadata>
									{member.username ? `@${member.username} · ` : ""}{onDateAndTime(member.linkedAt, timezone)}
								</Metadata>
							</li>
						{/each}
					</RowGroup>
				{/if}
			</section>
		{/if}

		{#if !active}
			<Notice variant="muted" title="This agent is disabled">
				Enable it to connect a bot or create links.
			</Notice>
		{:else}
			<form
				id={telegramConnectFormId}
				method="POST"
				action="?/telegram"
				use:enhance
				class="flex flex-col gap-4 rounded-lg border border-line-subtle p-4"
				aria-labelledby="telegram-connect"
			>
				<input type="hidden" name="workspaceId" value={$formData.workspaceId} />
				<input type="hidden" name="agentId" value={$formData.agentId} />

				<div class="flex flex-col gap-1">
					<Heading id="telegram-connect">
						{bot ? "Replace the token" : "Connect a bot"}
					</Heading>
					<SupportingText>
						{bot
							? "Paste a new token for the same bot to keep everyone linked. A different bot starts with nobody linked."
							: "In Telegram, message @BotFather, send /newbot, and paste the token it gives you. Norn points the bot at itself, so the bot stops answering anything else it was connected to."}
					</SupportingText>
				</div>

				<Form.Field {form} name="token">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Bot token</Form.Label>
							<Input
								{...props}
								type="password"
								autocomplete="off"
								autocapitalize="none"
								spellcheck="false"
								placeholder={bot?.tokenHint ? `Stored, ending ${bot.tokenHint}` : "123456789:AA…"}
								disabled={$submitting}
								bind:value={$formData.token}
							/>
						{/snippet}
					</Form.Control>
					<Form.Description>
						It is proved against Telegram before it is stored, and it is stored encrypted.
					</Form.Description>
					<Form.FieldErrors />
				</Form.Field>

				<div>
					<Button type="submit" loading={$submitting}>
						{$submitting ? "Connecting" : bot ? "Replace token" : "Connect bot"}
					</Button>
				</div>
			</form>
		{/if}
	{/if}
</div>

<ConfirmDialog
	bind:open={confirming}
	title={question.title}
	description={question.description}
	action={question.action}
	onconfirm={confirm}
/>
