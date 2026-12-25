<script lang="ts" generics="T">
	import ExternalLink from "@lucide/svelte/icons/external-link";
	import Send from "@lucide/svelte/icons/send";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Spinner } from "#lib/components/ui/spinner/index.js";
	import type { ApiResult } from "#lib/api/attempt.js";
	import { Watch } from "#lib/api/watch.svelte.js";
	import { onDateAndTime } from "#lib/time.js";
	import type { TelegramLinkInvite, TelegramLinkPurpose } from "./telegram";

	const checkEveryMs = 3000;

	let {
		purpose,
		invite,
		timezone,
		arrival,
	}: {
		purpose: TelegramLinkPurpose;
		invite: TelegramLinkInvite;
		timezone: string;
		arrival?: {
			read: () => Promise<ApiResult<T>>;
			arrived: (read: T) => boolean;
			onarrived: () => void;
		};
	} = $props();

	let expired = $state(false);

	const watch = new Watch<T>({
		read: () => arrival!.read(),
		settled: (read) => arrival!.arrived(read) || Date.now() > Date.parse(invite.expiresAt),
		identify: () => invite.url,
		every: checkEveryMs,
		onended: (read) => {
			if (read === null) return;
			if (arrival!.arrived(read)) arrival!.onarrived();
			else expired = true;
		},
	});

	$effect(() => {
		if (!arrival) return;

		expired = false;
		watch.start(invite.url);

		return () => watch.stop();
	});
</script>

{#if expired}
	<Alert.Root>
		<Send aria-hidden="true" />
		<Alert.Title>That link expired</Alert.Title>
		<Alert.Description>Nobody used it in time. Create another one to try again.</Alert.Description>
	</Alert.Root>
{:else}
	<Alert.Root variant="success">
		<Send aria-hidden="true" />
		<Alert.Title>{purpose === "group" ? "Add the bot to a group" : "Open the bot in Telegram"}</Alert.Title>
		<Alert.Description>
			<span class="block">
				{purpose === "group"
					? "Choose the group in Telegram. The group is connected once your own linked account starts the bot there."
					: "Press Start in the chat that opens. The link works once."}
				It expires {onDateAndTime(invite.expiresAt, timezone)}.
			</span>
			{#if watch.state.kind === "watching"}
				<span class="mt-1 flex items-center gap-2"><Spinner size={14} aria-hidden="true" />Waiting for Telegram</span>
			{/if}
		</Alert.Description>
		<Alert.Action>
			<Button href={invite.url} target="_blank" rel="noopener noreferrer" size="sm" variant="secondary">
				<ExternalLink aria-hidden="true" />
				Open Telegram
			</Button>
		</Alert.Action>
	</Alert.Root>
	{#if watch.state.kind === "unreadable"}
		<div class="flex flex-wrap items-center gap-2">
			<SupportingText>Norn could not check whether Telegram answered.</SupportingText>
			<Button variant="secondary" size="sm" onclick={() => watch.retry()}>Check again</Button>
		</div>
	{/if}
{/if}
