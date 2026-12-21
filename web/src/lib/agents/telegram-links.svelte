<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import ExternalLink from "@lucide/svelte/icons/external-link";
	import Send from "@lucide/svelte/icons/send";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { onDateAndTime } from "#lib/time.js";
	import {
		telegramFailure,
		telegramFailureMessage,
		telegramFailureTitle,
		telegramHandle,
		type MemberTelegramBots,
		type TelegramOutcome,
	} from "./telegram";

	let {
		workspaceId,
		bots,
		selfHosted,
		timezone,
		opened,
	}: {
		workspaceId: string;
		bots: MemberTelegramBots;
		selfHosted: boolean;
		timezone: string;
		opened?: TelegramOutcome;
	} = $props();

	let liveOutcome = $state<TelegramOutcome>({ kind: "idle" });
	let working = $state<string | null>(null);

	const outcome = $derived<TelegramOutcome>(opened ?? liveOutcome);

	async function link(agentId: string) {
		working = agentId;
		liveOutcome = { kind: "idle" };

		try {
			const { data, error, response } = await api.POST(
				"/workspaces/{workspaceId}/agents/{agentId}/telegram/links",
				{ params: { path: { workspaceId, agentId } }, body: { purpose: "private" } }
			);

			liveOutcome = data
				? { kind: "invited", purpose: "private", invite: data }
				: { kind: "failed", failure: telegramFailure(error, response.status) };
		} catch {
			liveOutcome = { kind: "failed", failure: { kind: "unavailable" } };
		} finally {
			working = null;
		}
	}

	async function unlink(agentId: string) {
		working = agentId;
		liveOutcome = { kind: "idle" };

		try {
			const { error, response } = await api.DELETE(
				"/workspaces/{workspaceId}/agents/{agentId}/telegram/links/me",
				{ params: { path: { workspaceId, agentId } } }
			);

			if (error) {
				liveOutcome = { kind: "failed", failure: telegramFailure(error, response.status) };

				return;
			}

			await invalidate(keys.telegramBots(workspaceId));
			liveOutcome = { kind: "unlinked" };
		} catch {
			liveOutcome = { kind: "failed", failure: { kind: "unavailable" } };
		} finally {
			working = null;
		}
	}
</script>

<section id="telegram" class="flex flex-col gap-3" aria-labelledby="telegram-heading">
	<div class="flex flex-col gap-1">
		<Heading id="telegram-heading">Telegram</Heading>
		<SupportingText>
			Link your Telegram to an agent's bot and the questions it asks on work you handed it reach you there.
			Answer with a tap or a reply.
		</SupportingText>
	</div>

	<div aria-live="polite" class="flex flex-col gap-3 empty:hidden">
		{#if outcome.kind === "invited"}
			<Alert.Root variant="success">
				<Send aria-hidden="true" />
				<Alert.Title>Open the bot in Telegram</Alert.Title>
				<Alert.Description>
					Press Start in the chat that opens. The link works once and expires {onDateAndTime(
						outcome.invite.expiresAt,
						timezone
					)}.
				</Alert.Description>
				<Alert.Action>
					<Button href={outcome.invite.url} target="_blank" rel="noopener noreferrer" size="sm" variant="secondary">
						<ExternalLink aria-hidden="true" />
						Open Telegram
					</Button>
				</Alert.Action>
			</Alert.Root>
		{:else if outcome.kind === "unlinked"}
			<Alert.Root>
				<Stitch />
				<Alert.Title>Unlinked</Alert.Title>
				<Alert.Description>That agent's questions no longer reach your Telegram.</Alert.Description>
			</Alert.Root>
		{:else if outcome.kind === "failed"}
			<Notice variant="destructive" title={telegramFailureTitle(outcome.failure)}>
				{telegramFailureMessage(outcome.failure, selfHosted)}
			</Notice>
		{/if}
	</div>

	{#if bots.kind === "loading"}
		<LoadingStack label="Loading Telegram bots" class="gap-2">
			<Skeleton class="h-12 w-full" />
			<Skeleton class="h-12 w-full" />
		</LoadingStack>
	{:else if bots.kind === "forbidden"}
		<SupportingText>Viewers do not receive agents' questions.</SupportingText>
	{:else if bots.kind === "unavailable"}
		<LoadFailure resource="Telegram bots" />
	{:else if bots.kind === "none"}
		<SupportingText>
			No agent in this workspace has a Telegram bot yet. An agent's owner connects one on the agent's page.
		</SupportingText>
	{:else}
		<RowGroup as="ul">
			{#each bots.bots as bot (bot.agentId)}
				<li class="flex flex-col gap-2 p-2.5 sm:flex-row sm:items-center sm:justify-between sm:gap-3">
					<div class="min-w-0">
						<p class="truncate text-sm text-ink-900">{bot.agentName}</p>
						<p class="truncate text-xs text-muted-foreground">
							{telegramHandle(bot.username)} · {bot.linked
								? bot.linkedAs
									? `linked as @${bot.linkedAs}`
									: "linked"
								: "not linked"}
						</p>
					</div>
					{#if bot.linked}
						<Button
							variant="secondary"
							size="sm"
							class="self-start sm:self-auto"
							disabled={working !== null}
							onclick={() => unlink(bot.agentId)}
						>
							{working === bot.agentId ? "Unlinking…" : "Unlink"}
						</Button>
					{:else}
						<Button
							size="sm"
							class="self-start sm:self-auto"
							disabled={working !== null}
							onclick={() => link(bot.agentId)}
						>
							{working === bot.agentId ? "Creating a link…" : "Link Telegram"}
						</Button>
					{/if}
				</li>
			{/each}
		</RowGroup>
	{/if}
</section>
