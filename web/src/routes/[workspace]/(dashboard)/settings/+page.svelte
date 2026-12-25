<script lang="ts">
	import { untrack } from "svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import Retry from "#lib/components/norn/retry.svelte";
	import SearchSelect from "#lib/components/norn/search-select.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { enhance as changeEnhance } from "$app/forms";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { settingsControlsReady } from "#lib/settings/controls.svelte.js";
	import DirectoryBack from "#lib/settings/directory-back.svelte";
	import DirectoryGroup from "#lib/settings/directory-group.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import { generalSections, settingsDetailHref } from "#lib/settings/navigation.js";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as AlertDialog from "#lib/components/ui/alert-dialog/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import WorkspaceMark from "#lib/components/norn/workspace-mark.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import { Progress } from "#lib/components/ui/progress/index.js";
	import { withSlot } from "#lib/account/accounts.js";
	import { unknownLine } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SaveBar from "#lib/settings/save-bar.svelte";
	import SettingRow from "#lib/settings/setting-row.svelte";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { showSuccess } from "#lib/toast/toasts.js";
	import {
		logoAccept,
		logoFailureMessage,
		logoSource,
		removeLogo,
		unfitLogo,
		uploadLogo,
		type LogoActivity,
		type LogoOutcome,
	} from "#lib/workspace/logo.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import {
		workspaceSettingsFields,
		workspaceSettingsSchema,
		workspaceSettingsValues,
		workspaceSlugPattern,
	} from "#lib/workspace/settings-schema.js";
	import {
		purgeDate,
		redirectEnds,
		saveBarOf,
		settingsFor,
		slugRedirectDays,
		timezoneLabel,
		timezones,
		weekDays,
		type WeekDay,
		type Workspace,
		type WorkspaceSettings,
	} from "#lib/workspace/settings.js";
	import {
		headroomLabel,
		headroomToneClass,
		measuredLabel,
		storageToneOf,
		storedLabel,
	} from "#lib/workspace/storage.js";
	import { workspaceSettingsPreviewStates } from "./preview";
	import type { PageProps, SubmitFunction } from "./$types";

	const formId = "workspace-settings-form";
	const ready = settingsControlsReady();

	let { data, form: submitted }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? workspaceSettingsPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let confirmation = $state("");
	const pending = new Pending();
	let confirmingDelete = $state(false);
	let confirmingLogo = $state(false);
	let logo = $state<LogoActivity>({ kind: "idle" });
	let chosenLogo = $state<string | null>(null);
	let saveFailure = $state<string | null>(null);
	let deleteFailure = $state<string | null>(null);
	let restoreFailure = $state<string | null>(null);
	let logoInput = $state<HTMLInputElement | null>(null);

	function invalidSection(fields: typeof data.form.errors) {
		if (fields.name || fields.slug) return "identity";
		if (fields.timezone || fields.weekStartsOn || fields.defaultTeamId) return "defaults";
		if (fields.agentInstructions) return "instructions";

		return null;
	}

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		id: formId,
		validators: zod4Client(workspaceSettingsSchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: () => {
			saveFailure = null;
		},
		onUpdated: async ({ form: updated }) => {
			const invalid = invalidSection(updated.errors);
			if (invalid && invalid !== page.url.searchParams.get("section")) {
				await goto(settingsDetailHref(page.url, invalid), { replace: true });
				return;
			}

			const outcome = updated.message;

			if (!outcome) return;

			if (outcome.kind !== "saved") {
				if (outcome.kind === "unavailable") saveFailure = unknownLine;
				else keep(outcome);

				void refresh();

				return;
			}

			const renamed = outcome.workspace.name !== workspace.name;

			keep(settingsFor(outcome.workspace));
			showSuccess(renamed ? `Saved. Renamed to ${outcome.workspace.name}` : "Saved.");

			if (outcome.renamedFrom) {
				const address = `${workspacePath(outcome.workspace.slug, "/settings")}${page.url.search}`;

				await goto(withSlot(address, data.member.slot), { replace: true, invalidate: shared });
			} else {
				void refresh();
			}
		},
		onError: () => {
			saveFailure = unknownLine;
		},
	});
	const { form: formData, enhance, submitting, message, errors, tainted, isTainted, reset } = form;

	const shared = $derived([keys.workspaceScope(data.workspace.id), keys.signedIn()]);

	// svelte-ignore state_referenced_locally
	let held = $state.raw<{ over: WorkspaceSettings; settings: WorkspaceSettings } | null>(
		submitted?.settings || $message
			? { over: data.settings, settings: submitted?.settings ?? $message! }
			: null
	);

	const settings = $derived<WorkspaceSettings>(
		preview?.settings ?? (held?.over === data.settings ? held.settings : data.settings)
	);
	const workspace = $derived("workspace" in settings ? settings.workspace : data.workspace);
	const scheduled = $derived(settings.kind === "pending_deletion" ? settings : null);
	const refused = $derived(saveFailure ?? (settings.kind === "unavailable" ? unknownLine : null));

	function keep(next: WorkspaceSettings) {
		held = { over: data.settings, settings: next };
	}

	async function refresh() {
		await Promise.all(shared.map((key) => invalidate(key)));
	}

	$effect(() => {
		if (preview) return;

		const loaded = workspaceSettingsValues(workspace);

		untrack(() => {
			const touched = isTainted()
				? Object.fromEntries(
						workspaceSettingsFields
							.filter((field) => isTainted(field))
							.map((field) => [field, $formData[field]])
					)
				: {};

			formData.set({ ...loaded, ...touched }, { taint: false });
		});
	});

	const roster = $derived(preview?.teams ?? data.teams);
	const teams = $derived(roster ?? []);
	const storage = $derived(preview?.storage ?? data.storage);
	const storageTone = $derived(storageToneOf(storage));
	const headroomClass = $derived(
		`text-sm leading-normal text-pretty ${headroomToneClass[storageTone]}`
	);
	const zones = timezones().map((value) => ({ value, label: timezoneLabel(value) }));
	const weekStart = $derived(weekDays.find((day) => day.value === $formData.weekStartsOn)?.label);
	const zone = $derived(timezoneLabel($formData.timezone.split("/").at(-1) ?? ""));

	const role = $derived(
		preview?.role ?? data.members.find((member) => member.accountId === data.member.id)?.role
	);
	const administrator = $derived(role === "admin");
	const locked = $derived(!administrator || scheduled !== null || settings.kind === "forbidden");
	const section = $derived.by(() => {
		const selected = page.url.searchParams.get("section");
		if (selected === "lifecycle" && !locked) return selected;
		if (generalSections.some((group) => group.id === selected)) return selected;
		if (preview?.draft || preview?.logo || preview?.slugError) return "identity";

		return submitted?.form ? invalidSection(submitted.form.errors) : null;
	});
	const storageValue = $derived(
		storage.kind === "metered" ? `${storage.percent}% used` : storage.kind === "unlimited" ? storedLabel(storage) : "Unavailable"
	);
	const workspaceLink = (path: string) => withSlot(workspacePath(workspace.slug, path), data.member.slot);

	$effect(() => {
		if (preview?.confirmingDelete) confirmingDelete = true;
		if (preview?.logo) logo = preview.logo;
		if (preview?.settings.kind === "saved") showSuccess(`Saved. Renamed to ${preview.settings.workspace.name}`);
	});

	const busy = $derived($submitting || pending.any || preview?.saving === true);
	const dirty = $derived(isTainted($tainted) || preview?.draft !== undefined);
	const bar = $derived(
		saveBarOf(dirty && !locked, $submitting || preview?.saving === true, ($errors.slug?.length ?? 0) > 0)
	);

	const savedSlug = $derived(workspace.slug);
	const draftSlug = $derived($formData.slug.trim().toLowerCase());
	const movingAddress = $derived(
		draftSlug !== savedSlug &&
			draftSlug.length > 1 &&
			workspaceSlugPattern.test(draftSlug) &&
			($errors.slug?.length ?? 0) === 0
	);
	const host = $derived(page.url.host);
	const exampleKey = $derived(teams[0]?.key);
	const logoUrl = $derived.by(() => {
		if (preview?.logoUrl) return preview.logoUrl;
		if (logo.kind === "removing") return undefined;

		return chosenLogo ?? logoSource(workspace.logoUrl, data.member.slot);
	});
	const logoBusy = $derived(logo.kind === "uploading" || logo.kind === "removing");
	const confirmed = $derived(confirmation.trim().toLowerCase() === savedSlug);

	function changing(
		action: "delete" | "restore",
		said: () => string,
		failed: (line: string | null) => void
	): SubmitFunction {
		return ({ cancel }) => {
			if (pending.busy(action)) return cancel();

			failed(null);

			let settle = () => {};
			const answered = new Promise<void>((resolve) => (settle = resolve));

			void pending.once(action, () => answered);

			return async ({ result }) => {
				try {
					if (result.type === "success" && result.data && "settings" in result.data) {
						keep(result.data.settings);
						confirmingDelete = false;
						confirmation = "";
						discard();
						showSuccess(said());
						void refresh();

						return;
					}

					const forbidden = result.type === "failure" && result.status === 403;

					failed(forbidden ? "Only administrators can do this." : unknownLine);
					void refresh();
				} finally {
					settle();
				}
			};
		};
	}

	const deleteWorkspace = changing(
		"delete",
		() => `${workspace.name} is scheduled for deletion.`,
		(line) => (deleteFailure = line)
	);
	const restoreWorkspace = changing(
		"restore",
		() => `${workspace.name} is back.`,
		(line) => (restoreFailure = line)
	);

	function discard() {
		saveFailure = null;
		reset({ newState: workspaceSettingsValues(workspace) });
	}

	async function changeLogo(
		kind: "uploading" | "removing",
		run: () => Promise<LogoOutcome>
	): Promise<LogoOutcome> {
		logo = { kind };

		const outcome = await run();

		logo = { kind: "idle" };

		if (outcome.kind !== "failed") {
			keep(settingsFor(outcome.workspace));
			void refresh();
		}

		return outcome;
	}

	async function replaceLogo(event: Event & { currentTarget: HTMLInputElement }) {
		const file = event.currentTarget.files?.[0];
		event.currentTarget.value = "";

		if (!file) return;

		const failure = unfitLogo(file);

		if (failure) {
			logo = { kind: "failed", failure };

			return;
		}

		const shown = URL.createObjectURL(file);
		chosenLogo = shown;

		try {
			const outcome = await changeLogo("uploading", () => uploadLogo(workspace.id, file));

			if (outcome.kind === "failed") logo = outcome;
		} finally {
			chosenLogo = null;
			URL.revokeObjectURL(shown);
		}
	}

	async function clearLogo(): Promise<string | null> {
		const outcome = await changeLogo("removing", () => removeLogo(workspace.id));

		if (outcome.kind === "failed") return logoFailureMessage(outcome.failure);

		showSuccess("The logo was removed.");

		return null;
	}
</script>

<svelte:head><title>General · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="General"
	description="Workspace identity and defaults"
>
	{#snippet saveBar()}
		<SaveBar {bar} {formId} failure={refused} ondiscard={discard} />
	{/snippet}

	{#if scheduled}
		<Alert.Root variant="destructive">
			<TriangleAlert aria-hidden="true" />
			<Alert.Title>This workspace is scheduled for deletion</Alert.Title>
			<Alert.Description>
				Everything in {workspace.name} is removed permanently on {purgeDate(scheduled.purgeAfter, workspace.timezone)}.
				Until then an administrator can bring it back, and nobody can change anything in it.
			</Alert.Description>
			{#if administrator}
				<Alert.Action>
					<form method="POST" action="?/restore" use:changeEnhance={restoreWorkspace}>
						<input type="hidden" name="workspaceId" value={workspace.id} />
						<Button type="submit" variant="secondary" size="sm" loading={pending.busy("restore")}>
							{pending.busy("restore") ? "Restoring" : "Restore this workspace"}
						</Button>
						<ControlFailure line={restoreFailure} />
					</form>
				</Alert.Action>
			{/if}
		</Alert.Root>
	{/if}

	{#if !administrator || settings.kind === "forbidden"}
		<Alert.Root variant="muted">
			<div class="col-span-full flex flex-col gap-0.5">
				<Eyebrow>No access · admin only</Eyebrow>
				<Alert.Title>Only administrators change these settings</Alert.Title>
				<Alert.Description>
					You can see how {workspace.name} is set up. Ask an administrator of {workspace.name} to change it.
				</Alert.Description>
			</div>
		</Alert.Root>
	{/if}

	{#if section}
		<DirectoryBack label="General" href={settingsDetailHref(page.url)} />
	{:else}
		<Button variant="row" size="identity" href={settingsDetailHref(page.url, "identity")}>
			<WorkspaceMark name={$formData.name.trim() || workspace.name} {logoUrl} class="size-11 text-xl" />
			<span class="flex min-w-0 flex-1 flex-col gap-0.5">
				<span class="truncate text-[18px] leading-5.5 font-semibold tracking-snug">{$formData.name.trim() || workspace.name}</span>
				<Metadata size="label" class="truncate">/{draftSlug || savedSlug}</Metadata>
			</span>
			<Metadata size="label" class="flex items-center gap-2">
				<Chisel name={locked ? "permissions" : "edit"} aria-hidden="true" />
				<span class="max-sm:sr-only">{locked ? "View identity" : "Edit identity"}</span>
			</Metadata>
		</Button>

		<DirectoryGroup title="Workspace settings">
			<DirectoryRow
				title="Time & defaults"
				description="Timezone, week start and default team."
				value={`${zone} · ${weekStart}`}
				glyph="schedule"
				href={settingsDetailHref(page.url, "defaults")}
			/>
			<DirectoryRow
				title="Agent instructions"
				description="Saved guidance for workspace agents."
				value={$formData.agentInstructions.trim() ? "Configured" : "Empty"}
				glyph="agents"
				href={settingsDetailHref(page.url, "instructions")}
			/>
			<DirectoryRow
				title="Storage"
				description="Attachments and imported files."
				value={storageValue}
				glyph="archive"
				href={settingsDetailHref(page.url, "storage")}
			/>
		</DirectoryGroup>

		<DirectoryGroup title="People and access">
			<DirectoryRow title="Members" glyph="group" value={data.members.length} href={workspaceLink("/settings/members")} />
			<DirectoryRow title="Teams" glyph="teams" value={roster ? teams.length : "Unavailable"} href={workspaceLink("/settings/teams")} />
		</DirectoryGroup>

		{#if !locked}
			<DirectoryGroup title="Workspace lifecycle">
				<DirectoryRow
					title="Delete workspace"
					description="Review what happens before scheduling permanent removal."
					glyph="delete"
					href={settingsDetailHref(page.url, "lifecycle")}
				/>
			</DirectoryGroup>
		{/if}
	{/if}

	<form
		id={formId}
		method="POST"
		action="?/save"
		use:enhance
		class="contents"
		aria-label="Workspace settings"
	>
		<input type="hidden" name="workspaceId" value={workspace.id} />
		<input type="hidden" name="previousSlug" value={savedSlug} />
		<input type="hidden" name="timezone" value={$formData.timezone} />
		<input type="hidden" name="weekStartsOn" value={$formData.weekStartsOn} />
		<input type="hidden" name="defaultTeamId" value={$formData.defaultTeamId} />

		<section hidden={section !== "identity"} aria-labelledby="workspace-section">
			<Heading id="workspace-section">Workspace identity</Heading>
			<div class="directory-editor">
				<div class="flex flex-wrap items-center gap-3">
					<WorkspaceMark name={$formData.name.trim() || workspace.name} {logoUrl} class="size-11 text-xl" />
					<div class="flex min-w-0 flex-1 flex-col gap-1.5">
						<ActionGroup>
							<input
								bind:this={logoInput}
								type="file"
								accept={logoAccept}
								class="sr-only"
								tabindex="-1"
								aria-hidden="true"
								onchange={replaceLogo}
							/>
							<Button
								variant="secondary"
								size="sm"
								loading={logo.kind === "uploading"}
								disabled={locked || logoBusy}
								onclick={() => logoInput?.click()}
							>
								{logo.kind === "uploading" ? "Uploading" : "Upload"}
							</Button>
							<Button
								variant="ghost"
								size="sm"
								loading={logo.kind === "removing"}
								disabled={locked || logoBusy || !workspace.logoUrl}
								onclick={() => (confirmingLogo = true)}
							>
								{logo.kind === "removing" ? "Removing" : "Remove"}
							</Button>
						</ActionGroup>
						<SupportingText>PNG, JPEG or WebP, at least 128px square.</SupportingText>
						{#if logo.kind === "failed"}
							<p class="text-sm text-destructive" role="alert">{logoFailureMessage(logo.failure)}</p>
						{/if}
					</div>
				</div>

				<Form.Field {form} name="name">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Name</Form.Label>
							<Input
								{...props}
								autocomplete="organization"
								disabled={busy || locked}
								bind:value={$formData.name}
							/>
						{/snippet}
					</Form.Control>
					<Form.Description>Shown in the sidebar and on invitations.</Form.Description>
					<Form.FieldErrors />
				</Form.Field>

				<Form.Field {form} name="slug">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Identifier</Form.Label>
							<div class="flex min-w-0 items-center gap-2">
								<span class="max-w-[45%] truncate font-mono text-sm text-muted-foreground">{host}/</span>
								<Input
									{...props}
									variant="code" class="min-w-0 flex-1"
									autocapitalize="none"
									autocomplete="off"
									spellcheck="false"
									disabled={busy || locked}
									bind:value={$formData.slug}
								/>
							</div>
						{/snippet}
					</Form.Control>
					<Form.Description>
						Use lowercase letters, numbers and dashes in your workspace address.
					</Form.Description>
					<Form.FieldErrors lines={2} />
				</Form.Field>

				{#if movingAddress}
					<Alert.Root variant="warning">
						<TriangleAlert aria-hidden="true" />
						<Alert.Title>Old links keep working for {slugRedirectDays} days</Alert.Title>
						<Alert.Description>
							{host}/{savedSlug} redirects until {redirectEnds(data.now, workspace.timezone)}, then stops.
							{#if exampleKey}Issue ids like {exampleKey}-241 do not change.{:else}Issue ids do not change.{/if}
						</Alert.Description>
					</Alert.Root>
				{/if}
			</div>
		</section>

		<section hidden={section !== "defaults"} aria-labelledby="time-section">
			<Heading id="time-section">Time & defaults</Heading>

			<RowGroup class="mt-4">
				<SettingRow
					{form}
					name="timezone"
					label="Timezone"
					hint="Cycle boundaries, due dates and digests follow it."
				>
					{#snippet control(props)}
						<SearchSelect
							{...props}
							options={zones}
							label={timezoneLabel($formData.timezone)}
							placeholder="Search timezones"
							empty="No timezone matches."
							disabled={busy || locked}
							onpick={(value) => ($formData.timezone = value)}
						/>
					{/snippet}
				</SettingRow>

				<SettingRow {form} name="weekStartsOn" label="Week starts on">
					{#snippet control(props)}
						<Select.Root
							type="single"
							value={$formData.weekStartsOn}
							disabled={busy || locked}
							onValueChange={(value) => ($formData.weekStartsOn = value as WeekDay)}
						>
							<Select.Trigger {...props}>
								{weekDays.find((day) => day.value === $formData.weekStartsOn)?.label}
							</Select.Trigger>
							<Select.Content>
								{#each weekDays as day (day.value)}
									<Select.Item value={day.value} label={day.label}>{day.label}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					{/snippet}
				</SettingRow>

				<SettingRow
					{form}
					name="defaultTeamId"
					label="Default team for new members"
					hint={roster?.length === 0 ? "This workspace has no teams yet." : undefined}
				>
					{#snippet control(props)}
						<Select.Root
							type="single"
							value={$formData.defaultTeamId}
							disabled={busy || locked || teams.length === 0}
							onValueChange={(value) => ($formData.defaultTeamId = value)}
						>
							<Select.Trigger {...props}>
								{teams.find((team) => team.id === $formData.defaultTeamId)?.name ?? "No default team"}
							</Select.Trigger>
							<Select.Content>
								{#each teams as team (team.id)}
									<Select.Item value={team.id} label={team.name}>
										<TeamKey key={team.key} />
										{team.name}
									</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					{/snippet}
				</SettingRow>
			</RowGroup>

			{#if !roster}
				<div class="mt-4">
					<LoadFailure resource="the teams" retry source={keys.teams(workspace.id)} />
				</div>
			{/if}
		</section>

		<section hidden={section !== "instructions"} aria-labelledby="agents-section">
			<Heading id="agents-section">Agent instructions</Heading>
			<div class="directory-editor">

				<Form.Field {form} name="agentInstructions">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Instructions for agents in this workspace</Form.Label>
							<Textarea
								{...props}
								readonly={!ready()}
								rows={10}
								bind:value={$formData.agentInstructions}
								disabled={busy || locked}
							/>
						{/snippet}
					</Form.Control>
					<Form.Description>
						Written the way an AGENTS.md file is. Saved for now and nothing else: no agent reads
						them yet. When they are put to work, a project's and an agent's own instructions will
						be added to these rather than replace them.
					</Form.Description>
					<Form.FieldErrors />
				</Form.Field>
			</div>
		</section>
	</form>

	{#if section === "storage"}
		<section class="flex flex-col gap-4" aria-labelledby="storage-section">
			<Heading id="storage-section">Storage</Heading>

			<div class="flex flex-col gap-2 rounded-md border border-line-default px-3 py-2.5">
				<SupportingText>
					Files attached to issues in {workspace.name} and files brought in by an import count towards
					this. Norn refuses an upload once there is no room left, so it is worth knowing before you
					reach it.
				</SupportingText>

				{#if storage.kind === "unavailable"}
					<SupportingText>
						Norn could not read how much this workspace is storing.
					</SupportingText>
					<div><Retry /></div>
				{:else}
					<div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
						<span class="text-md text-ink-900">{storedLabel(storage)}</span>
						{#if storage.kind === "metered"}
							<Metadata size="label" format="number">{storage.percent}% used</Metadata>
						{/if}
					</div>

					{#if storage.kind === "metered"}
						<Progress value={storage.percent} tone={storageTone} aria-label="Storage used in this workspace" />
					{/if}

					<p class={headroomClass}>{headroomLabel(storage)}</p>

					<SupportingText>
						{measuredLabel(storage, workspace.timezone)}
					</SupportingText>
				{/if}
			</div>
		</section>

	{:else if section === "lifecycle" && !locked}
		<section class="flex flex-col gap-4" aria-labelledby="delete-section">
			<Heading id="delete-section" size="label" tone="danger">Delete workspace</Heading>

			<div class="flex flex-col items-start gap-3 rounded-md border border-line-strong p-3.5">
				<div class="flex flex-col gap-1">
					<Heading as="h3" size="label">
						Delete {workspace.name} and everything in it
					</Heading>
					<SupportingText>
						Deleting locks {workspace.name} straight away and schedules it for permanent removal. An
						administrator can restore it until that date passes. After that it and everything in it
						are gone for good.
					</SupportingText>
				</div>
				<Button variant="destructive" size="sm" onclick={() => (confirmingDelete = true)}>
					Delete workspace
				</Button>
			</div>
		</section>
	{/if}
</SettingsPage>

<ConfirmDialog
	bind:open={confirmingLogo}
	title="Remove the logo?"
	description="{workspace.name} goes back to showing its initial everywhere. To bring the logo back, upload the file again."
	action="Remove logo"
	onconfirm={clearLogo}
/>

<AlertDialog.Root
	open={confirmingDelete}
	onOpenChange={(open) => {
		if (!open && !pending.busy("delete")) {
			confirmingDelete = false;
			confirmation = "";
			deleteFailure = null;
		}
	}}
>
	<AlertDialog.Content size="sm">
		<form method="POST" action="?/delete" use:changeEnhance={deleteWorkspace} class="flex flex-col gap-4">
			<input type="hidden" name="workspaceId" value={workspace.id} />

			<AlertDialog.Header>
				<Eyebrow tone="danger">Locks immediately</Eyebrow>
				<AlertDialog.Title>Delete {workspace.name}</AlertDialog.Title>
				<AlertDialog.Description>
					{#if roster}{teams.length} {teams.length === 1 ? "team" : "teams"} and{/if}
					{data.members.length}
					{data.members.length === 1 ? "member" : "members"} lose access immediately. An administrator
					can restore it until it is removed for good.
				</AlertDialog.Description>
			</AlertDialog.Header>

			{#if dirty}
				<p class="text-sm leading-normal text-warning text-pretty" role="note">
					Unsaved changes on this page are discarded.
				</p>
			{/if}

			<div class="flex flex-col gap-1.5">
				<label for="delete-confirmation" class="text-sm leading-normal text-muted-foreground">
					Type the identifier <span class="font-mono text-ink-900">{savedSlug}</span> to confirm.
				</label>
				<Input
					id="delete-confirmation"
					variant="code"
					placeholder={savedSlug}
					autocapitalize="none"
					autocomplete="off"
					spellcheck="false"
					disabled={pending.busy("delete")}
					bind:value={confirmation}
				/>
			</div>

			{#if deleteFailure}
				<Notice variant="destructive" title="That did not go through">{deleteFailure}</Notice>
			{/if}

			<AlertDialog.Footer>
				<AlertDialog.Cancel disabled={pending.busy("delete")}>Cancel</AlertDialog.Cancel>
				<Button type="submit" variant="destructive" loading={pending.busy("delete")} disabled={!confirmed}>
					{pending.busy("delete") ? "Deleting" : "Delete workspace"}
				</Button>
			</AlertDialog.Footer>
		</form>
	</AlertDialog.Content>
</AlertDialog.Root>
