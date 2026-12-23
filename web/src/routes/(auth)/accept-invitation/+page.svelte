<script lang="ts">
	import { authStep } from "#lib/auth/auth-step.svelte.js";
	import AccessPanel from "#lib/components/norn/access-panel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { applyAction, enhance as confirmEnhance, type SubmitFunction } from "$app/forms";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import Stitch from "#lib/components/norn/stitch.svelte";
	import CircleDashed from "@lucide/svelte/icons/circle-dashed";
	import CircleX from "@lucide/svelte/icons/circle-x";
	import Info from "@lucide/svelte/icons/info";
	import { sessionParam, withSlot } from "#lib/account/accounts.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Avatar from "#lib/components/ui/avatar/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import WorkspaceMark from "#lib/components/norn/workspace-mark.svelte";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import InstanceLine from "#lib/components/norn/instance-line.svelte";
	import { minPasswordLength } from "#lib/auth/sign-up-schema.js";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import SsoLink from "#lib/auth/sso-link.svelte";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { acceptInvitationSchema } from "#lib/workspace/accept-invitation-schema.js";
	import {
		invitedHeadline,
		linkFailure,
		type AcceptInvitation,
		type InvitationContext,
		type InvitationDetail,
	} from "#lib/workspace/accept-invitation.js";
	import { initialsOf } from "#lib/account/accounts.js";
	import { onDate } from "#lib/time.js";
	import { roleLabels } from "#lib/workspace/members.js";
	import { acceptInvitationPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const formId = "accept-invitation-form";
	const confirmFormId = "confirm-invitation-form";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? acceptInvitationPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let timezone = $state("UTC");
	let joining = $state(false);
	let chosen = "";

	const dropped = new Dropped();

	const auth = $derived(data.auth);

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		id: formId,
		validators: zod4Client(acceptInvitationSchema),
		resetForm: false,
		...dropped.events,
		onSubmit() {
			dropped.events.onSubmit();
			chosen = $formData.password;
		},
		onUpdated({ form: answered }) {
			if (answered.message?.kind === "joined") return;
			formData.update((entered) => ({ ...entered, password: chosen, repeat: chosen }), {
				taint: false,
			});
		},
	});
	const { form: formData, enhance, submitting, message } = form;

	$effect(() => {
		timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
	});

	const offered = $derived<AcceptInvitation>(preview ?? data.invitation);
	const refused = $derived(
		$message?.kind === "unavailable" &&
			(offered.kind === "create_account" || offered.kind === "confirm")
	);
	const invitation = $derived<AcceptInvitation>(refused ? offered : ($message ?? offered));

	const detail = $derived<InvitationDetail | undefined>(
		invitation.kind === "create_account" ||
			invitation.kind === "confirm" ||
			invitation.kind === "sign_in_required" ||
			invitation.kind === "sso_required"
			? invitation
			: undefined
	);

	const context = $derived<InvitationContext | undefined>(detail);


	const invitedMeta = $derived(
		detail
			? [detail.invitedBy?.email, `sent ${onDate(detail.invitedAt, "UTC")}`]
					.filter(Boolean)
					.join(" · ")
			: ""
	);

	const workspaceMeta = $derived.by(() => {
		if (!detail) return "";

		const teams = (detail.teams ?? []).map((team) => `${team} team`);
		const role = "role" in invitation ? roleLabels[invitation.role] : "";

		return [...teams, role].filter(Boolean).join(" · ");
	});

	const note = $derived.by(() => {
		if (invitation.kind === "create_account") {
			const team = invitation.teams[0];

			return team
				? `You'll land in the ${team} team. That can change any time.`
				: "You can be put on a team once you are in.";
		}

		if (invitation.kind === "confirm") {
			return "You keep your account and switch workspaces from the sidebar.";
		}

		return null;
	});

	const busy = $derived($submitting || joining);

	const confirming: SubmitFunction = () => {
		joining = true;
		dropped.current = false;

		return async ({ result }) => {
			try {
				if (result.type === "error") dropped.current = true;
				else await applyAction(result);
			} finally {
				joining = false;
			}
		};
	};

	const passwordHint = $derived(
		$formData.password.length > 0 && $formData.password.length < minPasswordLength
			? `${minPasswordLength} characters minimum. This one is shorter.`
			: `${minPasswordLength} characters minimum.`
	);



	const workspaceName = $derived(
		"workspace" in invitation ? invitation.workspace.name : ""
	);

	const title = $derived.by(() => {
		switch (invitation.kind) {
			case "no_token":
				return "Open your invitation link";
			case "invalid":
				return "This invitation link isn't recognised";
			case "expired":
				return "This invitation expired";
			case "revoked":
				return "This invitation was withdrawn";
			case "already_accepted":
				return "This invitation was already used";
			case "create_account":
			case "sign_in_required":
			case "confirm":
				return `Join ${invitation.workspace.name}`;
			case "address_mismatch":
				return "This invitation is for someone else";
			case "sso_required":
				return `${invitation.workspace.name} signs in through single sign-on`;
			case "joined":
				return "You're in";
			case "unavailable":
				return "Couldn’t open the invitation";
		}
	});

	const lede = $derived.by(() => {
		switch (invitation.kind) {
			case "no_token":
				return "Invitations arrive by email. Open the link in that message, or paste the whole link into your address bar.";
			case "invalid":
				return "Check you copied the whole link. If it still doesn't work, ask an admin to send a new one.";
			case "expired":
				return "Links last seven days. Ask an admin to send a fresh one and use it straight away.";
			case "revoked":
				return "An administrator withdrew it before it was used. Ask them to invite you again.";
			case "already_accepted":
				return "Each link works once. Sign in with the account you created.";
			case "create_account":
				return `You were invited as ${roleLabels[invitation.role]}. Choose a name and a password to finish.`;
			case "sign_in_required":
				return `${invitation.email} already has an account here. Sign in, then open this link again.`;
			case "confirm":
				return `You were invited as ${roleLabels[invitation.role]}. There is nothing else to set up.`;
			case "address_mismatch":
				return invitation.signedIn.length > 0
					? `This invitation was issued to ${invitation.email}. You are signed in as ${invitation.signedIn
							.map((account) => account.account.email)
							.join(" and ")}. Add that address to this browser to accept it.`
					: `This invitation was issued to ${invitation.email}. Sign in with that address to accept it.`;
			case "sso_required":
				return "Accept the invitation by signing in with your identity provider. There is no password to set.";
			case "joined":
				return `Welcome to ${invitation.workspace.name}.`;
			case "unavailable":
				return "We couldn't finish that just now. Wait a moment and try again.";
		}
	});

	const notice = $derived.by(() => {
		if (invitation.kind === "sso_required") {
			return {
				variant: "muted" as const,
				icon: Info,
				title: "Your identity provider owns this account",
				body: "Signing in through it accepts the invitation and creates your account if you have none.",
			};
		}
		if (invitation.kind === "joined") {
			return {
				variant: "success" as const,
				icon: Stitch,
				title: `You are a member of ${invitation.workspace.name}`,
				body: "The invitation link is spent now and cannot be used again.",
			};
		}
		if (refused) {
			return {
				variant: "destructive" as const,
				icon: CircleX,
				title: "The invitation could not be accepted",
				body: "Nothing changed. Wait a moment and try again.",
			};
		}
		if (invitation.kind === "unavailable") {
			return {
				variant: "destructive" as const,
				icon: CircleX,
				title: "The invitation could not be accepted",
				body: "Nothing changed. Open the link again in a moment.",
			};
		}
		return null;
	});

	const showForm = $derived(invitation.kind === "create_account");

	authStep(() => invitation.kind);

	type Action = { label: string; href?: string; form?: string; sso?: string };

	const action = $derived.by<Action>(() => {
		switch (invitation.kind) {
			case "create_account":
				return {
					label: busy ? "Joining" : "Create account and join",
					form: formId,
				};
			case "confirm":
				return {
					label: busy ? "Joining" : `Join ${invitation.workspace.name}`,
					form: confirmFormId,
				};
			case "sso_required":
				return { label: "Continue with single sign-on", sso: invitation.workspace.slug };
			case "sign_in_required":
			case "already_accepted":
				return { label: "Sign in", href: "/sign-in" };
			case "joined":
				return {
					label: `Open ${invitation.workspace.name}`,
					href: withSlot(
						workspacePath(invitation.workspace.slug, "/my-tasks"),
						invitation.slot ?? null
					),
				};
			default:
				return { label: "Back to sign in", href: "/sign-in" };
		}
	});

	const footer = $derived.by(() => {
		const until = detail ? onDate(detail.expiresAt, "UTC") : "";

		if (invitation.kind === "create_account") {
			return `The invitation is good until ${until}. Accounts exist only by invitation.`;
		}

		if (invitation.kind === "confirm") return `The invitation is good until ${until}.`;

		if (invitation.kind === "already_accepted") {
			return "Forgotten the password? Reset it from the sign-in screen.";
		}

		return null;
	});
</script>

<svelte:head><title>{title} · Norn</title></svelte:head>

<div class="my-auto flex w-full flex-col items-center gap-4">
	<AccessPanel class="max-w-100">
		{#if detail}
			<div class="flex items-center gap-2.5">
				<WorkspaceMark
					name={detail.workspace.name}
					logoUrl={detail.workspace.logoUrl}
					class="size-7 flex-none text-base"
				/>
				<div class="flex min-w-0 flex-col gap-0.5">
					<Heading as="h1" size="label">{invitedHeadline(detail)}</Heading>
					<span class="tabular-nums text-xs break-all text-muted-foreground">{invitedMeta}</span>
					<Metadata format="number">{workspaceMeta}</Metadata>
				</div>
			</div>
		{:else}
			<div class="flex flex-col gap-1.5">
				<Heading as="h1" size="access">{title}</Heading>
				<SupportingText size="body">{lede}</SupportingText>
			</div>
		{/if}

		<DroppedSubmission {dropped} />

		{#if notice}
			{@const NoticeIcon = notice.icon}
			<Alert.Root variant={notice.variant}>
				<NoticeIcon aria-hidden="true" />
				<Alert.Title>{notice.title}</Alert.Title>
				<Alert.Description>{notice.body}</Alert.Description>
			</Alert.Root>
		{/if}

		{#if showForm}
			<form id={formId} method="POST" action="?/join" data-auth-long use:enhance class="flex flex-col gap-1">
				<input type="hidden" name="timezone" value={timezone} />
				<input type="hidden" name="token" value={data.token ?? ""} />
				{#if $formData.terms}
					<input type="hidden" name="terms" value="true" />
				{/if}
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

				<div class="flex flex-col gap-1">
					<Label for="invited-email">Invited email · read only</Label>
					<Input id="invited-email" variant="access" value={invitation.kind === "create_account" ? invitation.email : ""} disabled />
					<Metadata size="label">This invitation is tied to this address.</Metadata>
				</div>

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
					<Form.Description>{passwordHint}</Form.Description>
					<Form.FieldErrors />
				</Form.Field>

				<Form.Field {form} name="repeat">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Repeat password</Form.Label>
							<Input
								{...props}
								variant="access"
								type="password"
								autocomplete="new-password"
								disabled={busy}
								bind:value={$formData.repeat}
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>
			</form>
		{/if}

		{#if invitation.kind === "confirm"}
			<div
				class="flex items-center gap-2.5 rounded-lg border border-line-default bg-paper-1 px-3 py-2.5"
			>
				<Avatar.Root size="sm" class="flex-none">
					<Avatar.Fallback>{initialsOf(invitation.email)}</Avatar.Fallback>
				</Avatar.Root>
				<div class="flex min-w-0 flex-1 flex-col gap-px">
					<span class="truncate text-md text-ink-900">{data.signedInAs || invitation.email}</span>
					<span class="tabular-nums text-xs break-all text-muted-foreground">{invitation.email}</span>
				</div>
				<Button
					href="/sign-in?add=1&return={encodeURIComponent(page.url.pathname + page.url.search)}"
					variant="link"
					size="inline"
				>
					Switch
				</Button>
			</div>
		{/if}

		<div class="flex flex-col gap-3">
			{#if showForm}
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
					<Form.FieldErrors />
				</Form.Field>
			{/if}

			{#if invitation.kind === "confirm"}
				<form
					id={confirmFormId}
					method="POST"
					action={`?/confirm&${sessionParam}=${invitation.slot}`}
					use:confirmEnhance={confirming}
				>
					<input type="hidden" name="timezone" value={timezone} />
					<input type="hidden" name="token" value={data.token ?? ""} />
				</form>
			{/if}

			{#if action.sso}
				<SsoLink
					workspace={action.sso}
					returnTo={`${page.url.pathname}${page.url.search}`}
					size="access"
					class="w-full"
				>
					{action.label}
				</SsoLink>
			{:else if action.href}
				<Button href={action.href} size="access" class="w-full">{action.label}</Button>
			{:else if action.form}
				<Button type="submit" form={action.form} size="access" class="w-full" loading={busy}>
					{action.label}
				</Button>
			{/if}

			{#if invitation.kind === "address_mismatch"}
				<Button
					href={`/sign-in?add=1&return=${encodeURIComponent(page.url.pathname + page.url.search)}`}
				>
					Sign in as {invitation.email}
				</Button>
			{/if}

			{#if note}
				<SupportingText align="center">{note}</SupportingText>
			{/if}
		</div>
	</AccessPanel>

	<div class="flex w-full max-w-form flex-col items-center gap-2">
		{#if footer}
			<SupportingText align="center">{footer}</SupportingText>
		{/if}
		<InstanceLine instance={auth} />
	</div>
</div>
