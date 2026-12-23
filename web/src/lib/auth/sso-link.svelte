<script lang="ts">
	import type { Snippet } from "svelte";
	import { Button, type ButtonSize, type ButtonVariant } from "#lib/components/ui/button/index.js";
	import { ssoEntryPoint } from "./workspace-sign-in";

	let {
		workspace,
		returnTo = "/",
		variant = "default",
		size = "default",
		class: className,
		children,
	}: {
		workspace: string;
		returnTo?: string;
		variant?: ButtonVariant;
		size?: ButtonSize;
		class?: string;
		children: Snippet;
	} = $props();

	let leaving = $state(false);

	// The link has to keep its address until the browser has started to follow it, so the button
	// turns busy one task later and not during the click.
	function leave(event: MouseEvent) {
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;

		setTimeout(() => (leaving = true));
	}
</script>

<svelte:window onpageshow={(event) => event.persisted && (leaving = false)} />

<Button
	href={ssoEntryPoint(workspace, returnTo)}
	data-sveltekit-reload
	loading={leaving}
	onclick={leave}
	{variant}
	{size}
	class={className}
>
	{@render children()}
</Button>
