<script lang="ts">
	import { Button } from "#lib/components/ui/button/index.js";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import ArrowUpRight from "@lucide/svelte/icons/arrow-up-right";
	import Pill from "#lib/components/norn/pill.svelte";
	import { evidenceLink, evidenceStateLabels, type MemoryEvidence } from "./memories";

	let { evidence, workspace }: { evidence: MemoryEvidence[]; workspace: string } = $props();
</script>

{#if evidence.length > 0}
	<ul class="flex flex-col gap-1.5" aria-label="Evidence">
		{#each evidence as cited, index (index)}
			{@const link = evidenceLink(workspace, cited)}
			<li class="flex min-w-0 flex-col gap-0.5 rounded-md border border-line-subtle px-2.5 py-2">
				<span class="flex flex-wrap items-center gap-x-2 gap-y-1 text-2xs text-muted-foreground">
					{link.detail ?? link.label}
					{#if cited.state === "changed" || cited.state === "unavailable"}
						<Pill tone={cited.state === "changed" ? "warning" : "muted"}>{evidenceStateLabels[cited.state]}</Pill>
					{/if}
				</span>
				{#if link.quote !== undefined}
					<blockquote class="text-sm leading-normal text-pretty break-words text-ink-900">“{link.quote}”</blockquote>
				{:else if link.href}
					<Button
						href={link.href}
						variant="link"
						size="inline"
						class="inline-flex min-w-0 items-center gap-1"
					>
						<span class="min-w-0 truncate">{link.label}</span>
						<ArrowUpRight class="size-3 shrink-0" aria-hidden="true" />
					</Button>
				{:else}
					<span class="text-sm text-ink-900">{link.label}</span>
				{/if}
			</li>
		{/each}
	</ul>
{:else}
	<SupportingText size="caption">It cites no evidence.</SupportingText>
{/if}
