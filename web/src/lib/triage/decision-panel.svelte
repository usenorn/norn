<script lang="ts">
	import type { Snippet } from "svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { lift } from "#lib/motion.js";
	import { triageFailureMessage, type TriageFailure } from "./triage";

	let {
		title,
		hint,
		failure,
		onclose,
		confirm,
		children,
	}: {
		title: string;
		hint?: string;
		failure: TriageFailure | null;
		onclose: () => void;
		confirm: Snippet;
		children: Snippet;
	} = $props();

	function takeFocus(panel: HTMLElement) {
		const first = panel.querySelector<HTMLElement>("[data-panel-first]:not(:disabled)");

		(first ?? panel).focus();
	}
</script>

<div
	class="floating-panel absolute right-4 bottom-14 left-4 z-50 max-h-[calc(100dvh-12rem)] max-w-130 overflow-y-auto sm:left-7"
	role="dialog"
	aria-label={title}
	tabindex="-1"
	transition:lift
	{@attach takeFocus}
>
	<div class="flex flex-col gap-2.5 p-3.5">
		<Eyebrow class="text-ink-600">{title}</Eyebrow>
		{@render children()}
		{#if failure}
			<p role="alert" class="text-sm text-destructive">{triageFailureMessage(failure)}</p>
		{/if}
		<div class="flex items-center gap-2">
			<span class="flex-1 text-sm text-muted-foreground">{hint}</span>
			<Button variant="ghost" size="sm" onclick={onclose}>Cancel</Button>
			{@render confirm()}
		</div>
	</div>
</div>
