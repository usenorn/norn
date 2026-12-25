<script lang="ts">
	import { authStep } from "#lib/auth/auth-step.svelte.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import SignInPanel from "#lib/auth/sign-in-panel.svelte";
	import MailStitch from "#lib/auth/mail-stitch.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { enhance as resendEnhance } from "$app/forms";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import CircleCheck from "@lucide/svelte/icons/circle-check";
	import CircleDashed from "@lucide/svelte/icons/circle-dashed";
	import Info from "@lucide/svelte/icons/info";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import { authPath } from "#lib/auth/return-to.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import InstanceLine from "#lib/components/norn/instance-line.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import { minPasswordLength, signUpSchema } from "#lib/auth/sign-up-schema.js";
	import type { SignUpOutcome } from "#lib/auth/types.js";
	import { atClock } from "#lib/time.js";
	import { signUpPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? signUpPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	let panel = $state<SignInPanel>();
	let resending = $state(false);
	let sent = $state<SignUpOutcome | null>(null);
	let timezone = $state("UTC");
	let secret = $state("");

	const dropped = new Dropped();

	const auth = $derived({ ...data.auth, ...preview?.auth });

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		validators: zod4Client(signUpSchema),
		resetForm: false,
		...dropped.events,
		onSubmit: () => {
			dropped.events.onSubmit();
			secret = $formData.password;
		},
		onUpdated: ({ form: answered }) => {
			if (answered.message?.outcome?.kind === "verification_sent") return;
			formData.update((entered) => ({ ...entered, password: secret, passwordConfirm: secret }), {
				taint: false,
			});
		},
	});
	const { form: formData, enhance, submitting, message, errors } = form;

	$effect(() => {
		timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
	});

	$effect(() => {
		if ($message?.outcome) sent = $message.outcome;
	});

	const outcome = $derived<SignUpOutcome | null>(sent ?? preview?.outcome ?? null);
	const resend = $derived($message?.resend ?? preview?.resend ?? "idle");

	$effect(() => {
		const prefill = preview?.form;
		if (prefill) formData.update((current) => ({ ...current, ...prefill }), { taint: false });
	});

	const busy = $derived(Boolean(preview?.busy) || $submitting || resending);
	const valid = $derived(signUpSchema.safeParse($formData).success);

	const verification = $derived(outcome?.kind === "verification_sent" ? outcome : null);
	const ssoDomain = $derived(outcome?.kind === "domain_uses_sso" ? outcome : null);
	const closed = $derived(!auth.signupsOpen || outcome?.kind === "closed");
	const showForm = $derived(!closed && !verification && !ssoDomain);

	authStep(() => verification ? "delivery" : ssoDomain ? "sso" : closed ? "closed" : "register");
	const passwordMismatch = $derived(
		$formData.passwordConfirm.length > 0 && $formData.password !== $formData.passwordConfirm
	);

	$effect(() => {
		if (!outcome || preview) return;
		panel?.focusTitle();
	});

	const eyebrow = $derived(
		closed || ssoDomain ? null : verification ? "Step 2 of 4" : "Step 1 of 4"
	);

	const title = $derived(
		verification
			? "Check your email"
			: closed
				? "Signups are closed here"
				: ssoDomain
					? `${ssoDomain.organization} uses single sign-on`
					: "Create your account"
	);

	const lede = $derived(
		verification
			? "A confirmation link is on its way. It works once and lasts an hour."
			: closed
				? "This instance does not create accounts from the sign-up form."
				: ssoDomain
					? "Your domain is already set up with an identity provider."
					: "Free for up to 10 people. Name your workspace next."
	);

	const notice = $derived.by(() => {
		if (closed) {
			return {
				variant: "muted" as const,
				icon: CircleDashed,
				title: "Signups are closed on this instance",
				body: "Accounts are created by invitation, or by your identity provider.",
			};
		}
		if (ssoDomain) {
			return {
				variant: "muted" as const,
				icon: Info,
				title: `This domain signs in through ${ssoDomain.provider}`,
				body: `${ssoDomain.provider} creates your account the first time you sign in. There is no password to set.`,
			};
		}
		if (outcome?.kind === "email_taken") {
			return {
				variant: "warning" as const,
				icon: CircleAlert,
				title: "An account already exists for this email",
				body: "Sign in instead, or reset the password from the sign-in screen.",
			};
		}
		if (outcome?.kind === "undeliverable") {
			return {
				variant: "destructive" as const,
				icon: TriangleAlert,
				title: "Could not create the account",
				body: "Email delivery is down, so the confirmation link cannot be sent. Nothing was created.",
			};
		}
		if (outcome?.kind === "rate_limited") {
			return {
				variant: "warning" as const,
				icon: CircleAlert,
				title: "Too many attempts from this address",
				body: "Wait a minute and try again.",
			};
		}
		if (outcome?.kind === "breach_check_unavailable") {
			return {
				variant: "warning" as const,
				icon: CircleAlert,
				title: "The password breach check is unavailable",
				body: "Passwords are checked against known breaches before an account is made. Try again shortly.",
			};
		}
		if (outcome?.kind === "refused") {
			return {
				variant: "destructive" as const,
				icon: TriangleAlert,
				title: "Could not create the account",
				body:
					outcome.reason ??
					"The server refused the request without saying why. Nothing was created. Try again, and tell us if it keeps happening.",
			};
		}
		if (outcome?.kind === "unavailable") {
			return {
				variant: "destructive" as const,
				icon: TriangleAlert,
				title: "Could not reach the server",
				body: "Nothing was created. Check your connection and try again.",
			};
		}
		return null;
	});

	const length = $derived($formData.password.length);
	const passwordRules = $derived([
		{
			met: length >= minPasswordLength,
			label: length > 0 && length < minPasswordLength
				? `${length} of ${minPasswordLength} characters`
				: `At least ${minPasswordLength} characters`,
		},
		{ met: length >= minPasswordLength && !passwordMismatch && $formData.passwordConfirm.length > 0, label: "Passwords match" },
	]);

	const action = $derived.by(() => {
		if (closed) return { label: "Go to sign in", href: "/sign-in" };
		if (ssoDomain) {
			return {
				label: `Continue with ${ssoDomain.provider}`,
				href: authPath(page.url, "/sign-in"),
			};
		}
		if (outcome?.kind === "email_taken") {
			return { label: "Sign in instead", href: "/sign-in" };
		}
		if (verification) {
			return { label: "I have confirmed, continue", href: "/create-workspace" };
		}
		if (outcome?.kind === "undeliverable") {
			return { label: "Try again", href: null };
		}
		return {
			label: busy ? "Creating account" : "Create account",
			href: null,
		};
	});

	const actionDisabled = $derived(busy || (action.href === null && !valid));

	function startAgain() {
		sent = null;
		secret = "";
		formData.update((current) => ({ ...current, password: "", passwordConfirm: "", terms: false }));
	}
</script>

<svelte:head><title>{title} · Norn</title></svelte:head>

<SignInPanel bind:this={panel} {title} description={lede} step={eyebrow} compact={showForm}>
	{#snippet content()}
		<DroppedSubmission {dropped} />

		{#if data.adding}
			<Alert.Root variant="muted">
				<Chisel name="invite" />
				<Alert.Title>You're already signed in</Alert.Title>
				<Alert.Description>
					Signing up creates a second account on this browser. You can switch between them at
					any time, and sign out of either on its own.
				</Alert.Description>
				<Alert.Action>
					<Button href={data.cancelTo} variant="secondary" size="sm">Cancel</Button>
				</Alert.Action>
			</Alert.Root>
		{/if}

		{#if notice}
			{@const NoticeIcon = notice.icon}
			<Alert.Root variant={notice.variant}>
				<NoticeIcon aria-hidden="true" />
				<Alert.Title>{notice.title}</Alert.Title>
				<Alert.Description>{notice.body}</Alert.Description>
			</Alert.Root>
		{/if}

		{#if verification}
			<div class="flex flex-col gap-3 text-center">
				<MailStitch />
				<SupportingText size="body" align="center">{verification.email}</SupportingText>
				<Metadata format="number">
					Sent {atClock(verification.requestedAt, "UTC")} · Expires {atClock(verification.expiresAt, "UTC")} UTC
				</Metadata>
				<div aria-live="polite">
					{#if resend === "limited"}
						<Notice variant="warning" title="Too many links requested">
							Wait a minute before asking for another. The last link still works.
						</Notice>
					{:else if resend === "unavailable"}
						<Notice variant="destructive" title="Could not send another link">
							The last link still works. Try again in a moment.
						</Notice>
					{/if}
				</div>
				<form
					method="POST"
					action="?/resend"
					class="flex items-center justify-between"
					use:resendEnhance={({ formData }) => {
						resending = true;
						dropped.current = false;
						formData.set("password", secret);
						formData.set("passwordConfirm", secret);
						return async ({ result, update }) => {
							try {
								if (result.type === "error") dropped.current = true;
								else await update({ reset: false });
							} finally {
								resending = false;
							}
						};
					}}
				>
					<input type="hidden" name="name" value={$formData.name} />
					<input type="hidden" name="email" value={$formData.email} />
					<input type="hidden" name="terms" value="true" />
					<input type="hidden" name="timezone" value={timezone} />
					<Button onclick={startAgain} disabled={busy} variant="link" size="inline">Start again</Button>
					<Button type="submit" disabled={busy} variant="link" size="inline">
						{busy ? "Sending" : "Send another link"}
					</Button>
				</form>
			</div>
		{/if}

		{#if showForm}
			<form
				id="sign-up-form"
				data-auth-long
				method="POST"
				action="?/signUp"
				use:enhance
				class="flex flex-col"
			>
				<input type="hidden" name="timezone" value={timezone} />
				<Form.Field {form} name="name">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Your name</Form.Label>
							<Input
								{...props}
								variant="access"
								autocomplete="name"
								placeholder="Rae Okafor"
								disabled={busy}
								bind:value={$formData.name}
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>

				<Form.Field {form} name="email">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Email</Form.Label>
							<Input
								{...props}
								variant="access"
								type="email"
								inputmode="email"
								autocomplete="email"
								autocapitalize="none"
								spellcheck="false"
								placeholder="you@example.com"
								disabled={busy}
								bind:value={$formData.email}
							/>
						{/snippet}
					</Form.Control>
					<Form.Description class="sr-only">Used for sign-in and notifications.</Form.Description>
					<Form.FieldErrors />
				</Form.Field>

				<Form.Field {form} name="password">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Password</Form.Label>
							<Input
								{...props}
								variant="access"
								type="password"
								autocomplete="new-password"
								disabled={busy}
								bind:value={$formData.password}
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>
				<Form.Field {form} name="passwordConfirm">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Repeat password</Form.Label>
							<Input
								{...props}
								variant="access"
								type="password"
								autocomplete="new-password"
								disabled={busy}
								aria-invalid={passwordMismatch ? "true" : undefined}
								bind:value={$formData.passwordConfirm}
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors message={passwordMismatch ? "Passwords do not match." : undefined} />
					</Form.Field>
				<ul class="rules" aria-live="polite">
					{#each passwordRules as rule (rule.label)}
						{@const RuleIcon = rule.met ? CircleCheck : CircleDashed}
						<li class:met={rule.met}>
							<RuleIcon size={14} aria-hidden="true" />
							{rule.label}
							{#if rule.met}<span class="sr-only">met</span>{/if}
						</li>
					{/each}
					{#if auth.breachCheck}
						<li><Info size={14} aria-hidden="true" />Checked against known breaches on submit</li>
					{/if}
				</ul>

				<Form.Field {form} name="terms">
					<Form.Control>
						{#snippet children({ props })}
							<label
								class="flex cursor-pointer items-start gap-2.25 text-sm leading-normal text-ink-600 text-pretty"
							>
								<Checkbox
									{...props}
									bind:checked={$formData.terms}
									disabled={busy}
									class="mt-px flex-none"
								/>
								<span>
									I agree to the
									<Button href="/terms" variant="link" size="inline">
										terms of service
									</Button>
									and the
									<Button href="/privacy" variant="link" size="inline">
										privacy notice
									</Button>.
								</span>
							</label>
						{/snippet}
					</Form.Control>
					{#if $errors.terms?.length}<Form.FieldErrors />{/if}
				</Form.Field>
			</form>
		{/if}

		<div class="flex flex-col gap-2.5">
			{#if action.href}
				<Button href={action.href} size="access" class="w-full">{action.label}</Button>
			{:else}
				<Button type="submit" form="sign-up-form" size="access" class="w-full" loading={busy} disabled={actionDisabled}>
					{action.label}
				</Button>
			{/if}

			{#if showForm && !outcome && auth.sso}
				<Button href={authPath(page.url, "/sign-in")} variant="outline" size="access" class="w-full">
					Continue with {auth.sso.name}
				</Button>
			{/if}
		</div>
	{/snippet}

	{#snippet footer()}
		<SupportingText align="center">
			Already have an account?
			<Button href={authPath(page.url, "/sign-in")} variant="link" size="inline">Sign in</Button>
		</SupportingText>
		<SupportingText align="center">
			Joining a team?
			<Button href="/accept-invitation" variant="link" size="inline">Open your invitation</Button>
		</SupportingText>
		<InstanceLine instance={auth} />
	{/snippet}
</SignInPanel>

<style>
	.rules {
		display: flex;
		flex-wrap: wrap;
		gap: 5px 16px;
		font-size: var(--text-xs);
		line-height: 18px;
		color: var(--muted-foreground);
		margin-block: 0 16px;
	}

	.rules li {
		display: flex;
		align-items: center;
		gap: 5px;
	}

	.met {
		color: var(--foreground);
	}

	.met :global(svg) {
		color: var(--success);
	}
</style>
