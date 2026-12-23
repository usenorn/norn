<script lang="ts">
	import { authStep } from "#lib/auth/auth-step.svelte.js";
	import SignInPanel from "#lib/auth/sign-in-panel.svelte";
	import MailStitch from "#lib/auth/mail-stitch.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import CircleCheck from "@lucide/svelte/icons/circle-check";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import CircleDashed from "@lucide/svelte/icons/circle-dashed";
	import Info from "@lucide/svelte/icons/info";
	import { authPath } from "#lib/auth/return-to.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import InstanceLine from "#lib/components/norn/instance-line.svelte";
	import { newPasswordSchema, resetRequestSchema } from "#lib/auth/reset-password-schema.js";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import { minPasswordLength } from "#lib/auth/sign-up-schema.js";
	import type { PasswordReset } from "#lib/auth/types.js";
	import { resetPasswordPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const requestFormId = "reset-request-form";
	const passwordFormId = "new-password-form";

	let { data }: PageProps = $props();

	const dropped = new Dropped();

	const preview = $derived(
		import.meta.env.DEV
			? resetPasswordPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	const auth = $derived({ ...data.auth, ...preview?.auth });

	// svelte-ignore state_referenced_locally
	const requestForm = superForm(data.requestForm, {
		id: requestFormId,
		validators: zod4Client(resetRequestSchema),
		resetForm: false,
		...dropped.events,
	});
	const {
		form: requestData,
		enhance: requestEnhance,
		submitting: requestSubmitting,
		message: requestMessage,
	} = requestForm;

	// svelte-ignore state_referenced_locally
	const passwordForm = superForm(data.passwordForm, {
		id: passwordFormId,
		validators: zod4Client(newPasswordSchema),
		resetForm: false,
		...dropped.events,
	});
	const {
		form: passwordData,
		enhance: passwordEnhance,
		submitting: passwordSubmitting,
		message: passwordMessageStore,
	} = passwordForm;

	const reset = $derived<PasswordReset>(
		$passwordMessageStore ?? $requestMessage ?? preview?.reset ?? data.reset
	);

	$effect(() => {
		if (reset.kind !== "sent") return;
		const { email } = reset;
		requestData.update((current) => ({ ...current, email }), { taint: false });
	});

	const busy = $derived($requestSubmitting || $passwordSubmitting);

	const ssoOnly = $derived(Boolean(auth.sso) && !auth.password);
	const provider = $derived(auth.sso?.name ?? "your identity provider");

	const showRequestForm = $derived(
		!ssoOnly &&
			(reset.kind === "request" ||
				reset.kind === "sent" ||
				reset.kind === "link_expired" ||
				reset.kind === "link_used")
	);
	const showPasswordForm = $derived(!ssoOnly && reset.kind === "form");

	authStep(() => reset.kind);

	const title = $derived.by(() => {
		if (ssoOnly) return "Passwords aren't used here";
		switch (reset.kind) {
			case "request":
				return "Reset your password";
			case "sent":
				return "Check your email";
			case "form":
				return "Choose a new password";
			case "link_expired":
				return "This link expired";
			case "link_used":
				return "This link was already used";
			case "changed":
				return "Password changed";
			case "unavailable":
				return "Password reset unavailable";
		}
	});

	const lede = $derived.by(() => {
		if (ssoOnly) {
			return `This instance signs in through ${provider}, so there's nothing here to reset.`;
		}
		switch (reset.kind) {
			case "request":
				return "We'll email a link that works once and lasts an hour.";
			case "sent":
				return `If ${reset.email} has an account here, the link is on its way.`;
			case "form":
				return "Setting a new password signs you out on every other device.";
			case "link_expired":
				return "Links last an hour. Ask for a fresh one and use it straight away.";
			case "link_used":
				return "Each link works once. If you didn't reset your password, tell an admin.";
			case "changed":
				return null;
			case "unavailable":
				return "We couldn't finish that just now. Wait a moment and try again.";
		}
	});

	const notice = $derived.by(() => {
		if (ssoOnly) {
			return {
				variant: "muted" as const,
				icon: Info,
				title: `${provider} owns your password`,
				body: "Reset it with your identity provider and it works here immediately.",
			};
		}
		if (reset.kind === "changed") {
			return {
				variant: "success" as const,
				icon: Stitch,
				title: "Signed out everywhere else",
				body: "Sessions on your other devices ended just now.",
			};
		}
		return null;
	});

	const passwordRules = $derived([
		{
			met: $passwordData.password.length >= minPasswordLength,
			label: `At least ${minPasswordLength} characters`,
		},
		{ met: false, label: "Not a password you've used here" },
		...(auth.breachCheck
			? [{ met: false, label: "Checked against known breaches on submit" }]
			: []),
	]);

	const action = $derived.by(() => {
		if (ssoOnly) {
			return { label: `Continue with ${provider}`, href: authPath(page.url, "/sign-in"), form: null };
		}
		switch (reset.kind) {
			case "request":
				return { label: busy ? "Sending link" : "Send reset link", href: null, form: requestFormId };
			case "sent":
				return { label: busy ? "Sending link" : "Resend link", href: null, form: requestFormId };
			case "link_expired":
			case "link_used":
				return { label: busy ? "Sending link" : "Send a new link", href: null, form: requestFormId };
			case "form":
				return {
					label: busy ? "Setting password" : "Set password",
					href: null,
					form: passwordFormId,
				};
			case "changed":
				return { label: "Sign in", href: "/sign-in", form: null };
			case "unavailable":
				return { label: "Back to sign in", href: "/sign-in", form: null };
		}
	});

	const footerText = $derived(
		reset.kind === "sent" ? "Nothing about your account changes until you open the link." : null
	);
</script>

<svelte:head><title>{title} · Norn</title></svelte:head>

<SignInPanel {title} description={lede}>
	{#snippet content()}
		<DroppedSubmission {dropped} />

		{#if notice}
			{@const NoticeIcon = notice.icon}
			<Alert.Root variant={notice.variant}>
				<NoticeIcon aria-hidden="true" />
				<Alert.Title>{notice.title}</Alert.Title>
				<Alert.Description>{notice.body}</Alert.Description>
			</Alert.Root>
		{/if}

		{#if showRequestForm}
			<form id={requestFormId} method="POST" action="?/request" use:requestEnhance>
				{#if reset.kind === "sent"}
					<input type="hidden" name="email" value={reset.email} />
					<div class="flex flex-col items-center gap-2">
						<MailStitch />
						<Metadata format="number">Link expires in {reset.expiresIn}</Metadata>
						<SupportingText align="center">
							Check spam before asking an admin. The link works once and only on this instance.
						</SupportingText>
					</div>
				{:else}
					<Form.Field form={requestForm} name="email">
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
									bind:value={$requestData.email}
								/>
							{/snippet}
						</Form.Control>
						<Form.FieldErrors />
					</Form.Field>
				{/if}
			</form>
		{/if}

		{#if showPasswordForm}
			<form
				id={passwordFormId}
				method="POST"
				action="?/reset"
				use:passwordEnhance
				class="flex flex-col gap-4"
			>
				<input type="hidden" name="token" value={data.token ?? ""} />
				<Form.Field form={passwordForm} name="password">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>New password</Form.Label>
							<Input
								{...props}
								variant="access"
								type="password"
								autocomplete="new-password"
								disabled={busy}
								bind:value={$passwordData.password}
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>
				<ul class="flex flex-col gap-1.5">
					{#each passwordRules as rule (rule.label)}
						{@const RuleIcon = rule.met ? CircleCheck : CircleDashed}
						<li
							class="flex items-center gap-2 font-mono text-xs {rule.met
								? 'text-ink-600'
								: 'text-muted-foreground'}"
						>
							<RuleIcon
								class="size-icon-row shrink-0 {rule.met ? 'text-success' : 'text-muted-foreground'}"
								aria-hidden="true"
							/>
							{rule.label}
						</li>
					{/each}
				</ul>
			</form>
		{/if}

		{#if action.href}
			<Button href={action.href} size="access" class="w-full">{action.label}</Button>
		{:else}
			<Button type="submit" form={action.form} size="access" class="w-full" loading={busy}>
				{action.label}
			</Button>
		{/if}
	{/snippet}
	{#snippet footer()}
		{#if footerText}
			<SupportingText align="center">{footerText}</SupportingText>
		{/if}
		{#if action.href !== "/sign-in"}
			<Button href={authPath(page.url, "/sign-in")} variant="link" size="inline">Back to sign in</Button>
		{/if}
		<InstanceLine instance={auth} />
	{/snippet}
</SignInPanel>
