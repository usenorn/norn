<script lang="ts">
	import type { Snippet } from "svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";

	let { title, children }: { title: string; children: Snippet } = $props();
	const id = $props.id();
</script>

<section aria-labelledby={id} class="flex min-w-0 flex-col gap-3">
	<Heading {id}>{title}</Heading>
	<RowGroup>
		{@render children()}
	</RowGroup>
</section>
