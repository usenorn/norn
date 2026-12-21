<script lang="ts">
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Download from "@lucide/svelte/icons/download";
	import ImageIcon from "@lucide/svelte/icons/image";
	import X from "@lucide/svelte/icons/x";
	import { Button } from "#lib/components/ui/button/index.js";
	import { formatBytes, type AttachmentPanel } from "#lib/attachments/attachments.js";

	let {
		panel,
		working = false,
		onremove,
	}: { panel: AttachmentPanel; working?: boolean; onremove: (attachmentId: string) => void } =
		$props();
</script>

{#if panel.kind === "loading"}
	<Skeleton class="h-12" aria-busy="true" />
{:else if panel.kind === "unavailable"}
	<SupportingText>We could not read this issue's files.</SupportingText>
{:else if panel.kind === "empty"}
	<SupportingText>No files yet.</SupportingText>
{:else}
	<RowGroup as="ul">
		{#each panel.attachments as attachment (attachment.id)}
			<li class="flex items-center gap-2 border-b border-line-subtle pr-1 last:border-b-0">
				<a
					href={attachment.contentPath}
					download={attachment.fileName}
					class="flex min-w-0 flex-1 items-center gap-2 py-2 pl-3 motion-control hover:bg-accent"
				>
					{#if attachment.inline}
						<ImageIcon class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
					{:else}
						<Chisel name="attach" class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
					{/if}
					<span class="min-w-0 flex-1 truncate text-md tracking-snug text-ink-900">
						{attachment.fileName}
					</span>
					<span class="shrink-0 tabular-nums text-xs text-muted-foreground">
						{formatBytes(attachment.byteSize)}
					</span>
					<Download class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
				</a>
				<Button
					variant="ghost"
					size="sm"
					disabled={working}
					aria-label="Remove {attachment.fileName}"
					onclick={() => onremove(attachment.id)}
				>
					<X aria-hidden="true" />
				</Button>
			</li>
		{/each}
	</RowGroup>
{/if}
