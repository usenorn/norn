<script lang="ts">
	import CodeBlock from "#lib/components/norn/code-block.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { onDateAndTime } from "#lib/time.js";
	import { deliveryDetail } from "./deliveries.remote";
	import {
		attemptDuration,
		outcomeLabel,
		type WebhookDelivery,
		type WebhookDeliveryDetail,
	} from "./webhooks";

	let {
		workspaceId,
		webhookId,
		delivery,
		timezone,
		preview,
	}: {
		workspaceId: string;
		webhookId: string;
		delivery: WebhookDelivery;
		timezone: string;
		preview?: WebhookDeliveryDetail;
	} = $props();

	const asked = $derived(
		preview ? null : deliveryDetail({ workspaceId, webhookId, deliveryId: delivery.id })
	);
	const detail = $derived(preview ?? asked?.current);
	const behind = $derived(
		asked?.current !== undefined &&
			(asked.current.delivery.attempt !== delivery.attempt ||
				asked.current.delivery.state !== delivery.state)
	);

	$effect(() => {
		if (behind) void asked?.refresh();
	});
</script>

{#if detail}
	{#if detail.attempts.length === 0}
		<SupportingText size="caption">Norn has not tried to send this yet.</SupportingText>
	{:else}
		<ul class="flex flex-col gap-2">
			{#each detail.attempts as tried (tried.attempt)}
				<li class="flex flex-col gap-1 rounded-md border border-line-subtle p-3">
					<div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
						<span class="text-sm text-ink-900">Attempt {tried.attempt}</span>
						<Metadata>
							{outcomeLabel(tried.outcome)}
							{#if tried.statusCode}· {tried.statusCode}{/if}
							· {attemptDuration(tried)}
							· {onDateAndTime(tried.startedAt, timezone)}
						</Metadata>
					</div>
					<p class="font-mono text-xs break-all text-muted-foreground">
						{tried.requestUrl}
						{#if tried.resolvedAddress}→ {tried.resolvedAddress}{/if}
					</p>
					{#if tried.error}
						<p class="text-xs text-destructive">{tried.error}</p>
					{/if}
					{#if tried.responseExcerpt}
						<CodeBlock value={tried.responseExcerpt} />
					{/if}
				</li>
			{/each}
		</ul>
	{/if}

	<div class="flex flex-col gap-1">
		<span class="text-xs font-medium tracking-snug text-ink-900">Payload</span>
		<CodeBlock value={JSON.stringify(detail.body, null, 2)} />
	</div>
{:else if asked?.error}
	<div class="flex flex-wrap items-center gap-3" role="alert">
		<SupportingText size="caption">This delivery could not be loaded.</SupportingText>
		<Button variant="secondary" size="sm" loading={asked.loading} onclick={() => asked.refresh()}>
			Try again
		</Button>
	</div>
{:else}
	<div class="flex flex-col gap-2" aria-busy="true" aria-label="Loading this delivery">
		<Skeleton class="h-14 w-full" />
		<Skeleton class="h-24 w-full" />
	</div>
{/if}
