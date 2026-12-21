<script lang="ts" module>
	import { tv, type VariantProps } from "#lib/utils.js";

	export const labelChipsVariants = tv({
		slots: {
			root: "flex min-w-0 items-center gap-2.5",
			tag: "",
			more: "tabular-nums text-2xs whitespace-nowrap text-muted-foreground",
		},
		variants: {
			place: {
				row: { root: "contents", tag: "hidden lg:inline-flex", more: "hidden lg:inline" },
				card: {},
				field: { root: "flex-1 flex-wrap" },
			},
		},
		defaultVariants: { place: "card" },
	});

	export type LabelChipsPlace = NonNullable<VariantProps<typeof labelChipsVariants>["place"]>;
</script>

<script lang="ts">
	import Tag from "#lib/components/norn/tag.svelte";
	import type { LabelColor } from "./labels";

	let {
		labels,
		place = "card",
	}: {
		labels: { id?: string; name: string; color: LabelColor }[];
		place?: LabelChipsPlace;
	} = $props();

	const shownAtMost = { row: 2, card: 1, field: Infinity };

	const styles = $derived(labelChipsVariants({ place }));
	const visible = $derived(labels.slice(0, shownAtMost[place]));
	const hidden = $derived(labels.length - visible.length);
</script>

<span class={styles.root()}>
	{#each visible as label (label.id ?? label.name)}
		<span data-row-label={place === "row" ? "" : undefined} class={place === "row" ? "hidden min-w-0 truncate lg:inline-flex" : "contents"}>
			<Tag name={label.name} color={label.color} class={styles.tag()} />
		</span>
	{/each}
	{#if hidden > 0}
		<span class={styles.more()}>+{hidden}</span>
	{/if}
</span>
