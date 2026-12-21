<script lang="ts">
	import { onDestroy, onMount, tick, type Snippet } from "svelte";
	import { onNavigate } from "$app/navigation";
	import { provideTransition } from "./auth-step.svelte.js";
	import { getArrival } from "./workspace-arrival.svelte";
	import FieldThread from "./field-thread.svelte";
	import { prefersReducedMotion } from "svelte/motion";
	import { MediaQuery } from "svelte/reactivity";
	import Pause from "@lucide/svelte/icons/pause";
	import Play from "@lucide/svelte/icons/play";
	import { Button } from "#lib/components/ui/button/index.js";
	import { animateBeacon } from "./beacon.js";
	import landscape from "./beacon.svg?raw";
	import portrait from "./beacon-compact.svg?raw";

	let { signature, children, wide }: { signature: Snippet; children: Snippet; wide: boolean } = $props();

	let frame: HTMLDivElement;
	let glass: HTMLDivElement;
	let wordmark: HTMLDivElement;
	let content: HTMLDivElement;
	let thread: FieldThread;
	const arrival = getArrival();
	const animations = new Set<Animation>();

	function stop() {
		for (const animation of animations) animation.cancel();
		animations.clear();
	}

	function play(node: Element, frames: Keyframe[], duration: number, delay = 0) {
		const animation = node.animate(frames, {
			duration,
			delay,
			easing: "cubic-bezier(.22,.75,.22,1)",
			fill: "backwards",
		});
		animations.add(animation);
		animation.onfinish = () => animations.delete(animation);
		return animation;
	}

	function guideField(direction: "initial" | "forward" | "back") {
		const field = content.querySelector<HTMLInputElement | HTMLTextAreaElement>(
			"input[data-slot=input]:enabled, textarea:enabled"
		);
		const previous = document.activeElement;
		if (direction === "initial" && (!field || (previous !== document.body && previous !== field))) return;
		const target = field ?? content.querySelector("[data-slot=button].w-full:not(:disabled)");
		if (!target) return;

		const request = requestAnimationFrame(() => {
			const current = document.activeElement;
			if (!target.isConnected || (current !== previous && current !== document.body)) return;
			field?.focus({ preventScroll: true });
			if (prefersReducedMotion.current) return;
			if (content.querySelector("[data-slot=mail-stitch], [data-slot=stitch]")) return;
			thread.draw(target.getBoundingClientRect(), frame.getBoundingClientRect(), direction === "back");
		});
		return () => cancelAnimationFrame(request);
	}

	onMount(() => guideField("initial"));

	function prepare() {
		const before = glass.getBoundingClientRect();
		const top = wordmark.getBoundingClientRect().top;
		const email = content.querySelector("input[type=email]");
		const origin = email?.getBoundingClientRect();
		const padding = email ? parseFloat(getComputedStyle(email).paddingLeft) : 0;
		stop();
		thread.cancel();

		return (back: boolean) => {
			if (!frame?.isConnected || document.hidden) return;
			const keys = content.querySelector("[data-slot=input-otp]");
			if (!keys) guideField(back ? "back" : "forward");
			if (prefersReducedMotion.current) return;
			const after = frame.getBoundingClientRect();
			const inset = [
				before.top - after.top, after.right - before.right,
				after.bottom - before.bottom, before.left - after.left,
			];
			if (inset.some((value) => Math.abs(value) > 0.5)) {
				play(glass, [{ inset: inset.map((value) => value + "px").join(" ") }, { inset: "0px" }], 390);
				const delta = top - wordmark.getBoundingClientRect().top;
				play(wordmark, [{ transform: `translateY(${delta}px)` }, { transform: "none" }], 390);
			}

			if (keys) return;

			const identity = origin && content.querySelector("[data-auth-identity]");
			if (identity) {
				const address = identity.getBoundingClientRect();
				const x = origin.left + padding - address.left;
				const y = origin.top + (origin.height - address.height) / 2 - address.top;
				play(identity, [{ transform: `translate(${x}px, ${y}px)` }, { transform: "none" }], 385);
			}

			const entering = identity ? content.querySelector("form") : content;
			if (entering) play(entering, [{ opacity: 0 }, { opacity: 1 }], 270, identity ? 110 : 50);
		};
	}

	provideTransition(prepare);

	function holdScene(_node: HTMLElement) {
		return { duration: arrival.active && !document.hidden && !prefersReducedMotion.current ? 300 : 0 };
	}

	onNavigate(async (navigation) => {
		if (document.hidden) return;
		await tick();
		if (arrival.active) return;
		const confirmation = content.querySelector("[data-auth-confirmed]");
		if (confirmation) {
			if (prefersReducedMotion.current) return;
			await Promise.allSettled(confirmation.getAnimations().map((animation) => animation.finished));
			if (!document.startViewTransition || prefersReducedMotion.current || document.hidden) return;

			await new Promise<void>((ready) => {
				document.startViewTransition(async () => {
					ready();
					await navigation.complete;
				});
			});
			return;
		}
		const { from, to } = navigation;
		if (!to?.route.id?.startsWith("/(auth)/") || from?.route.id === to.route.id) return;
		const enter = prepare();
		const back = (navigation.type === "popstate" && navigation.delta < 0) || to.route.id === "/(auth)/sign-in";
		if (!prefersReducedMotion.current) {
			const exit = play(content, [
				{ opacity: 1 },
				{ opacity: 0, transform: `translateY(${back ? 7 : -7}px)` },
			], 145);
			await Promise.allSettled([exit.finished]);
		}
		return () => enter(back);
	});

	$effect(() => {
		if (prefersReducedMotion.current) stop();
	});

	onDestroy(stop);

	const compact = new MediaQuery("(width < 740px), (aspect-ratio < 4/5)");
	let paused = $state(false);
	let active = $state<SVGSVGElement>();

	function mountScene(node: HTMLDivElement) {
		if (prefersReducedMotion.current) return;

		const selector = compact.current ? ".portrait svg" : ".landscape svg";
		const svg = node.querySelector<SVGSVGElement>(selector)!;
		const stop = animateBeacon(svg);
		active = svg;

		return () => {
			stop();
			active = undefined;
		};
	}

	$effect(() => {
		if (paused) active?.pauseAnimations();
		else active?.unpauseAnimations();
	});
</script>

<main inert={arrival.active} out:holdScene|global>
	<div class="scene" aria-hidden="true" {@attach mountScene}>
		<div class="landscape">{@html landscape}</div>
		<div class="portrait">{@html portrait}</div>
	</div>
	<div class="frame" class:wide bind:this={frame}>
		<div class="command-surface" aria-hidden="true" bind:this={glass}>
			<div class="command-face"></div>
		</div>
		<div class="body">
			<div class="signature" bind:this={wordmark}>{@render signature()}</div>
			<div class="steps" bind:this={content}>{@render children()}</div>
		</div>
		<FieldThread bind:this={thread} />
	</div>
	{#if active}
		<div class="playback">
			<Button
				variant="secondary"
				size="icon"
				aria-label={paused ? "Play animation" : "Pause animation"}
				onclick={() => (paused = !paused)}
			>
				{#if paused}<Play />{:else}<Pause />{/if}
			</Button>
		</div>
	{/if}
</main>

<style>
	main {
		--access-gap: 24px;
		--access-height: var(--spacing-control-lg);
		--access-input: var(--text-issue);
		--access-title: 30px;
		position: relative;
		isolation: isolate;
		display: flex;
		flex-direction: column;
		align-items: center;
		min-height: 100dvh;
		padding: clamp(32px, 6dvh, 72px) 32px max(36px, env(safe-area-inset-bottom));
	}

	main[inert] {
		position: fixed;
		inset: 0;
		z-index: 50;
	}

	.scene {
		--align-x: 28%;
		--align-y: 36%;
		position: fixed;
		inset: 0;
		z-index: -1;
		container-type: size;
		overflow: clip;
		pointer-events: none;
		background: #141312;
	}

	.scene :global(svg) {
		position: absolute;
		max-width: none;
		width: max(100cqw, 100cqh * 1680 / 1080);
		height: max(100cqh, 100cqw * 1080 / 1680);
		left: var(--align-x);
		top: var(--align-y);
		transform: translate(calc(-1 * var(--align-x)), calc(-1 * var(--align-y)));
	}

	.portrait {
		display: none;
	}

	.playback {
		position: absolute;
		top: max(16px, env(safe-area-inset-top));
		right: max(16px, env(safe-area-inset-right));
		color-scheme: dark;
	}

	.frame {
		position: relative;
		isolation: isolate;
		margin-block: auto;
		width: min(100%, 454px);
		padding: 5px;
	}

	.frame.wide {
		width: min(100%, 646px);
	}

	.command-surface {
		position: absolute;
		inset: 0;
		display: flex;
		padding: 4px;
		pointer-events: none;
		z-index: -1;
	}

	.command-face {
		flex: 1;
		border-radius: calc(var(--radius-3xl) - 5px);
	}

	.body,
	.steps {
		display: flex;
		flex-direction: column;
		min-width: 0;
		gap: var(--access-gap);
	}

	.body {
		min-height: 502px;
		padding: 36px 38px;
	}

	.steps {
		flex: 1;
		overflow-wrap: anywhere;
	}

	.signature {
		display: flex;
		justify-content: center;
		margin-bottom: 4px;
	}

	@media (aspect-ratio > 9/5) {
		.scene {
			--align-y: 13%;
		}
	}

	@media (740px <= width < 940px) {
		.scene {
			--align-x: 18%;
			--align-y: 40%;
		}

		.frame {
			width: 400px;
		}

		.body {
			padding-inline: 26px;
		}
	}

	@media (width < 740px), (aspect-ratio < 4/5) {
		main {
			--access-gap: 18px;
			--access-height: 44px;
			--access-input: 16px;
			--access-title: 26px;
			padding: max(47vw, 21dvh) 14px max(36px, env(safe-area-inset-bottom));
		}

		main:has(:global([data-auth-long])) {
			padding-top: max(34vw, 110px);
		}

		.scene {
			--align-x: 45%;
			--align-y: 0%;
		}

		.playback {
			left: max(16px, env(safe-area-inset-left));
			right: auto;
		}

		.landscape {
			display: none;
		}

		.portrait {
			display: block;
		}

		.portrait :global(svg) {
			width: max(100cqw, 100cqh * 720 / 1560);
			height: max(100cqh, 100cqw * 1560 / 720);
		}

		.frame {
			margin-top: 0;
		}

		.body {
			min-height: 481px;
			padding: 24px 18px;
		}

		.signature :global(svg) {
			width: 84px;
			height: auto;
		}
	}

	@media (740px <= width) and (4/5 <= aspect-ratio) and (height <= 820px) {
		main:has(:global([data-auth-long])) {
			padding-block: 16px max(16px, env(safe-area-inset-bottom));
		}

		main:has(:global([data-auth-long])) .body {
			padding-block: 25px;
		}
	}

	@media (height < 600px) and (width >= 740px) {
		main {
			--access-gap: 16px;
			padding-block: 24px max(24px, env(safe-area-inset-bottom));
		}

		.body {
			min-height: 454px;
			padding-block: 22px;
		}

		.signature {
			margin: 0;
		}
	}
</style>
