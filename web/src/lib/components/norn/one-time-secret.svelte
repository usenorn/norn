<script lang="ts">
	import type { Snippet } from "svelte";
	import CommandSnippet from "#lib/components/norn/command-snippet.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Button } from "#lib/components/ui/button/index.js";

	let {
		title,
		value,
		label,
		ondone,
		children,
		actions,
		panel = $bindable(null),
	}: {
		title: string;
		value: string;
		label: string;
		ondone: () => void;
		children: Snippet;
		actions?: Snippet;
		panel?: HTMLElement | null;
	} = $props();

	const id = $props.id();

	$effect(() => {
		const arriving = requestAnimationFrame(() => {
			panel?.scrollIntoView({ block: "center" });
			panel?.focus({ preventScroll: true });
		});

		return () => cancelAnimationFrame(arriving);
	});
</script>

<SectionPanel
	tone="success"
	tabindex={-1}
	aria-labelledby="{id}-title"
	aria-describedby="{id}-note"
	bind:ref={panel}
>
	<div class="flex flex-col gap-1">
		<Heading id="{id}-title">{title}</Heading>
		<SupportingText id="{id}-note">{@render children()}</SupportingText>
	</div>
	<CommandSnippet command={value} {label} />
	<div class="flex flex-wrap gap-2">
		<Button onclick={ondone}>I have copied it</Button>
		{@render actions?.()}
	</div>
</SectionPanel>
