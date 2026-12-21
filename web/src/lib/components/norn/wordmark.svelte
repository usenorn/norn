<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLSpanElement>, HTMLSpanElement> = $props();
</script>

<span
	bind:this={ref}
	class={cn("inline-flex items-center gap-2 text-ink-900", className)}
	{...restProps}
>
	<svg xmlns="http://www.w3.org/2000/svg" width="97" height="28" viewBox="0 0 346.265 100" role="img" aria-label="Norn">
	  <g><path fill="currentColor" d="M2 100V30C2 13.431 15.431 0 32 0C48.569 0 62 13.431 62 30V55L41 34V30C41 25.029 36.971 21 32 21C27.029 21 23 25.029 23 30V79Z"/><g fill="var(--thread)" transform="rotate(180 50 50)"><path d="M2 100V30C2 13.431 15.431 0 32 0C48.569 0 62 13.431 62 30V55L41 34V30C41 25.029 36.971 21 32 21C27.029 21 23 25.029 23 30V79Z"/></g></g>
	  <g fill="currentColor" fill-rule="evenodd" transform="translate(126.5 15.5) scale(.69)"><path d="M0 102V0H20.25L65.5 66.5V17.5L85 -2V100H64.75L19.5 33.5V82.5Z"/><path d="M134.75 21.5C159.1 21.5 174 36.2 174 60.25V63.25C174 87.3 159.1 102 134.75 102C110.4 102 95.5 87.3 95.5 63.25V60.25C95.5 36.2 110.4 21.5 134.75 21.5ZM134.75 38.5C122.5 38.5 116 46.35 116 60.25V63.25C116 77.15 122.5 85 134.75 85C147 85 153.5 77.15 153.5 63.25V60.25C153.5 46.35 147 38.5 134.75 38.5Z"/><path d="M185 100V23.5H204V38C208.5 27.1 217.1 22.5 229.5 22.5H235.5V32L225.5 42C212.1 42 205 49.75 205 64.5V100Z"/><path d="M246 100V23.5H265V34C270.1 25.9 278.3 21.5 289.25 21.5C307.05 21.5 318.5 32.95 318.5 52.3V82L298.5 102V55.25C298.5 44.65 293.55 39.25 284.1 39.25C273.1 39.25 266 46.85 266 59.15V100Z"/></g>
	</svg>
</span>
