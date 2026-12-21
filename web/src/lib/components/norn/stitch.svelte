<script lang="ts">
	import { prefersReducedMotion, Tween } from "svelte/motion";

	let { expanded = false, size = 16 }: { expanded?: boolean; size?: number } = $props();

	const progress = new Tween(1);
	const pull = $derived(ease(0.32, 0.82));
	const drawing = $derived(ease(0.36, 0.85));
	const width = $derived(expanded ? 5.6 : 8);
	const thread = $derived(expanded
		? `M-184 0 C-140 ${-25 * (1 - pull)} -104 ${28 * (1 - pull)} -65 0 S-32 -22 -21 -1 L-6 15 L26 -20 C68 -59 53 51 -6 37 C-50 26 -51 -22 -28 -32 C7 -55 35 -12 79 0 S143 -11 184 0`
		: "M-34 2 C-28 -18 -19 -20 -21 -1 L-6 15 L26 -20 C36 -1 9 35 -13 21 S-23 -20 2 -15 S14 11 34 3"
	);

	function ease(start: number, end: number) {
		const t = Math.min(1, Math.max(0, (progress.current - start) / (end - start)));
		return t * t * (3 - 2 * t);
	}

	$effect(() => {
		if (prefersReducedMotion.current) return;

		void progress.set(0, { duration: 0 });
		void progress.set(1, { duration: expanded ? 810 : 480 });
		return () => void progress.set(1, { duration: 0 });
	});
</script>

<svg
	data-slot="stitch"
	aria-hidden="true"
	width={expanded ? "100%" : size}
	height={expanded ? "100%" : size}
	viewBox={expanded ? "-184 -99 368 198" : "-34 -34 68 68"}
	fill="none"
	stroke="var(--thread)"
	stroke-linecap="round"
	stroke-linejoin="round"
	class="size-thread shrink-0"
>
	{#if progress.current < 1}
		<path
			d={thread}
			pathLength="1"
			stroke-dasharray={`${0.02 + 0.49 * ease(0, 0.36) - 0.412 * pull} 2`}
			stroke-dashoffset={-(expanded ? 0.291 : 0.16) * pull}
			stroke-width={width * (0.46 + 0.54 * pull)}
			opacity={ease(0, 0.13) * (1 - ease(0.64, 0.89))}
		/>
		{#if expanded}
			<circle
				r="38"
				stroke-width="1.5"
				opacity={0.4 * (1 - ease(0.65, 1)) * drawing}
				transform={`scale(${1 + ease(0.57, 1) * 0.52})`}
			/>
		{/if}
	{/if}
	<path
		d="M-21 -1 L-6 15 L26 -20"
		stroke-width={width}
		pathLength="1"
		stroke-dasharray="1"
		stroke-dashoffset={1 - ease(0.3, 0.68)}
	/>
</svg>
