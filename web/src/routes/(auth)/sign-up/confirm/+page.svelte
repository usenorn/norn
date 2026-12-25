<script lang="ts">
	import { authStep } from "#lib/auth/auth-step.svelte.js";
	import SignInPanel from "#lib/auth/sign-in-panel.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { enhance } from "$app/forms";
	import { page } from "$app/state";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import CircleDashed from "@lucide/svelte/icons/circle-dashed";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Progress } from "#lib/components/ui/progress/index.js";
	import InstanceLine from "#lib/components/norn/instance-line.svelte";
	import StepList, { type Step } from "#lib/components/norn/step-list.svelte";
	import type { SignUpConfirmation } from "#lib/auth/types.js";
	import { signUpConfirmPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data, form: submitted }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? signUpConfirmPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let panel = $state<SignInPanel>();
	let accepted = $state(false);
	let trying = $state(false);
	let unanswered = $state(false);
	let confirming = $state<HTMLFormElement | null>(null);

	const auth = $derived(data.auth);
	const confirmation = $derived<SignUpConfirmation>(
		unanswered
			? { kind: "unavailable" }
			: (submitted?.confirmation ?? preview ?? data.confirmation)
	);

	let started = false;

	authStep(() => confirmation.kind);

	$effect(() => {
		if (preview || submitted || started || data.confirmation.kind !== "confirming") return;

		started = true;
		confirming?.requestSubmit();
	});

	$effect(() => {
		if (confirmation.kind === "confirming") return;
		panel?.focusTitle();
	});

	const steps = $derived<Step[]>([
		{ label: "Link opened", state: "done" },
		{ label: "Creating your account", state: "active" },
		{ label: "Signing you in", state: "waiting" },
	]);

	const stage = $derived(accepted ? "confirmed" : confirmation.kind);
	const inProgress = $derived(stage === "confirming" || stage === "confirmed");

	const title = $derived.by(() => {
		switch (stage) {
			case "confirming":
				return "Confirming your email";
			case "confirmed":
				return "You're in";
			case "no_token":
				return "Open the link from your email";
			case "expired":
				return "This link expired";
			case "invalid":
				return "This link isn't recognised";
			case "used":
				return "This link was already used";
			case "email_taken":
				return "An account already exists for this email";
			case "unavailable":
				return "Couldn’t confirm your email";
		}
	});

	const lede = $derived.by(() => {
		switch (stage) {
			case "confirming":
				return "This takes a second. Your account is created as the link is opened.";
			case "confirmed":
				return "Your account is ready. Taking you to your workspace.";
			case "no_token":
				return "This page finishes a sign-up. Open the confirmation link we sent you.";
			case "expired":
				return "Confirmation links last an hour and this one is past it. Nothing was created.";
			case "invalid":
				return "The link is incomplete, or a newer one replaced it. Only the most recent link works.";
			case "used":
				return "Your account already exists. Sign in with the password you chose.";
			case "email_taken":
				return "Someone finished signing up with this address first. Sign in instead.";
			case "unavailable":
				return "We could not reach the server. The link has not been used, so you can try again.";
		}
	});

	const notice = $derived.by(() => {
		switch (stage) {
			case "expired":
			case "invalid":
				return {
					variant: "warning" as const,
					icon: CircleAlert,
					title: "Start over to get a new link",
					body: "Signing up again sends a fresh link and cancels this one.",
				};
			case "used":
			case "email_taken":
				return {
					variant: "muted" as const,
					icon: CircleDashed,
					title: "Nothing more to confirm",
					body: "Reset your password from the sign-in screen if you cannot get in.",
				};
			case "unavailable":
				return {
					variant: "destructive" as const,
					icon: TriangleAlert,
					title: "Could not reach the server",
					body: "Check your connection. Your link is still unused.",
				};
			default:
				return null;
		}
	});

	const action = $derived.by(() => {
		switch (stage) {
			case "confirmed":
				return { label: "Continue", href: "/" };
			case "no_token":
				return { label: "Create an account", href: "/sign-up" };
			case "expired":
			case "invalid":
				return { label: "Start again", href: "/sign-up" };
			case "used":
			case "email_taken":
				return { label: "Sign in", href: "/sign-in" };
			case "unavailable":
				return { label: "Try again", href: null };
			default:
				return null;
		}
	});
</script>

<svelte:head><title>{title} · Norn</title></svelte:head>

<SignInPanel
	bind:this={panel}
	{title}
	description={lede}
	step={inProgress ? "Step 2 of 4" : null}
>
	{#snippet content()}
		{#if stage === "confirmed"}
			<div class="confirmed" data-auth-confirmed role="status">
				<span class="sr-only">{title}</span>
				<Stitch expanded />
				{#if confirmation.kind === "confirmed"}
					<SupportingText align="center">{confirmation.email}</SupportingText>
				{/if}
			</div>
		{:else if stage === "confirming"}
			<div class="flex flex-col gap-2" aria-live="polite" aria-busy="true">
				<Progress indeterminate aria-label="Confirming your email" />
				<StepList {steps} />
			</div>
		{:else if notice}
			{@const NoticeIcon = notice.icon}
			<Alert.Root variant={notice.variant}>
				<NoticeIcon aria-hidden="true" />
				<Alert.Title>{notice.title}</Alert.Title>
				<Alert.Description>{notice.body}</Alert.Description>
			</Alert.Root>
		{:else if confirmation.kind === "no_token"}
			<Notice variant="muted" title="No confirmation token in this address">
				Open the link from the email rather than typing this address by hand.
			</Notice>
		{/if}

		<form
			bind:this={confirming}
			method="POST"
			use:enhance={() => {
				trying = true;

				return async ({ result, update }) => {
					trying = false;
					unanswered = result.type === "error";
					accepted = result.type === "redirect";
					if (!unanswered) await update();
				};
			}}
			class="contents"
		>
			<input type="hidden" name="token" value={data.token ?? ""} />

			{#if !accepted && action}
				<div class="flex flex-col gap-2">
					{#if action.href}
						<Button href={action.href} size="access" class="w-full">{action.label}</Button>
					{:else}
						<Button type="submit" size="access" class="w-full" loading={trying}>
							{trying ? "Trying again" : action.label}
						</Button>
					{/if}
				</div>
			{:else if stage === "confirming"}
				<noscript>
					<Button type="submit" size="access" class="w-full">Confirm your email</Button>
				</noscript>
			{/if}
		</form>
	{/snippet}

	{#snippet footer()}
		{#if stage !== "confirmed"}
			<SupportingText align="center">
				Already have an account?
				<Button href="/sign-in" variant="link" size="inline">Sign in</Button>
			</SupportingText>
		{/if}
		<InstanceLine instance={auth} />
	{/snippet}
</SignInPanel>

<style>
	.confirmed {
		height: 160px;
		animation: arrive 920ms var(--ease-entrance);
	}

	@keyframes arrive {
		0% { opacity: 0; transform: translateY(8px); }
		40%, 100% { opacity: 1; transform: none; }
	}
</style>
