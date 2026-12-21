<script lang="ts">
	import CodeBlock from "#lib/components/norn/code-block.svelte";
	import Check from "@lucide/svelte/icons/check";
	import Copy from "@lucide/svelte/icons/copy";
	import { Button } from "#lib/components/ui/button/index.js";
	import { cn } from "#lib/utils.js";

	let {
		command,
		label = "Copy",
		copied = false,
		variant = "secondary",
		class: className,
		oncopy,
	}: {
		command: string;
		label?: string;
		copied?: boolean;
		variant?: "secondary" | "ghost";
		class?: string;
		oncopy: (command: string) => void;
	} = $props();
</script>

<div class={cn("flex min-w-0 flex-col gap-2", className)}>
	<CodeBlock value={command} />
	<Button {variant} size="sm" class="w-max" onclick={() => oncopy(command)}>
		{#if copied}
			<Check aria-hidden="true" />
			Copied
		{:else}
			<Copy aria-hidden="true" />
			{label}
		{/if}
	</Button>
</div>
