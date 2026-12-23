<script lang="ts">
	import { onMount, tick, untrack } from "svelte";
	import { prefersReducedMotion } from "svelte/motion";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import ArrowLeft from "@lucide/svelte/icons/arrow-left";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import { actionPath, authPath } from "#lib/auth/return-to.js";
	import { signInCodeSchema } from "#lib/auth/sign-in-code-schema.js";
	import { getArrival } from "#lib/auth/workspace-arrival.svelte";
	import SignInKeys from "#lib/auth/sign-in-keys.svelte";
	import type { CodeDelivery, CodeResend, SignInCodeFailure } from "#lib/auth/types.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import InstanceLine from "#lib/components/norn/instance-line.svelte";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { signInCodePreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const resendFormId = "resend-code";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? signInCodePreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);
	const back = $derived(authPath(page.url, "/sign-in"));
	let entering = $state(false);
	let keyway: HTMLDivElement;
	const arrival = getArrival();
	const verified = $derived(arrival.active);
	let dropped = $state(false);

	const form = superForm(untrack(() => data.form), {
		validators: zod4Client(signInCodeSchema),
		resetForm: false,
		onSubmit() {
			dropped = false;
			resent.set(undefined);
			resendDropped = false;
		},
		onError: () => {
			dropped = true;
			$formData.code = "";
		},
		onResult({ result }) {
			if (result.type !== "redirect" || !keyway?.isConnected) return;
			arrival.start({ email, origin: keyway.getBoundingClientRect(), destination: result.location });
		},
	});

	const { form: formData, enhance, submitting, message, errors } = form;

	let resendDropped = $state(false);

	const resend = superForm(untrack(() => data.resendForm), {
		resetForm: false,
		onSubmit: () => {
			resendDropped = false;
		},
		invalidateAll: false,
		onUpdated({ form: answered }) {
			if (answered.message?.kind !== "sent") return;
			held = answered.message.delivery;
			dropped = false;
			$formData.code = "";
			message.set(undefined);
			errors.clear();
		},
		onError: () => {
			resendDropped = true;
		},
	});

	const { enhance: resendEnhance, submitting: resending, message: resent } = resend;

	let held = $state.raw<CodeDelivery | null>(null);
	const delivery = $derived(held ?? data.delivery);
	const email = $derived(preview?.email ?? delivery?.email);
	const resendAnswer = $derived<CodeResend["kind"] | undefined>(
		resendDropped ? "unavailable" : ($resent?.kind ?? preview?.resend)
	);

	let help = $state(false);
	let input = $state<HTMLInputElement | null>(null);
	let seconds = $state<number | null>(null);
	let wait = $state(0);
	const failure = $derived<SignInCodeFailure | undefined>($message ?? preview?.failure);
	const expired = $derived(seconds === 0);
	const ended = $derived(
		expired ||
			failure?.kind === "spent" ||
			failure?.kind === "rate_limited" ||
			resendAnswer === "ended"
	);
	const countdown = $derived(seconds === null ? null : clock(seconds));
	const notice = $derived.by(() => {
		if (expired) return "This code has expired. Start again.";
		if (resendAnswer === "ended") return "This sign-in is over. Start again.";
		if (resendAnswer === "too_soon") return "One was just sent. Ask again in a moment.";
		if (resendAnswer === "unavailable") return "Couldn’t send one. Your last code works.";
		if (dropped) return "Couldn’t check your code. Try again.";
		switch (failure?.kind) {
			case "incorrect":
				if (failure.attemptsLeft === 1) return "One try left. Use the newest email.";
				if (!$formData.code) return `Wrong code. ${failure.attemptsLeft} attempts left.`;
				break;
			case "spent":
				return "This code has expired or run out of attempts.";
			case "rate_limited":
				return "Too many attempts. Try again in two minutes.";
			case "unavailable":
				if (!$formData.code) return "Couldn’t check your code. Try again.";
		}
	});

	function clock(left: number): string {
		return [Math.floor(left / 60), left % 60].map((part) => String(part).padStart(2, "0")).join(":");
	}

	async function submitCode(code: string) {
		await tick();
		if (ended || verified || $submitting || $formData.code !== code) return;
		input?.form?.requestSubmit();
	}

	onMount(() => {
		entering = !ended && !prefersReducedMotion.current;
	});

	$effect(() => {
		if (!delivery) {
			seconds = null;
			wait = 0;
			return;
		}

		const now = Date.now();
		const deadline = now + delivery.remaining;
		const allowed = now + delivery.resendIn;
		const left = (moment: number) => Math.max(0, Math.ceil((moment - Date.now()) / 1000));
		const update = () => {
			const remaining = left(deadline);

			seconds = remaining;
			wait = left(allowed);
			if (!remaining) clearInterval(timer);
		};
		const timer = setInterval(update, 1000);
		update();
		return () => clearInterval(timer);
	});

	$effect(() => {
		if (resendAnswer) help = false;
	});

	$effect(() => {
		if ($submitting || verified || ended) {
			help = false;
			return;
		}
		if (!input || $resending) return;
		const frame = requestAnimationFrame(() => input?.focus({ preventScroll: true }));
		return () => cancelAnimationFrame(frame);
	});
</script>

<svelte:head><title>Check your email · Norn</title></svelte:head>

<div class="stage" class:entering={entering && !verified} class:verified>
	<form method="POST" action={actionPath(page.url, "verify")} use:enhance aria-busy={$submitting}>
		<input type="hidden" name="challengeId" value={$formData.challengeId} />
		<div class="intro">
			<Heading as="h1" size="access">Check your email</Heading>
			<p>
				{#if email}
					Enter the six-digit code sent to<br /><strong>{email}</strong>
				{:else}
					Enter the six-digit code we sent to your email.
				{/if}
			</p>
		</div>
		<Form.Field {form} name="code" class="gap-1.5">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label class="sr-only">Six-digit sign-in code</Form.Label>
					<div class="keyway" bind:this={keyway}>
						<SignInKeys
							{...props}
							bind:inputRef={input}
							bind:value={$formData.code}
							aria-invalid={props["aria-invalid"] || (failure?.kind === "incorrect" && !$formData.code)}
							disabled={ended || $submitting || verified}
							onValueChange={() => (help = false)}
							onComplete={submitCode}
						/>
						{#if entering && !verified}
							<svg
								data-slot="auth-thread"
								class="strand"
								viewBox="-184 -30 368 60"
								aria-hidden="true"
								onanimationend={() => (entering = false)}
							>
								<path
									d="M-203 3 C-180 -3 -167 -6 -144 1 S-107 8 -80 1 S-29 -6 0 0 S32 8 66 0 S101 -7 120 0 S166 8 206 -4"
									fill="none"
									stroke="var(--thread)"
									stroke-width="2.8"
									stroke-linecap="round"
									pathLength="1"
									stroke-dasharray=".46 1.54"
								/>
							</svg>
						{/if}
					</div>
				{/snippet}
			</Form.Control>
			<div class="feedback">
				{#if help}
					<span role="status">
						{#if wait > 0}
							Check spam, or ask for another code in {clock(wait)}.
						{:else}
							Check spam, or
							<Button type="submit" form={resendFormId} variant="link" size="inline" loading={$resending}>
								send another code
							</Button>.
						{/if}
					</span>
				{:else if $resending}
					<span role="status">Sending another code…</span>
				{:else if resendAnswer === "sent" && !$submitting && !$errors.code?.length && !failure && !$formData.code}
					<span role="status">A new code is on its way. The old one no longer works.</span>
				{:else if $submitting}
					<span role="status">Checking your code…</span>
				{:else if notice || $errors.code?.length}
					<Form.FieldErrors class="h-full justify-center">
						{#snippet children({ errors, errorProps })}
							<div class="problem" {...errorProps} role="alert">
								<CircleAlert size={15} aria-hidden="true" />
								{errors[0] ?? notice}
							</div>
						{/snippet}
					</Form.FieldErrors>
				{:else if countdown}
					Code expires in <span role="timer">{countdown}</span>
				{:else}
					Use the code from your latest email.
				{/if}
			</div>
		</Form.Field>
		{#if ended}
			<Button href={back} size="access">Start again</Button>
		{:else}
			<Form.Button size="access" loading={$submitting && !verified} disabled={verified} aria-busy={$submitting || verified}>
				{#if verified}
					<Stitch /> Signed in
				{:else}
					{$submitting ? "Checking…" : "Sign in"}
				{/if}
			</Form.Button>
		{/if}
		<footer>
			<div class="links">
				<Button href={back} variant="link" size="inline">
					<ArrowLeft /> Back to sign in
				</Button>
				<Button variant="link" size="inline" aria-expanded={help} disabled={$submitting || $resending} onclick={() => (help = !help)}>
					{help ? "Close help" : "No email?"}
				</Button>
				<noscript>
					Check spam if your email hasn’t arrived, or
					<button type="submit" form={resendFormId}>send another code</button>.
				</noscript>
			</div>
			<InstanceLine instance={data.auth} />
		</footer>
	</form>
</div>

<form
	id={resendFormId}
	method="POST"
	action={actionPath(page.url, "resend")}
	use:resendEnhance
	class="hidden"
>
	<input type="hidden" name="challengeId" value={$formData.challengeId} />
</form>

<style>
	.stage {
		position: relative;
		display: flex;
		flex: 1;
		min-width: 0;
		text-align: center;
	}

	.stage > form {
		display: flex;
		flex: 1;
		flex-direction: column;
		justify-content: space-between;
		gap: 16px;
		min-width: 0;
		--access-height: 44px;
	}

	.keyway {
		position: relative;
	}

	.strand {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
		z-index: 1;
		overflow: visible;
		opacity: 0;
	}

	.verified :is(.intro, .feedback, footer),
	.verified :global([data-slot="input-otp-separator"]),
	.verified :global([data-slot="input-otp-slot"]) {
		opacity: 0;
		animation: vanish 245ms ease-in-out both;
	}

	.verified form > :global([data-slot="button"]) {
		opacity: 0;
		animation: vanish 267ms ease-in-out 89ms both;
	}

	.verified :global([data-slot="input-otp-slot"]) {
		animation: close-key 290ms ease-in-out calc(var(--index) * 25ms) both;
	}

	@media (prefers-reduced-motion: no-preference) {
		.strand {
			animation: pass-thread 690ms linear;
		}

		.entering :global([data-slot="input-otp-slot"]) {
			--side: calc(2 * mod(var(--index), 2) - 1);
			animation: open-key 355ms cubic-bezier(.25, .86, .4, 1.17) calc(17ms + var(--index) * 60ms) backwards;
		}

		.entering .intro,
		.entering footer {
			animation: appear 310ms ease-out 175ms backwards;
		}

		.entering form > :global([data-slot="button"]) {
			animation: advance 560ms var(--ease-entrance) backwards;
		}

		.entering .feedback,
		.entering :global([data-slot="input-otp-separator"]) {
			animation: appear 245ms ease-in-out 405ms backwards;
		}
	}

	@keyframes pass-thread {
		from { opacity: 1; stroke-dashoffset: .46; }
		to { opacity: 1; stroke-dashoffset: -1; }
	}

	@keyframes open-key {
		from {
			opacity: 0;
			transform: translateY(calc(var(--side) * 14px)) rotate(calc(var(--side) * 8deg)) scale(.77, 0);
		}
		50% { opacity: 1; }
	}

	@keyframes close-key {
		from { opacity: 1; transform: scaleY(1); }
		50% { transform: translateY(-7px) scaleY(.55); }
		to { opacity: 0; transform: scaleY(.07); }
	}

	@keyframes advance {
		from { opacity: 0; transform: translateY(-50px); }
	}

	@keyframes appear {
		from { opacity: 0; }
	}

	@keyframes vanish {
		from { opacity: 1; }
		to { opacity: 0; }
	}

	.intro {
		display: grid;
		gap: 9px;
		padding-bottom: 5px;
	}

	p {
		font-size: var(--text-issue);
		line-height: 22px;
		color: var(--ink-600);
	}

	strong {
		color: var(--foreground);
		font-weight: 565;
		overflow-wrap: anywhere;
	}

	.feedback,
	.problem {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 6px;
		line-height: 18px;
	}

	.feedback {
		height: 40px;
		color: var(--ink-600);
		font-size: var(--text-sm);
	}

	.problem {
		color: var(--destructive);
		font-weight: 505;
	}

	.feedback :global(svg) {
		flex: none;
	}

	[role="timer"] {
		font: var(--text-xs) var(--font-mono);
		font-variant-numeric: tabular-nums;
		color: var(--foreground);
	}

	footer {
		border-top: 1px solid var(--border);
		padding-top: 12px;
		margin-top: 4px;
	}

	.links {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
	}

	.links :global([data-slot="button"]) {
		display: inline-flex;
		gap: 6px;
		height: 36px;
		font-weight: 505;
	}

	.links :global(a) {
		color: var(--ink-700);
	}

	@media (pointer: coarse) {
		.links :global([data-slot="button"]) {
			height: 44px;
		}
	}

	@media (scripting: none) {
		.links :global(button[data-slot="button"]) {
			display: none;
		}
	}

	@media (width < 740px) {
		p {
			font-size: var(--text-md);
			line-height: 20px;
		}

		.feedback,
		.problem {
			font-size: var(--text-xs);
		}
	}
</style>
