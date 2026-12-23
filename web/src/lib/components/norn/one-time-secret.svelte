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
	}: {
		title: string;
		value: string;
		label: string;
		ondone: () => void;
		children: Snippet;
		actions?: Snippet;
	} = $props();
</script>

<SectionPanel tone="success">
	<div class="flex flex-col gap-1" role="status">
		<Heading>{title}</Heading>
		<SupportingText>{@render children()}</SupportingText>
	</div>
	<CommandSnippet command={value} {label} />
	<div class="flex flex-wrap gap-2">
		<Button onclick={ondone}>I have copied it</Button>
		{@render actions?.()}
	</div>
</SectionPanel>
