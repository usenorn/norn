<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import { showSuccess } from "#lib/toast/toasts.js";
	import TelegramInvitation from "./telegram-invitation.svelte";
	import {
		askTelegram,
		telegramFailureLine,
		telegramFailureMessage,
		telegramFailureTitle,
		telegramHandle,
		type MemberTelegramBot,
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

	const pending = new Pending();

	let outcomes = $state.raw<Record<string, TelegramOutcome>>({});
	let unlinked = $state.raw<{ over: MemberTelegramBots; agentIds: string[] } | null>(null);
	let asked = $state.raw<MemberTelegramBot | null>(null);
	let confirming = $state(false);

	const gone = $derived(unlinked?.over === bots ? unlinked.agentIds : []);

	function report(agentId: string, outcome: TelegramOutcome) {
		outcomes = { ...outcomes, [agentId]: outcome };
	}

	function linkedNow(bot: MemberTelegramBot): boolean {
		return bot.linked && !gone.includes(bot.agentId);
	}

	function refresh() {
		return invalidate(keys.telegramBots(workspaceId));
	}

	function link(agentId: string) {
		return pending.once(agentId, async () => {
			report(agentId, { kind: "idle" });

			const answer = await askTelegram(() =>
				api.POST("/workspaces/{workspaceId}/agents/{agentId}/telegram/links", {
					params: { path: { workspaceId, agentId } },
					body: { purpose: "private" },
				})
			);

			report(
				agentId,
				"failure" in answer
					? { kind: "failed", failure: answer.failure }
					: { kind: "invited", purpose: "private", invite: answer.value }
			);
		});
	}

	async function linked(bot: MemberTelegramBot) {
		await refresh();
		report(bot.agentId, { kind: "idle" });
		showSuccess(`Your Telegram is linked to ${bot.agentName}.`);
	}

	function askToUnlink(bot: MemberTelegramBot) {
		asked = bot;
		confirming = true;
	}

	async function unlink(): Promise<string | null> {
		if (!asked) return null;

		const { agentId } = asked;
		const answer = await askTelegram(() =>
			api.DELETE("/workspaces/{workspaceId}/agents/{agentId}/telegram/links/me", {
				params: { path: { workspaceId, agentId } },
			})
		);

		if ("failure" in answer) return telegramFailureLine(answer.failure, selfHosted);

		unlinked = { over: bots, agentIds: [...gone, agentId] };
		report(agentId, { kind: "unlinked" });
		void refresh();

		return null;
	}
</script>

{#snippet reported(outcome: TelegramOutcome, bot?: MemberTelegramBot)}
	<div aria-live="polite" class="flex flex-col gap-3 empty:hidden">
		{#if outcome.kind === "invited"}
			<TelegramInvitation
				purpose={outcome.purpose}
				invite={outcome.invite}
				{timezone}
				arrival={bot && {
					read: () =>
						api.GET("/workspaces/{workspaceId}/telegram-bots", { params: { path: { workspaceId } } }),
					arrived: (read: { bots: MemberTelegramBot[] }) => read.bots.some((held) => held.agentId === bot.agentId && held.linked),
					onarrived: () => void linked(bot),
				}}
			/>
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
{/snippet}

<ConfirmDialog
	bind:open={confirming}
	title="Unlink your Telegram from {asked?.agentName}?"
	description="Its questions stop reaching you there. Linking again takes a new link from this page."
	action="Unlink"
	onconfirm={unlink}
/>

<section id="telegram" class="flex flex-col gap-3" aria-labelledby="telegram-heading">
	<div class="flex flex-col gap-1">
		<Heading id="telegram-heading">Telegram</Heading>
		<SupportingText>
			Link your Telegram to an agent's bot and the questions it asks on work you handed it reach you there.
			Answer with a tap or a reply.
		</SupportingText>
	</div>

	{#if opened}
		{@render reported(opened)}
	{/if}

	{#if bots.kind === "loading"}
		<LoadingStack label="Loading Telegram bots" class="gap-2">
			<Skeleton class="h-12 w-full" />
			<Skeleton class="h-12 w-full" />
		</LoadingStack>
	{:else if bots.kind === "forbidden"}
		<SupportingText>Viewers do not receive agents' questions.</SupportingText>
	{:else if bots.kind === "unavailable"}
		<LoadFailure resource="Telegram bots" retry source={keys.telegramBots(workspaceId)} />
	{:else if bots.kind === "none"}
		<SupportingText>
			No agent in this workspace has a Telegram bot yet. An agent's owner connects one on the agent's page.
		</SupportingText>
	{:else}
		<RowGroup as="ul">
			{#each bots.bots as bot (bot.agentId)}
				{@const isLinked = linkedNow(bot)}
				<li class="flex flex-col gap-2 p-2.5">
					<div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between sm:gap-3">
						<div class="min-w-0">
							<p class="truncate text-sm text-ink-900">{bot.agentName}</p>
							<p class="truncate text-xs text-muted-foreground">
								{telegramHandle(bot.username)} · {isLinked
									? bot.linkedAs
										? `linked as @${bot.linkedAs}`
										: "linked"
									: "not linked"}
							</p>
						</div>
						{#if isLinked}
							<Button
								variant="secondary"
								size="sm"
								class="self-start sm:self-auto"
								aria-label="Unlink your Telegram from {bot.agentName}"
								onclick={() => askToUnlink(bot)}
							>
								Unlink
							</Button>
						{:else}
							<Button
								size="sm"
								class="self-start sm:self-auto"
								aria-label="Link your Telegram to {bot.agentName}"
								loading={pending.busy(bot.agentId)}
								onclick={() => link(bot.agentId)}
							>
								{pending.busy(bot.agentId) ? "Creating a link" : "Link Telegram"}
							</Button>
						{/if}
					</div>
					{@render reported(outcomes[bot.agentId] ?? { kind: "idle" }, bot)}
				</li>
			{/each}
		</RowGroup>
	{/if}
</section>
