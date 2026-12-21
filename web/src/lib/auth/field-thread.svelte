<script lang="ts">
	import { prefersReducedMotion, Tween } from "svelte/motion";

	const sweep = new Tween(1);
	const phase = $derived(sweep.current);
	const lift = $derived(1 - Math.min(1, phase / 0.66));
	const wave = $derived(11 * lift * lift);
	let left = $state(0);
	let top = $state(0);
	let width = $state(0);
	let reverse = $state(false);

	export function draw(field: DOMRect, panel: DOMRect, back: boolean) {
		left = field.left - panel.left;
		top = field.bottom - panel.top - 1;
		width = field.width;
		reverse = back;
		void sweep.set(0, { duration: 0 });
		void sweep.set(1, { duration: 620 });
	}

	export function cancel() {
		void sweep.set(1, { duration: 0 });
	}

	$effect(() => {
		if (prefersReducedMotion.current) cancel();
		return cancel;
	});
</script>

{#if phase < 1}
	<svg
		data-slot="auth-thread"
		aria-hidden="true"
		style:left="{left}px"
		style:top="{top}px"
		style:width="{width}px"
		class:reverse
		viewBox="0 -16 368 32"
	>
		<path
			d={`M1 -14 Q1 0 13 0 C48 ${-wave} 74 ${wave} 111 0 S175 ${-wave} 210 0 S272 ${wave} 308 0 Q331 ${-wave} 355 0 Q367 0 367 -14`}
			fill="none"
			stroke="var(--thread)"
			stroke-width="2.2"
			stroke-linecap="round"
			pathLength="1"
			stroke-dasharray=".46 1.54"
			stroke-dashoffset={0.46 - 1.46 * phase}
		/>
	</svg>
{/if}

<style>
	svg {
		position: absolute;
		transform: translateY(-50%);
		pointer-events: none;
		z-index: 1;
	}

	.reverse {
		transform: translateY(-50%) scaleX(-1);
	}
</style>
