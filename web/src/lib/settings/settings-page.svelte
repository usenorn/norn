<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import type { Snippet } from "svelte";
	import type { IconComponent } from "#lib/utils.js";
	import SettingsBody from "./settings-body.svelte";

	let {
		title,
		description,
		meta,
		Icon,
		actions,
		toolbar,
		saveBar,
		children,
	}: {
		title: string;
		description: string;
		Icon?: IconComponent;
		meta?: string;
		actions?: Snippet;
		toolbar?: Snippet;
		saveBar?: Snippet;
		children: Snippet;
	} = $props();
</script>

<div class="relative flex min-h-0 min-w-0 flex-1 flex-col">
	<SettingsBody reserveActions={Boolean(saveBar)}>
		{#snippet header()}
			<div
				class={[
					"flex min-h-22 flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b py-4 @min-[54rem]/settings:min-h-26 @max-[34rem]/settings:min-h-19.5",
					toolbar ? "border-transparent" : "border-line-default",
				]}
			>
				<div class="flex min-w-0 flex-[1_1_10rem] flex-col gap-0.75">
					<div class="flex min-w-0 flex-wrap items-center gap-x-2.5 gap-y-1">
						<Heading as="h1" size="title">{title}</Heading>
						{#if meta}
							<span class="inline-flex min-w-0 items-center gap-1 rounded-xs bg-paper-3 px-1.5 py-0.5 text-xs text-ink-600 tabular-nums wrap-anywhere">
								{#if Icon}
									<Icon class="size-3" aria-hidden="true" />
								{/if}
								{meta}
							</span>
						{/if}
					</div>
					<SupportingText>{description}</SupportingText>
				</div>
				{#if actions}
					<div class="flex min-w-0 flex-wrap items-center gap-2 empty:hidden">
						{@render actions()}
					</div>
				{/if}
			</div>
			{@render toolbar?.()}
		{/snippet}
		{@render children()}
	</SettingsBody>
	{@render saveBar?.()}
</div>
