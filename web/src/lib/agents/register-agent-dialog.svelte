<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import AgentScopePicker from "./agent-scope-picker.svelte";
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import {
		defaults,
		superForm,
		type Infer,
		type SuperValidated,
	} from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as RadioGroup from "#lib/components/ui/radio-group/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import type { ProjectSummary } from "#lib/projects/projects.js";
	import type { Team } from "#lib/team/teams.js";
	import { cn } from "#lib/utils.js";
	import AgentIcon from "./agent-icon.svelte";
	import AgentPermissionPicker from "./agent-permission-picker.svelte";
	import AgentTeamReach from "./agent-team-reach.svelte";
	import CredentialDialog from "./credential-dialog.svelte";
	import {
		agentIconLabels,
		agentIcons,
		agentScopes,
		beyondGrant,
		failureMessage,
		type Agent,
		type AgentFailure,
		type APIScope,
	} from "./agents";
	import { defaultAgentActionLimit, registerAgentSchema } from "./register-agent-schema";

	type RegisterForm = Infer<typeof registerAgentSchema>;
	type RegistrationOutcome = { kind: "issued"; agent: Agent; value: string } | AgentFailure;

	const formId = "register-agent-form";

	let {
		open,
		workspaceId,
		workspaceName,
		origin,
		teams,
		projects,
		mayOpenToWorkspace,
		grantable = null,
		initial,
		inline = false,
		closeHref,
		disabled = false,
		refusal,
		onclose,
		onissued,
		onregistered,
	}: {
		open: boolean;
		workspaceId: string;
		workspaceName: string;
		origin: string;
		teams: Team[];
		projects: ProjectSummary[];
		mayOpenToWorkspace: boolean;
		grantable?: APIScope[] | null;
		initial?: SuperValidated<RegisterForm, RegistrationOutcome>;
		inline?: boolean;
		closeHref?: string;
		disabled?: boolean;
		refusal?: AgentFailure;
		onclose: () => void;
		onissued: (agent: Agent, value: string) => void | Promise<void>;
		onregistered: () => void;
	} = $props();

	// svelte-ignore state_referenced_locally
	const form = superForm(initial ?? defaults(zod4(registerAgentSchema)), {
		id: formId,
		validators: zod4Client(registerAgentSchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: "never",
		onError: () => {
			message.set({ kind: "unavailable" });
		},
	});
	const { form: formData, enhance, submitting, message } = form;

	let wasOpen = $state(false);
	let deliveredAgentId = $state("");

	const busy = $derived(disabled || $submitting);
	const outcome = $derived<RegistrationOutcome | null>($message ?? null);
	const refused = $derived(
		outcome && outcome.kind !== "issued" ? outcome : (refusal ?? null)
	);
	const failure = $derived<AgentFailure | null>(
		refused?.kind === "scope_exceeds"
			? { kind: "scope_exceeds", scopes: beyondGrant($formData.scopes, grantable) }
			: refused
	);

	$effect(() => {
		if (!inline && open && !wasOpen) message.set(undefined);

		wasOpen = open;
	});

	function startOver() {
		form.reset({ keepMessage: false });
		formData.update(
			(entered) => ({
				...entered,
				name: "",
				icon: "bot",
				scopes: [],
				scope: "member",
				projectId: "",
				allTeams: true,
				teamIds: [],
				actionLimit: defaultAgentActionLimit,
			}),
			{ taint: false }
		);
	}

	$effect(() => {
		const issued = outcome?.kind === "issued" ? outcome : null;

		if (!issued || issued.agent.id === deliveredAgentId) return;

		deliveredAgentId = issued.agent.id;
		onregistered();
		if (inline) return;

		const pending = onissued(issued.agent, issued.value);
		message.set(undefined);
		startOver();
		onclose();
		void pending;
	});

	const offeredScopes = $derived(
		agentScopes.filter(
			(scope) =>
				(scope !== "workspace" || mayOpenToWorkspace) &&
				(scope !== "project" || projects.length > 0)
		)
	);

	function changeOpen(next: boolean) {
		if (!next && !busy) onclose();
	}
</script>

{#snippet icons()}
	{#each agentIcons as icon (icon)}
		<label
			for={`agent-icon-${icon}`}
			class={cn(
				"flex min-h-11 min-w-0 cursor-pointer items-center gap-1 rounded-md border border-line-default bg-card px-1.5 py-2 text-xs @min-[480px]:min-h-9 @min-[480px]:gap-1.5 @min-[480px]:px-2 text-muted-foreground motion-control hover:border-input hover:bg-accent",
				$formData.icon === icon && "border-primary bg-surface-selected text-foreground"
			)}
		>
			{#if inline}
				<Input
					id={`agent-icon-${icon}`}
					type="radio"
					name="icon"
					variant="choice"
					value={icon}
					checked={$formData.icon === icon}
					disabled={busy}
					onchange={() => ($formData.icon = icon)}
				/>
			{:else}
				<RadioGroup.Item id={`agent-icon-${icon}`} value={icon} />
			{/if}
			<AgentIcon {icon} class="size-4 shrink-0" />
			<span class="min-w-0 wrap-anywhere">{agentIconLabels[icon]}</span>
		</label>
	{/each}
{/snippet}

{#snippet registration()}
	{#if failure}
		<Notice variant="destructive" title="Agent not registered">
			{failureMessage(failure)}
		</Notice>
	{/if}

	<form method="POST" id={formId} use:enhance class="flex flex-col gap-5">
		<input type="hidden" name="workspaceId" value={workspaceId} />
		<input type="hidden" name="allTeams" value="false" />
		{#if !inline}
			{#if $formData.allTeams}
				<input type="hidden" name="allTeams" value="true" />
			{/if}
			{#each $formData.scopes as scope (scope)}
				<input type="hidden" name="scopes" value={scope} />
			{/each}
			{#each $formData.teamIds as teamId (teamId)}
				<input type="hidden" name="teamIds" value={teamId} />
			{/each}
			<input type="hidden" name="scope" value={$formData.scope} />
			{#if $formData.projectId}
				<input type="hidden" name="projectId" value={$formData.projectId} />
			{/if}
		{/if}

		<Form.Field {form} name="name">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>Name</Form.Label>
					<Input
						{...props}
						bind:value={$formData.name}
						disabled={busy}
						placeholder="triage-bot"
						autocomplete="off"
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>

		<Form.Fieldset {form} name="icon" class="@container">
			<Form.Legend>Icon</Form.Legend>
			{#if inline}
				<div class="grid grid-cols-1 gap-2 @min-[290px]:grid-cols-2 @min-[442px]:grid-cols-3">
					{@render icons()}
				</div>
			{:else}
				<RadioGroup.Root
					name="icon"
					aria-label="Icon"
					bind:value={$formData.icon}
					class="grid-cols-1 gap-2 @min-[290px]:grid-cols-2 @min-[442px]:grid-cols-3"
					disabled={busy}
				>
					{@render icons()}
				</RadioGroup.Root>
			{/if}
			<Form.FieldErrors />
		</Form.Fieldset>

		<AgentPermissionPicker {form} {grantable} {busy} {inline} />

		<AgentTeamReach {form} {teams} {busy} {inline} />

		<Form.Fieldset {form} name="scope">
			<Form.Legend>Who can assign issues</Form.Legend>
			<AgentScopePicker
				options={offeredScopes}
				bind:scope={$formData.scope}
				bind:projectId={$formData.projectId}
				disabled={busy}
				{inline}
			/>
			<Form.FieldErrors />
		</Form.Fieldset>

		{#if $formData.scope === "project"}
			<Form.Field {form} name="projectId">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Project</Form.Label>
						<NativeSelect.Root
							{...props}
							name={inline ? "projectId" : undefined}
							bind:value={$formData.projectId}
							disabled={busy}
							class="max-w-sm"
						>
							<NativeSelect.Option value="">Choose a project</NativeSelect.Option>
							{#each projects as project (project.id)}
								<NativeSelect.Option value={project.id}>{project.name}</NativeSelect.Option>
							{/each}
						</NativeSelect.Root>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
		{/if}

		<Form.Field {form} name="actionLimit">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>Actions a minute</Form.Label>
					<Input
						{...props}
						type="number"
						min="1"
						max="6000"
						disabled={busy}
						bind:value={$formData.actionLimit}
					/>
					<Form.Description>Changes only. Reads are not limited.</Form.Description>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>

		{#if inline}
			<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
				<Button href={closeHref} variant="ghost" disabled={busy} onclick={onclose}>Cancel</Button>
				<Form.Button loading={$submitting} disabled={busy}>
					{$submitting ? "Registering…" : "Register agent"}
				</Form.Button>
			</div>
		{:else}
			<Dialog.Footer>
				<Button variant="ghost" disabled={busy} onclick={onclose}>Cancel</Button>
				<Form.Button loading={$submitting} disabled={busy}>
					{$submitting ? "Registering…" : "Register agent"}
				</Form.Button>
			</Dialog.Footer>
		{/if}
	</form>
{/snippet}

{#if inline && outcome?.kind === "issued"}
	<CredentialDialog
		open
		agent={outcome.agent}
		value={outcome.value}
		{origin}
		{workspaceName}
		inline
		doneHref={closeHref}
		onclose={() => message.set(undefined)}
	/>
{:else if inline}
	<section class="floating-panel flex flex-col gap-6 p-4 sm:p-6" aria-labelledby="register-agent-title">
		<header class="flex flex-col gap-1.5">
			<Heading id="register-agent-title">
				Register an agent
			</Heading>
			<SupportingText>
				It will act as you. Give it only the authority it needs within this workspace.
			</SupportingText>
		</header>
		{@render registration()}
	</section>
{:else}
	<Dialog.Root {open} onOpenChange={changeOpen}>
		<Dialog.Content
			variant="scrollable"
			class="sm:max-w-168"
			showCloseButton={!busy}
			onEscapeKeydown={(event) => busy && event.preventDefault()}
			onInteractOutside={(event) => busy && event.preventDefault()}
		>
			<Dialog.Header>
				<Dialog.Title>Register an agent</Dialog.Title>
				<Dialog.Description>
					It will act as you. Give it only the authority it needs within this workspace.
				</Dialog.Description>
			</Dialog.Header>
			{@render registration()}
		</Dialog.Content>
	</Dialog.Root>
{/if}
