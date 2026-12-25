<script lang="ts">
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import ExternalLink from "@lucide/svelte/icons/external-link";
	import Wrench from "@lucide/svelte/icons/wrench";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import {
		failedPreviews,
		noPlanPreviewsLine,
		previewFixLabel,
		previewFixRequest,
		previewStateLabel,
		previewsView,
		reviewPreviewLine,
		type ReviewState,
	} from "./review";

	let {
		review,
		agentName,
		deciding,
		onfix,
	}: {
		review: ReviewState;
		agentName: string | undefined;
		deciding: boolean;
		onfix: (request: string) => Promise<string | null>;
	} = $props();

	let confirming = $state(false);

	const view = $derived(previewsView(review));
	const failed = $derived(failedPreviews(review));
</script>

<section class="flex min-w-0 flex-col gap-2" aria-label="Previews">
	<Eyebrow rule>Previews</Eyebrow>

	{#if view.kind === "none_configured"}
		<SupportingText size="caption">{noPlanPreviewsLine}</SupportingText>
	{:else}
		<ul class="flex min-w-0 flex-col">
			{#each view.previews as preview (preview.name)}
				<li class="flex min-w-0 flex-col gap-1 border-b border-line-subtle py-2 last:border-b-0">
					<div class="flex min-w-0 flex-wrap items-baseline gap-x-2.5 gap-y-1">
						<span class="font-mono text-xs text-ink-900">{preview.name}</span>
						<Metadata size="micro">on {preview.service}</Metadata>
						<Eyebrow
							tone={preview.state === "ready" ? "success" : preview.state === "failed" ? "danger" : "muted"}
						>
							{previewStateLabel(preview)}
						</Eyebrow>
						<span class="flex-1"></span>
						{#if preview.url}
							<a
								href={preview.url}
								target="_blank"
								rel="noreferrer noopener"
								class="inline-flex items-center gap-1 text-xs text-ink-900 underline underline-offset-2 hover:text-foreground"
							>
								Open
								<ExternalLink aria-hidden="true" class="size-3" />
							</a>
						{/if}
					</div>
					<p class="min-w-0 text-xs break-words text-muted-foreground">{reviewPreviewLine(preview)}</p>
				</li>
			{/each}
		</ul>

		{#if deciding && failed.length > 0}
			<div>
				<Button variant="outline" size="sm" onclick={() => (confirming = true)}>
					<Wrench aria-hidden="true" />
					{previewFixLabel(agentName)}
				</Button>
			</div>
		{/if}
	{/if}
</section>

<ConfirmDialog
	bind:open={confirming}
	title="Send this run back?"
	description="It finishes your review as a request for changes, with your draft comments, and asks for the failed previews to be fixed."
	action="Send it back"
	onconfirm={() => onfix(previewFixRequest(failed))}
/>
