<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ScrollText from "@lucide/svelte/icons/scroll-text";
	import ShieldCheck from "@lucide/svelte/icons/shield-check";
	import Sparkles from "@lucide/svelte/icons/sparkles";
	import Target from "@lucide/svelte/icons/target";
	import type { AgentIcon } from "./agents";

	let { icon, class: className }: { icon: AgentIcon; class?: string } = $props();
</script>

{#if icon === "inbox"}
	<Chisel name="inbox" class={className} aria-hidden="true" />
{:else if icon === "search"}
	<Chisel name="search" class={className} aria-hidden="true" />
{:else if icon === "terminal"}
	<Chisel name="terminal" class={className} aria-hidden="true" />
{:else if icon === "pencil"}
	<Chisel name="edit" class={className} aria-hidden="true" />
{:else if icon === "git-pull-request"}
	<Chisel name="pull-request" class={className} aria-hidden="true" />
{:else if icon === "shield-check"}
	<ShieldCheck class={className} aria-hidden="true" />
{:else if icon === "scroll-text"}
	<ScrollText class={className} aria-hidden="true" />
{:else if icon === "target"}
	<Target class={className} aria-hidden="true" />
{:else if icon === "sparkles"}
	<Sparkles class={className} aria-hidden="true" />
{:else}
	<Chisel name="agents" class={className} aria-hidden="true" />
{/if}
