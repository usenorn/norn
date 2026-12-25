<script lang="ts" module>
	import Tags from "@lucide/svelte/icons/tags";
	import { tv, type VariantProps } from "#lib/utils.js";

	export const blankLabels = { id: "blank-labels", icon: Tags };

	const blank = tv({
		base: "size-3.5 text-muted-foreground opacity-0",
		variants: {
			place: {
				row: "hidden group-hover/row:opacity-100 group-focus-within/row:opacity-100 lg:inline-block",
				card: "group-hover/card:opacity-100 group-focus-within/card:opacity-100",
			},
		},
	});
</script>

<script lang="ts">
	import RepeatedIcon from "#lib/components/norn/repeated-icon.svelte";
	import LabelChips from "./label-chips.svelte";
	import type { IssueLabel } from "./labels.js";

	let {
		labels,
		place,
	}: { labels: IssueLabel[]; place: NonNullable<VariantProps<typeof blank>["place"]> } = $props();
</script>

{#if labels.length > 0}
	<LabelChips {labels} {place} />
{:else}
	<RepeatedIcon id={blankLabels.id} class={blank({ place })} />
{/if}
