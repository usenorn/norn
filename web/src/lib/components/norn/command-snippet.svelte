<script lang="ts">
	import CodeBlock from "#lib/components/norn/code-block.svelte";
	import CopyButton from "#lib/components/norn/copy-button.svelte";
	import { cn } from "#lib/utils.js";

	let {
		command,
		label = "Copy",
		variant = "secondary",
		class: className,
	}: {
		command: string;
		label?: string;
		variant?: "secondary" | "ghost";
		class?: string;
	} = $props();
</script>

<div class={cn("flex min-w-0 flex-col gap-2", className)}>
	<CodeBlock value={command} />
	<CopyButton text={command} {label} {variant} />
</div>
