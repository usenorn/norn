<script lang="ts">
	import { authStep } from "#lib/auth/auth-step.svelte.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import AccessPanel from "#lib/components/norn/access-panel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { untrack } from "svelte";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import Check from "@lucide/svelte/icons/check";
	import CircleCheck from "@lucide/svelte/icons/circle-check";
	import CircleDashed from "@lucide/svelte/icons/circle-dashed";
	import CircleX from "@lucide/svelte/icons/circle-x";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import X from "@lucide/svelte/icons/x";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import { teamSummary } from "#lib/team/teams.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Progress } from "#lib/components/ui/progress/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import { withSlot } from "#lib/account/accounts.js";
	import { attempt } from "#lib/api/attempt.js";
	import { inParallel } from "#lib/api/in-parallel.js";
	import { api } from "#lib/api/index.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { pollWhileVisible } from "#lib/api/polling.js";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import { invitationDeliveries } from "#lib/workspace/deliveries.remote.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { inviteSchema } from "#lib/workspace/invite-schema.js";
	import {
		counted,
		isEmailAddress,
		parseAddresses,
		withDeliveries,
		type Invite,
		type InviteStatus,
	} from "#lib/workspace/invites.js";
	import { membershipRoles, roleLabels, type MembershipRole } from "#lib/workspace/members.js";
	import { invitePreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const formId = "invite-form";
	const deliveryCheckMs = 1500;
	const resendsAtOnce = 5;

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? invitePreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	let roles = $state<Record<string, MembershipRole>>({});
	let teamIds = $state<Record<string, string[]>>({});
	let removed = $state.raw<string[]>([]);
	let held = $state.raw<Invite[] | null>(null);
	let notes = $state.raw<Record<string, string>>({});

	const pending = new Pending();
	const dropped = new Dropped();
	const workspace = $derived(data.target.name);
	const destination = $derived(
		withSlot(workspacePath(data.target.slug, "/my-tasks"), data.acting?.slot ?? null)
	);

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		validators: zod4Client(inviteSchema),
		resetForm: false,
		invalidateAll: false,
		...dropped.events,
		onSubmit() {
			dropped.events.onSubmit();
			held = null;
		},
	});
	const { form: formData, enhance, submitting, message } = form;

	$effect(() => {
		const seed = preview?.text;
		if (seed !== undefined) formData.update((current) => ({ ...current, addresses: seed }), { taint: false });
	});

	const answered = $derived($message?.kind === "results" ? $message.rows : []);
	const results = $derived(held ?? (answered.some((row) => row.invitationId) ? answered : null));
	const delivering = $derived(
		!preview && Boolean(results?.some((row) => row.invitationId && row.status === "pending"))
	);
	const deliveries = $derived(
		delivering ? invitationDeliveries({ workspaceId: data.target.id }) : null
	);

	$effect(() => {
		const watched = deliveries;

		return watched ? pollWhileVisible(() => watched.refresh(), deliveryCheckMs) : undefined;
	});

	$effect(() => {
		const outstanding = deliveries?.current;

		if (!outstanding) return;

		untrack(() => {
			if (results) held = withDeliveries(results, outstanding);
		});
	});

	function note(email: string, line: string | null) {
		const { [email]: _, ...rest } = notes;

		notes = line ? { ...rest, [email]: line } : rest;
	}

	async function resend(row: Invite) {
		if (!row.invitationId) return;

		const { email, invitationId } = row;

		note(email, null);

		const outcome = await pending.once(email, () =>
			attempt({
				run: () =>
					api.POST("/workspaces/{workspaceId}/invitations/{invitationId}/resend", {
						params: { path: { workspaceId: data.target.id, invitationId } },
					}),
			})
		);

		if (outcome?.kind === "done") {
			const { delivery } = outcome.value.invitation;

			held =
				results?.map((current) =>
					current.invitationId === invitationId ? { ...current, status: delivery } : current
				) ?? null;
		} else if (outcome) {
			note(email, outcome.kind === "refused" ? "could not be resent" : "no answer, try again");
		}
	}

	async function retryFailed() {
		await inParallel(
			rows.filter((row) => row.status === "failed"),
			resendsAtOnce,
			resend
		);
	}

	function inviteMore() {
		held = null;
		removed = [];
		notes = {};
		message.set(undefined);
		formData.update((current) => ({ ...current, addresses: "" }), { taint: false });
	}

	async function remove(row: Invite) {
		const { email, invitationId } = row;

		note(email, null);

		if (!invitationId) {
			removed = [...removed, email];

			return;
		}

		const outcome = await pending.once(email, () =>
			attempt({
				run: () =>
					api.DELETE("/workspaces/{workspaceId}/invitations/{invitationId}", {
						params: { path: { workspaceId: data.target.id, invitationId } },
					}),
			})
		);

		if (!outcome) return;

		if (outcome.kind === "done" || (outcome.kind === "refused" && outcome.status === 404)) {
			removed = [...removed, email];
		} else {
			note(email, outcome.kind === "refused" ? "could not be withdrawn" : "no answer, try again");
		}
	}

	function statusOf(email: string): InviteStatus {
		const refused = answered.find((row) => row.email === email && !row.invitationId);

		if (refused) return refused.status;
		if (!isEmailAddress(email)) return "invalid";

		return data.members.includes(email.toLowerCase()) ? "existing_member" : "pending";
	}

	function teamsFor(email: string): string[] {
		return teamIds[email] ?? (data.target.defaultTeamId ? [data.target.defaultTeamId] : []);
	}

	const composed = $derived<Invite[]>(
		parseAddresses($formData.addresses).map((email) => ({
			email,
			role: roles[email] ?? "member",
			teamIds: teamsFor(email),
			status: statusOf(email),
		}))
	);

	const rows = $derived<Invite[]>(
		(preview?.rows ?? results ?? composed)
			.filter((row) => !removed.includes(row.email))
			.map((row) => ({
				...row,
				role: roles[row.email] ?? row.role,
				teamIds: teamIds[row.email] ?? row.teamIds,
			}))
	);

	const counts = $derived({
		total: rows.length,
		sendable: rows.filter((row) => row.status === "pending").length,
		invalid: rows.filter((row) => row.status === "invalid").length,
		attention: rows.filter(
			(row) => row.status === "invalid" || row.status === "existing_member"
		).length,
		sent: rows.filter((row) => row.status === "sent").length,
		failed: rows.filter((row) => row.status === "failed").length,
		closed: rows.filter((row) => row.status === "closed").length,
	});

	const choices = $derived(
		JSON.stringify(
			Object.fromEntries(composed.map(({ email, role, teamIds }) => [email, { role, teamIds }]))
		)
	);
	const issued = $derived(rows.filter((row) => row.invitationId).length || counts.total);

	const sending = $derived(preview?.sending ?? $submitting);
	const progressing = $derived(sending || delivering);
	const busy = $derived(sending);

	const allSent = $derived(
		counts.sent + counts.closed > 0 && counts.sendable === 0 && counts.failed === 0
	);
	const composing = $derived(!progressing && counts.sent + counts.failed + counts.closed === 0);

	authStep(() => allSent ? "invited" : composing ? "compose" : "delivery");

	const title = $derived(
		allSent && counts.sent > 0 ? `Invited ${counted(counts.sent, "person", "people")} to ${workspace}` : "Invite your team"
	);
	const lede = $derived(
		allSent && counts.sent > 0
			? "Each one gets a link that's good for seven days."
			: counts.total === 0
				? "Paste a list of addresses. Roles are easy to change later."
				: "Roles are easy to change later."
	);

	const rowsLabel = $derived.by(() => {
		if (counts.failed > 0) return "Results";
		if (progressing) return "Sending";
		if (allSent) return "Invited";
		if (counts.attention > 0) return counted(counts.total, "address", "addresses");
		return counted(counts.total, "person", "people");
	});

	const rowsRight = $derived.by(() => {
		if (progressing) return { text: `${counts.sent} of ${issued} sent`, tone: "text-muted-foreground" };
		if (counts.failed > 0) return { text: `${counts.failed} failed`, tone: "text-destructive" };
		if (allSent) return { text: `${counts.sent} sent`, tone: "text-muted-foreground" };
		if (counts.attention > 0)
			return {
				text: `${counts.attention} need${counts.attention === 1 ? "s" : ""} attention`,
				tone: "text-warning",
			};
		return null;
	});

	const bounced = $derived.by(() => {
		if (counts.failed === 1) return "That address bounced at the provider. Everything else went out.";
		if (counts.failed === 2) return "Both addresses bounced at the provider. Everything else went out.";

		return "Those addresses bounced at the provider. Everything else went out.";
	});

	const notice = $derived.by(() => {
		if ($message?.kind === "forbidden") {
			return {
				variant: "destructive" as const,
				icon: CircleX,
				title: "You cannot invite people to this workspace",
				body: "Nothing was sent. An administrator can do it from Settings → Members.",
			};
		}
		if ($message?.kind === "unavailable") {
			return {
				variant: "destructive" as const,
				icon: CircleX,
				title: "Could not send those invitations",
				body: "We couldn't reach the server just now. Nothing was created — wait a moment and try again.",
			};
		}
		if (counts.failed > 0) {
			return {
				variant: "warning" as const,
				icon: TriangleAlert,
				title: `${counted(counts.failed, "invitation", "invitations")} didn't send`,
				body: bounced,
			};
		}
		return null;
	});

	const cta = $derived.by(() => {
		if (sending) return "Sending";
		if (counts.failed > 0) return `Retry the ${counts.failed} that failed`;
		if (allSent || delivering) return "Continue";
		if (counts.sendable > 0) return `Send ${counted(counts.sendable, "invitation", "invitations")}`;
		return "Send invitations";
	});

	const secondary = $derived(progressing ? null : allSent ? "Invite more" : "Skip for now");

	const footer = $derived(
		counts.invalid > 0
			? "Invalid addresses are skipped, not sent. Fix them or remove them."
			: counts.total === 0
				? "You can invite people any time from Settings → Members."
				: ""
	);

	const rowGlyph = {
		pending: CircleDashed,
		invalid: CircleX,
		existing_member: CircleCheck,
		sent: Check,
		failed: TriangleAlert,
		closed: X,
	};
	const rowGlyphTone = {
		pending: "text-muted-foreground",
		invalid: "text-destructive",
		existing_member: "text-muted-foreground",
		sent: "text-success",
		failed: "text-warning",
		closed: "text-muted-foreground",
	};
	const rowTone = {
		pending: "text-ink-900",
		invalid: "text-ink-900",
		existing_member: "text-muted-foreground",
		sent: "text-ink-600",
		failed: "text-ink-900",
		closed: "text-muted-foreground",
	};
	const rowNote: Record<InviteStatus, string | null> = {
		pending: null,
		invalid: "not an email address",
		existing_member: "already a member",
		sent: "sent",
		failed: "mailbox not found",
		closed: "no longer waiting",
	};
	const rowNoteTone = {
		pending: "text-muted-foreground",
		invalid: "text-destructive",
		existing_member: "text-muted-foreground",
		sent: "text-muted-foreground",
		failed: "text-warning",
		closed: "text-muted-foreground",
	};

	const pendable = (status: InviteStatus) => status === "pending";
	const editable = (row: Invite) => !row.invitationId && pendable(row.status);
	const removable = (row: Invite) => pendable(row.status) || row.status === "invalid";
</script>

<svelte:head><title>{title} · Norn</title></svelte:head>

<div class="my-auto flex w-full flex-col items-center gap-4">
	<AccessPanel class="max-w-140">
		<div class="flex flex-col gap-1.5">
			<div class="flex items-baseline justify-between gap-2">
				<Heading as="h1" size="access">{title}</Heading>
				{#if !allSent}
					<Eyebrow class="shrink-0">Step 4 of 4</Eyebrow>
				{/if}
			</div>
			<SupportingText size="body">{lede}</SupportingText>
		</div>

		<DroppedSubmission {dropped} />

		{#if notice}
			{@const NoticeIcon = notice.icon}
			<Alert.Root variant={notice.variant}>
				<NoticeIcon aria-hidden="true" />
				<Alert.Title>{notice.title}</Alert.Title>
				<Alert.Description>{notice.body}</Alert.Description>
			</Alert.Root>
		{/if}

		{#if composing || $submitting}
			<form id={formId} data-auth-long method="POST" use:enhance class:hidden={$submitting}>
				<input type="hidden" name="workspaceId" value={data.target.id} />
				<input type="hidden" name="defaultTeamId" value={data.target.defaultTeamId ?? ""} />
				<input type="hidden" name="choices" value={choices} />
				<Form.Field {form} name="addresses">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Email addresses</Form.Label>
							<Textarea
								{...props}
								rows={3}
								placeholder={"jun@northwind.co, milo@northwind.co\nada@northwind.co"}
								disabled={busy}
								bind:value={$formData.addresses}
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
					<Form.Description>
						Paste a list — commas, spaces or line breaks all work.
					</Form.Description>
				</Form.Field>
			</form>
		{/if}

		{#if counts.total > 0}
			<div
				class="flex flex-col overflow-hidden rounded-lg border border-line-default bg-card"
			>
				<div
					class="flex h-7.5 items-center justify-between gap-2 border-b border-line-subtle px-2.5"
				>
					<Eyebrow class="text-ink-600">{rowsLabel}</Eyebrow>
					{#if rowsRight}
						<span class="tabular-nums text-xs {rowsRight.tone}">{rowsRight.text}</span>
					{/if}
				</div>
				<ul>
					{#each rows as row (row.email)}
						{@const RowGlyph = rowGlyph[row.status]}
						{@const failed = notes[row.email]}
						{@const working = pending.busy(row.email)}
						<li
							class="relative flex min-h-8.5 flex-wrap items-center gap-2 border-b border-line-default py-2.5 pr-2 pl-2.5 last:border-b-0 sm:flex-nowrap sm:py-1"
						>
							<RowGlyph
								class="size-icon-row shrink-0 {rowGlyphTone[row.status]}"
								aria-hidden="true"
							/>
							<span
								class="min-w-0 flex-[1_1_160px] truncate tabular-nums text-sm max-sm:pr-8 {rowTone[row.status]}"
							>
								{row.email}
							</span>
							{#if failed}
								<span class="shrink-0 text-sm whitespace-nowrap text-destructive" role="alert">
									{failed}
								</span>
							{:else if rowNote[row.status]}
								<span class="shrink-0 text-sm whitespace-nowrap {rowNoteTone[row.status]}">
									{rowNote[row.status]}
								</span>
							{/if}
							{#if editable(row) || removable(row)}
								<span class="ml-auto flex shrink-0 items-center gap-2 max-sm:ml-0 {editable(row) ? "max-sm:w-full" : ""}">
									{#if editable(row)}
										<span class="w-[106px] max-sm:min-w-0 max-sm:flex-1">
											<Select.Root
												type="single"
												value={row.role}
												disabled={busy}
												onValueChange={(value) => (roles[row.email] = value as MembershipRole)}
											>
												<Select.Trigger size="sm" aria-label="Role for {row.email}">
													{roleLabels[row.role]}
												</Select.Trigger>
												<Select.Content>
													{#each membershipRoles as role (role)}
														<Select.Item value={role} label={roleLabels[role]}>
															{roleLabels[role]}
														</Select.Item>
													{/each}
												</Select.Content>
											</Select.Root>
										</span>
										{#if data.teams.length > 0}
											<span class="w-[124px] max-sm:min-w-0 max-sm:flex-1">
												<Select.Root
													type="multiple"
													value={row.teamIds}
													disabled={busy}
													onValueChange={(value) => (teamIds[row.email] = value)}
												>
													<Select.Trigger size="sm" aria-label="Teams for {row.email}">
														{teamSummary(row.teamIds, data.teams)}
													</Select.Trigger>
													<Select.Content>
														{#each data.teams as team (team.id)}
															<Select.Item value={team.id} label={team.name}>
																<TeamKey key={team.key} />
																{team.name}
															</Select.Item>
														{/each}
													</Select.Content>
												</Select.Root>
											</span>
										{/if}
									{/if}
									{#if removable(row)}
										<Button
											variant="ghost"
											size="icon-xs"
											class="max-sm:absolute max-sm:top-1.5 max-sm:right-2"
											aria-label={row.invitationId
												? `Revoke the invitation for ${row.email}`
												: `Remove ${row.email}`}
											loading={working}
											disabled={busy}
											onclick={() => remove(row)}
										>
											{#if !working}<X aria-hidden="true" />{/if}
										</Button>
									{/if}
								</span>
							{/if}
						</li>
					{/each}
				</ul>
			</div>
		{/if}

		{#if progressing}
			<div class="flex items-center gap-2.5" aria-live="polite">
				<Progress
					value={counts.sent}
					max={issued}
					aria-label="Sending invitations"
					class="flex-1"
				/>
				<Metadata format="number">
					{counts.sent} of {issued}
				</Metadata>
			</div>
		{/if}

		<ActionGroup>
			{#if counts.failed > 0}
				<Button size="access" loading={pending.any} onclick={retryFailed}>{cta}</Button>
			{:else if allSent || delivering}
				<Button size="access" href={destination}>{cta}</Button>
			{:else}
				<Button size="access" type="submit" form={formId} loading={sending} disabled={counts.sendable === 0}>
					{cta}
				</Button>
			{/if}
			{#if secondary}
				{#if allSent}
					<Button size="access" variant="ghost" onclick={inviteMore}>{secondary}</Button>
				{:else}
					<Button size="access" variant="ghost" href={destination}>{secondary}</Button>
				{/if}
			{/if}
		</ActionGroup>

		<div class="flex items-start gap-2 border-t border-line-subtle pt-4">
			<Chisel name="teams" class="mt-px size-icon-row shrink-0 text-muted-foreground" aria-hidden="true" />
			<SupportingText>
				Norn doesn't charge per seat. Invite designers, support, anyone who reads the work — the
				price is the same at 5 people and at 500.
			</SupportingText>
		</div>
	</AccessPanel>

	{#if footer}
		<p class="max-w-120 text-center text-sm leading-normal text-muted-foreground text-pretty">
			{footer}
		</p>
	{/if}
</div>
