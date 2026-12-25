<script lang="ts">
	import { countLabel } from "#lib/workspace/navigation.js";
	import { navigating } from "$app/state";
	import ThreadIcon from "./thread-icon.svelte";
	import type { ThreadIconName } from "./thread-icons.js";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { headsTo } from "#lib/navigation/heading.js";
	import { cn, type IconComponent } from "#lib/utils.js";

	let {
		href,
		label,
		icon,
		thread,
		board,
		count,
		active = false,
		indent = false,
		stretched = false,
		size = "row",
		onclick,
		class: className,
	}: {
		href: string;
		label: string;
		icon?: IconComponent;
		thread?: ThreadIconName;
		board?: boolean;
		count?: number;
		active?: boolean;
		indent?: boolean;
		stretched?: boolean;
		size?: "row" | "touch";
		onclick?: (event: MouseEvent) => void;
		class?: string;
	} = $props();

	const opening = $derived(!active && headsTo(navigating.to?.url, href));
</script>

<a
	{href}
	data-slot={stretched ? undefined : "sidebar-row"}
	data-active={active || undefined}
	data-opening={opening || undefined}
	aria-busy={opening || undefined}
	data-indent={indent || undefined}
	aria-current={active ? "page" : undefined}
	{onclick}
	class={cn(
		"sidebar-item",
		stretched
			? "sidebar-item-stretched"
			: "sidebar-item-row",
		size === "touch" ? "h-11 gap-3 rounded-sm" : "h-control-md",
		indent && (size === "touch" ? "pl-8" : "pl-7"),
		className
	)}
>
	{#if thread}
		<ThreadIcon name={thread} {active} {board} unread={Boolean(count)} />
	{:else if icon}
		{@const Glyph = icon}
		<Glyph class="size-icon-row shrink-0" aria-hidden="true" />
	{/if}
	<span class="min-w-0 flex-1 truncate">{label}</span>
	{#if count !== undefined}
		<Metadata format="number">{countLabel(count)}</Metadata>
	{/if}
</a>
