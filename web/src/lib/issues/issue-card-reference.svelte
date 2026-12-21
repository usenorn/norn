<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { cn } from "#lib/utils.js";

	let {
		reference,
		selected,
		selecting,
		disabled = false,
		tabindex,
		onselect,
	}: {
		reference: string;
		selected: boolean;
		selecting: boolean;
		disabled?: boolean;
		tabindex?: number;
		onselect?: (extend: boolean) => void;
	} = $props();
</script>

<span class="inline-flex items-center gap-2">
	<Metadata format="code" class="w-(--reference-width) flex-none whitespace-nowrap [text-box:trim-both_cap_alphabetic]">
		{reference}
	</Metadata>
	{#if onselect}
		<span
			class={cn(
				"relative z-1 flex",
				!selecting && "motion-control opacity-0 group-hover/card:opacity-100 group-focus-within/card:opacity-100 pointer-coarse:opacity-100"
			)}
		>
			<Checkbox
				checked={selected}
				{disabled}
				{tabindex}
				aria-label="Select {reference}"
				onclick={(event) => {
					event.preventDefault();
					onselect(event.shiftKey);
				}}
			/>
		</span>
	{/if}
</span>
