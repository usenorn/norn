<script module lang="ts">
	import { createContext } from "svelte";

	type Arrival = { email?: string; origin: DOMRect; destination: string };
	const [getArrival, provideArrival] = createContext<{
		readonly active: boolean;
		start: (next: Arrival) => void;
	}>();
	export { getArrival };
</script>

<script lang="ts">
	import { afterNavigate } from "$app/navigation";
	import type { Snippet } from "svelte";
	import { prefersReducedMotion } from "svelte/motion";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import { Spinner } from "#lib/components/ui/spinner/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { DURATION, ease, lift, mark } from "#lib/motion.js";

	let { children }: { children: Snippet } = $props();

	const confirmationTime = 920;
	const recoveryTime = 8000;
	let arrival = $state<Arrival>();
	let phase = $state<"signed-in" | "opening" | "delayed">("signed-in");
	let ready = false;

	provideArrival({
		get active() {
			return !!arrival;
		},
		start(next) {
			ready = false;
			phase = prefersReducedMotion.current || document.hidden ? "opening" : "signed-in";
			arrival = next;
		},
	});

	afterNavigate(() => {
		if (!arrival) return;
		ready = true;
		if (phase !== "signed-in" || prefersReducedMotion.current || document.hidden) arrival = undefined;
	});

	$effect(() => {
		if (!arrival) return;
		const confirmation = setTimeout(() => {
			if (ready) arrival = undefined;
			else phase = "opening";
		}, confirmationTime);
		const recovery = setTimeout(() => (phase = "delayed"), recoveryTime);
		return () => {
			clearTimeout(confirmation);
			clearTimeout(recovery);
		};
	});

	function gather(node: HTMLElement) {
		if (!arrival || prefersReducedMotion.current) return;
		const { origin } = arrival;
		const target = node.getBoundingClientRect();
		const x = origin.left + origin.width / 2 - target.left - target.width / 2;
		const y = origin.top + origin.height / 2 - target.top - target.height / 2;
		node.animate(
			[{ transform: `translate(${x}px, ${y}px) scale(${origin.width / target.width})` }, { transform: "none" }],
			{ duration: 540, easing: "cubic-bezier(.22,.75,.22,1)" }
		);
	}
</script>

{@render children()}

{#if arrival}
	<div
		class="arrival"
		data-slot="workspace-loader"
		out:mark={{ duration: 330, easing: ease.inOut }}
	>
		<div class="message" role="status" aria-atomic="true" out:lift={{ duration: DURATION.base, easing: ease.inOut }}>
			{#if phase === "signed-in"}
				<div class="symbol" {@attach gather}>
					<Stitch expanded />
				</div>
				<div class="success">
					<Heading size="title">You’re signed in</Heading>
					{#if arrival.email}<SupportingText size="body">{arrival.email}</SupportingText>{/if}
				</div>
			{:else}
				<div class="symbol" in:mark={{ duration: DURATION.panel }}>
					<Spinner size={52} aria-hidden="true" />
				</div>
				<p in:lift>Opening workspace</p>
			{/if}
		</div>
		{#if phase === "delayed"}
			<div class="continue">
				<Button href={arrival.destination} data-sveltekit-reload variant="link">Continue to workspace</Button>
			</div>
		{/if}
	</div>
{/if}

<style>
	.arrival {
		position: fixed;
		inset: 0;
		z-index: 60;
		display: grid;
		place-items: center;
		background: var(--background);
		animation: arrive 300ms var(--ease-in-out) both;
	}

	.message {
		display: grid;
		justify-items: center;
		grid-template-rows: 104px 56px;
		gap: 10px;
		text-align: center;
		width: min(368px, 100% - 48px);
	}

	.symbol {
		position: relative;
		display: grid;
		place-items: center;
		width: 100%;
		height: 100%;
		color: var(--ink-400);
	}

	.symbol :global([data-slot="stitch"]) {
		position: absolute;
		width: 100%;
		height: auto;
	}

	p {
		line-height: 28px;
		font-size: var(--text-issue);
		font-weight: 505;
	}

	.success {
		display: grid;
		gap: 6px;
		align-content: start;
		min-width: 0;
		overflow-wrap: anywhere;
		animation: settle 310ms var(--ease-entrance) 230ms backwards;
	}

	.continue {
		position: absolute;
		top: calc(50% + 92px);
	}

	@keyframes arrive {
		from { background: transparent; }
	}

	@keyframes settle {
		from { transform: translateY(8px); opacity: 0; }
	}
</style>
