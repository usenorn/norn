<script lang="ts">
	import type { Snippet } from "svelte";
	import { cn } from "#lib/utils.js";

	let {
		label,
		placement = "header",
		children,
	}: {
		label: string;
		placement?: "header" | "footer";
		children: Snippet;
	} = $props();
</script>

<div
	role="region"
	aria-label={label}
	data-slot="console-bar"
	class={cn(
		"scrollbar-none flex h-11 min-w-0 flex-none items-center gap-1.5 overflow-x-auto px-3",
		placement === "header"
			? "border-t border-line-subtle bg-card"
			: "md:h-10 bg-primary text-primary-foreground dark:[--primary:var(--paper-2)] dark:[--primary-foreground:var(--ink-900)] dark:[--line-inverse:var(--ink-400)] dark:border-t dark:border-line-default animate-mark max-md:absolute max-md:inset-x-0 max-md:bottom-0 max-md:z-10"
	)}
>
	{@render children()}
</div>
