<script lang="ts">
	import type { SVGAttributes } from "svelte/elements";
	import { MediaQuery } from "svelte/reactivity";
	import { cn } from "#lib/utils.js";

	let {
		size = 16,
		class: className,
		role = "status",
		"aria-label": label = "Loading",
		...restProps
	}: SVGAttributes<SVGSVGElement> & { size?: number } = $props();

	const reducedMotion = new MediaQuery("(prefers-reduced-motion: reduce)");
	const period = 1270;
	let phase = $state(0.21);
	const crest = $derived(16 - 5 * Math.sin(phase * 2 * Math.PI));
	const curve = $derived(`M8 62 C25 62 35 ${crest} 58 ${crest} C91 ${crest} 91 54 62 54 C32 54 17 85 48 85 Q76 85 92 43`);
	const width = $derived(size <= 18 ? 10 : size < 36 ? 8.6 : 7.3);

	$effect(() => {
		if (reducedMotion.current) {
			phase = 0.21;
			return;
		}

		let frame = requestAnimationFrame(advance);
		function advance(now: number) {
			phase = (now % period) / period;
			frame = requestAnimationFrame(advance);
		}
		return () => cancelAnimationFrame(frame);
	});
</script>

<svg
	data-slot="spinner"
	class={cn("size-thread shrink-0 overflow-visible", className)}
	{role}
	aria-label={label}
	viewBox="0 0 100 100"
	width={size}
	height={size}
	fill="none"
	stroke-linecap="round"
	stroke-linejoin="round"
	{...restProps}
>
	<path d={curve} stroke="currentColor" stroke-width={width} opacity="0.413" />
	<path
		d={curve}
		stroke="var(--thread)"
		stroke-width={width * 1.28}
		pathLength="1"
		stroke-dasharray=".4 .6"
		stroke-dashoffset={-phase}
	/>
</svg>
