<script lang="ts">
	import type { Snippet } from "svelte";
	import AccessPanel from "#lib/components/norn/access-panel.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";

	let {
		title,
		description,
		step,
		compact = false,
		identity,
		content,
		footer,
	}: {
		title: string;
		description: string | null;
		step?: string | null;
		compact?: boolean;
		identity?: Snippet;
		content: Snippet;
		footer: Snippet;
	} = $props();

	let intro: HTMLDivElement;

	export function focusTitle() {
		intro.querySelector("h1")?.focus({ preventScroll: true });
	}
</script>

<div class="panel" class:compact>
	<AccessPanel>
		<div class="flex flex-col gap-2" bind:this={intro}>
			<div class="title" class:stepped={step}>
				<Heading as="h1" size="access" tabindex={-1} class="focus:outline-none">{title}</Heading>
				{#if step}<Eyebrow class="shrink-0">{step}</Eyebrow>{/if}
			</div>
			{#if description || identity}
				<div>
					{#if description}
						<SupportingText size="body" class="max-w-[40ch]">{description}</SupportingText>
					{/if}
					{@render identity?.()}
				</div>
			{/if}
		</div>
		{@render content()}
	</AccessPanel>
	<footer>
		{@render footer()}
	</footer>
</div>

<style>
	.panel {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--access-gap);
	}

	.title {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 8px;
	}

	@media (width <= 400px) {
		.stepped {
			--access-title: 23px;
		}
	}

	.compact {
		--access-gap: 16px;
		--access-section-gap: 16px;
	}

	.compact footer {
		padding-top: 15px;
	}

	footer {
		display: flex;
		flex-direction: column;
		margin-top: auto;
		align-items: center;
		gap: 6px;
		border-top: 1px solid var(--border);
		padding-top: 21px;
	}

	@media (width < 740px), (aspect-ratio < 4/5) {
		footer {
			padding-top: 16px;
		}
	}
</style>
