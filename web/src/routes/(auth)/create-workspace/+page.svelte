<script lang="ts">
	import { authStep } from "#lib/auth/auth-step.svelte.js";
	import SignInPanel from "#lib/auth/sign-in-panel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import ArrowLeft from "@lucide/svelte/icons/arrow-left";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import AccountIdentity from "#lib/account/account-identity.svelte";
	import * as Form from "#lib/components/ui/form/index.js";
	import StepList, { type Step } from "#lib/components/norn/step-list.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Progress } from "#lib/components/ui/progress/index.js";
	import {
		createWorkspaceSchema,
		slugFromName,
		slugSuggestions,
	} from "#lib/workspace/create-workspace-schema.js";
	import { addressTaken } from "#lib/workspace/address.remote.js";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import { teamKeyFromName } from "#lib/team/teams.js";
	import { slugRedirectDays } from "#lib/workspace/settings.js";
	import type { WorkspaceCreationFailure } from "#lib/workspace/types.js";
	import { createWorkspacePreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const typingPauseMs = 300;

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? createWorkspacePreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let slugEdited = $state(false);
	let keyEdited = $state(false);
	let checked = $state.raw("");

	const dropped = new Dropped();

	const auth = $derived(data.auth);
	const workspace = $derived({ ...data.workspace, ...preview?.workspace });

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		validators: zod4Client(createWorkspaceSchema),
		resetForm: false,
		...dropped.events,
	});
	const { form: formData, enhance, submitting, message } = form;

	const failure = $derived<WorkspaceCreationFailure | null>(preview?.failure ?? $message ?? null);

	$effect(() => {
		const prefill = preview?.form;
		if (prefill) formData.update((current) => ({ ...current, ...prefill }), { taint: false });
	});

	const busy = $derived(preview?.busy || $submitting);
	const additional = $derived(workspace.existingWorkspace !== null);

	$effect(() => {
		const { success, data: slug } = createWorkspaceSchema.shape.slug.safeParse($formData.slug);
		const timer = setTimeout(() => (checked = success && !preview ? slug : ""), typingPauseMs);

		return () => clearTimeout(timer);
	});

	const lookup = $derived(checked ? addressTaken(checked) : null);
	const taken = $derived.by(() => {
		if (failure?.kind === "slug_taken" && failure.slug === $formData.slug) return failure;
		if (checked === $formData.slug.trim() && lookup?.current) {
			return { slug: checked, suggestions: slugSuggestions(checked) };
		}

		return null;
	});
	const keyTaken = $derived(
		failure?.kind === "team_key_taken" && failure.key === $formData.teamKey.toUpperCase()
	);

	const notice = $derived.by(() => {
		if (failure?.kind === "signed_out") {
			return {
				title: "Your sign-in has expired",
				body: "The workspace was not created. Sign in again and it will pick up where you left off.",
			};
		}

		if (failure?.kind === "unavailable") {
			return {
				title: "Could not reach the server",
				body: "Nothing was created. Check your connection and try again.",
			};
		}

		return null;
	});

	const eyebrow = $derived(additional ? "Second workspace" : "Step 3 of 4");
	const title = $derived(additional ? "Create another workspace" : "Create a workspace");
	const lede = $derived(
		additional
			? `A second workspace shares nothing with ${workspace.existingWorkspace} — separate members, projects and history.`
			: "Two things now. Everything else is a setting."
	);

	const steps = $derived<Step[]>([
		{ label: "Creating the workspace", state: "active" },
		{
			label: $formData.teamName
				? `Setting up the ${$formData.teamName} team`
				: "Setting up your first team",
			state: "waiting",
		},
		{ label: "Preparing your first cycle", state: "waiting" },
	]);

	const footerText = $derived(
		additional
			? "Switch workspaces from the sidebar, or with ⌘⇧O."
			: `The names and the identifier can change later — old links keep working for ${slugRedirectDays} days.`
	);

	authStep(() => busy ? "creating" : "details");

	function pickSuggestion(slug: string) {
		slugEdited = true;
		formData.update((current) => ({ ...current, slug }));
		message.set(undefined);
	}

	function pickKey(teamKey: string) {
		keyEdited = true;
		formData.update((current) => ({ ...current, teamKey }));
		message.set(undefined);
	}

	function fieldValue(event: Event) {
		return (event.currentTarget as HTMLInputElement).value;
	}

	function deriveSlug(event: Event) {
		if (slugEdited) return;
		$formData.slug = slugFromName(fieldValue(event));
	}

	function deriveTeamKey(event: Event) {
		if (keyEdited) return;
		$formData.teamKey = teamKeyFromName(fieldValue(event));
	}

	function claimSlug(event: Event) {
		slugEdited = fieldValue(event).trim() !== "";
	}

	function claimKey(event: Event) {
		keyEdited = fieldValue(event).trim() !== "";
	}
</script>

<svelte:head><title>{title} · Norn</title></svelte:head>

{#snippet suggestions(values: string[], pick: (value: string) => void)}
	<div class="flex h-7 items-center gap-1.5 overflow-x-auto px-1">
		{#if values.length > 0}
			<Metadata size="label">Free:</Metadata>
			{#each values as value (value)}
				<Button variant="chip" size="chip" onclick={() => pick(value)}>{value}</Button>
			{/each}
		{/if}
	</div>
{/snippet}

{#if workspace.returnTo}
	<Button
		variant="ghost"
		size="sm"
		href={workspace.returnTo.href}
		class="-mt-1 -ml-2 w-fit max-w-full"
	>
		<ArrowLeft data-icon="inline-start" aria-hidden="true" />
		<span class="min-w-0 truncate">Back to {workspace.returnTo.name}</span>
	</Button>
{/if}

<SignInPanel {title} description={lede} step={eyebrow} compact>
	{#snippet identity()}
		{#if data.owner && data.choices > 1}
			<div
				class="mt-2 flex items-center gap-2 rounded-md border border-line-subtle p-2.5"
				data-testid="workspace-owner"
			>
				<AccountIdentity account={data.owner} />
				<span class="ml-auto shrink-0 text-xs text-muted-foreground">Administrator</span>
			</div>
		{/if}
	{/snippet}
	{#snippet content()}
		<DroppedSubmission {dropped} />

		{#if notice}
			<Alert.Root variant="destructive">
				<TriangleAlert aria-hidden="true" />
				<Alert.Title>{notice.title}</Alert.Title>
				<Alert.Description>{notice.body}</Alert.Description>
				{#if failure?.kind === "signed_out"}
					<Alert.Action>
						<Button href="/sign-in?return=/create-workspace" variant="secondary" size="sm">Sign in</Button>
					</Alert.Action>
				{/if}
			</Alert.Root>
		{/if}

		<div class="grid">
			<form
				id="create-workspace-form"
				data-auth-long
				inert={busy}
				class:invisible={busy}
				method="POST"
				use:enhance
				class="col-start-1 row-start-1 flex flex-col gap-1"
			>
				<Form.Field {form} name="name">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Workspace name</Form.Label>
							<Input
								{...props}
								variant="access"
								disabled={busy}
								autocomplete="organization"
								oninput={deriveSlug}
								bind:value={$formData.name}
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>

				<Form.Field {form} name="slug">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Address</Form.Label>
							<div class="flex flex-col gap-1 sm:flex-row sm:items-center sm:gap-0.5">
								<span
									class="font-mono text-md break-all text-muted-foreground sm:whitespace-nowrap"
								>
									{auth.host}/
								</span>
								<Input
									{...props}
									variant="access"
									disabled={busy}
									autocapitalize="none"
									spellcheck="false"
									aria-invalid={taken ? "true" : undefined}
									oninput={claimSlug}
									bind:value={$formData.slug}
								/>
							</div>
						{/snippet}
					</Form.Control>
					{#if taken}
						<Form.FieldErrors message={taken.slug + " is taken on this instance."} />
						{@render suggestions(taken.suggestions, pickSuggestion)}
					{:else}
						<Form.Description class="h-7">Used in links and mentions.</Form.Description>
						<Form.FieldErrors />
					{/if}
				</Form.Field>

				<span class="mb-3 h-px bg-line-subtle" aria-hidden="true"></span>

				<div class="flex flex-wrap gap-3">
					<div class="min-w-[150px] flex-[1_1_180px]">
						<Form.Field {form} name="teamName">
							<Form.Control>
								{#snippet children({ props })}
									<Form.Label>First team</Form.Label>
									<Input
										{...props}
										variant="access"
										disabled={busy}
										oninput={deriveTeamKey}
										bind:value={$formData.teamName}
									/>
								{/snippet}
							</Form.Control>
							<Form.FieldErrors />
						</Form.Field>
					</div>
					<div class="min-w-20 flex-[0_1_92px]">
						<Form.Field {form} name="teamKey">
							<Form.Control>
								{#snippet children({ props })}
									<Form.Label>Key</Form.Label>
									<Input
										{...props}
										maxlength={5}
										autocapitalize="characters"
										spellcheck="false"
										disabled={busy}
										aria-invalid={keyTaken ? "true" : undefined}
										variant="key"
										class="h-(--access-height)"
										oninput={claimKey}
										bind:value={$formData.teamKey}
									/>
								{/snippet}
							</Form.Control>
							<Form.FieldErrors />
						</Form.Field>
					</div>
				</div>

				<div class="h-15 overflow-y-auto">
					{#if keyTaken && failure?.kind === "team_key_taken"}
						<p class="flex items-center gap-1.5 text-sm text-destructive" role="alert">
							<CircleAlert class="size-icon-row shrink-0" aria-hidden="true" />
							{failure.key} is already used in this workspace.
						</p>
						{@render suggestions(failure.suggestions, pickKey)}
					{:else}
						<SupportingText>
							The key is permanent. Issue IDs start at <span class="font-mono text-ink-600">{$formData.teamKey || "MOB"}-1</span>.
							You can add more teams later.
						</SupportingText>
					{/if}
				</div>
			</form>
			{#if busy}
				<div class="col-start-1 row-start-1 my-auto flex flex-col gap-2.5" aria-live="polite">
					<Progress indeterminate aria-label="Creating workspace" />
					<StepList {steps} />
				</div>
			{/if}
		</div>

		<Button type="submit" form="create-workspace-form" size="access" class="w-full" loading={busy}>
			{busy ? "Creating workspace" : "Create workspace"}
		</Button>
	{/snippet}
	{#snippet footer()}
		<SupportingText align="center">{footerText}</SupportingText>
	{/snippet}
</SignInPanel>
