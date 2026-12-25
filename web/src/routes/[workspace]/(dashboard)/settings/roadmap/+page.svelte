<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import { tick, untrack } from "svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import MapIcon from "@lucide/svelte/icons/map";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { Turns } from "#lib/api/turns.js";
	import { deploymentPreview } from "#lib/auth/preview.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { Switch } from "#lib/components/ui/switch/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import SaveBar from "#lib/settings/save-bar.svelte";
	import SettingRow from "#lib/settings/setting-row.svelte";
	import SettingsSectionHeader from "#lib/settings/settings-section-header.svelte";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { showSuccess } from "#lib/toast/toasts.js";
	import { saveBarOf } from "#lib/workspace/settings.js";
	import RoadmapEntryEditor from "#lib/roadmap/roadmap-entry-editor.svelte";
	import RoadmapEntryList from "#lib/roadmap/roadmap-entry-list.svelte";
	import RoadmapPresetChooser from "#lib/roadmap/roadmap-preset-chooser.svelte";
	import RoadmapPublicationHeader from "#lib/roadmap/roadmap-publication-header.svelte";
	import RoadmapRemoveEntryDialog from "#lib/roadmap/roadmap-remove-entry-dialog.svelte";
	import RoadmapReviewDialog from "#lib/roadmap/roadmap-review-dialog.svelte";
	import RoadmapSourcePicker from "#lib/roadmap/roadmap-source-picker.svelte";
	import RoadmapUnpublishDialog from "#lib/roadmap/roadmap-unpublish-dialog.svelte";
	import {
		answerOf,
		changeFailureLine,
		failureMessage,
		freezeReview,
		intendedPreset,
		latestRoadmap,
		newEntryContent,
		presetConflicts,
		presetKinds,
		presetOf,
		presetVisibility,
		publicationOf,
		publishFailureDialog,
		roadmapSettingsFields,
		roadmapSettingsPath,
		selectedSources,
		settingsDraftAfter,
		settingsInputOf,
		visibilityLabels,
		type ChosenPreset,
		type EntryEditor,
		type EntrySource,
		type FrozenReview,
		type ReviewDialog,
		type Roadmap,
		type RoadmapActivity,
		type RoadmapAnswer,
		type RoadmapEntry,
		type RoadmapFailure,
		type RoadmapPreset,
		type RoadmapSettingsView,
		type SettledRoadmap,
		type VisibilityField,
	} from "#lib/roadmap/admin.js";
	import { roadmapSettingsSchema, type RoadmapSettingsInput } from "#lib/roadmap/roadmap-settings-schema.js";
	import DroppedSubmission, { Dropped } from "#lib/auth/dropped-submission.svelte";
	import { roadmapSettingsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const formId = "roadmap-settings-form";

	const visibilityHints: Record<VisibilityField, string> = {
		issueLists: "List the issues you selected under each project.",
		projectDescriptions: "Show projects' public descriptions. Each entry can still hide its own.",
		issueDescriptions: "Show issues' public descriptions. Each entry can still hide its own.",
		status: "Show each entry's public status.",
		timeline: "Show the dates you set on each entry.",
		progress: "Show progress on projects that have it turned on.",
	};

	const visibilityOrder: VisibilityField[] = [
		"issueLists",
		"projectDescriptions",
		"issueDescriptions",
		"status",
		"timeline",
		"progress",
	];

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? roadmapSettingsPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const turns = new Turns();
	const pending = new Pending();

	let settled = $state.raw<SettledRoadmap | null>(null);
	let choosing = $state<ChosenPreset | undefined>();
	let presetFailure = $state.raw<RoadmapFailure | null>(null);
	let rowFailures = $state.raw<Record<string, string>>({});
	let chosen = $state<ChosenPreset | undefined>();
	let editorVersion = $state(0);

	let editor = $derived<EntryEditor>(preview?.editor ?? { kind: "closed" });
	let removalId = $derived(preview?.confirm?.kind === "remove" ? preview.confirm.entryId : undefined);
	let confirmingUnpublish = $derived(preview?.confirm?.kind === "unpublish");
	let titleInput = $state<HTMLElement | null>(null);
	let baseline: RoadmapSettingsInput | undefined;

	const view = $derived<RoadmapSettingsView>(preview?.view ?? data.view);
	const read = $derived(view.kind === "ready" ? view.roadmap : undefined);
	const roadmap = $derived(read && latestRoadmap(read, settled));
	const projects = $derived(view.kind === "ready" ? view.projects : null);
	let review = $derived.by<ReviewDialog>(() => preview?.review ?? untrack(linkedReview));
	const activity = $derived<RoadmapActivity>(preview?.activity ?? { kind: "idle" });
	const selfHosted = $derived(deploymentPreview(page.url)?.selfHosted ?? data.selfHosted);
	const timezone = $derived(page.data.session?.account?.timezone ?? "UTC");
	const workspace = $derived(data.workspace);

	const publication = $derived(roadmap ? publicationOf(roadmap) : undefined);
	const preset = $derived<RoadmapPreset>(roadmap ? presetOf(roadmap) : "unstarted");
	const intended = $derived(roadmap ? intendedPreset(roadmap, chosen) : undefined);
	const conflicts = $derived(roadmap && intended ? presetConflicts(roadmap, intended) : []);
	const kinds = $derived(presetKinds(intended ?? preset));
	const selected = $derived(roadmap ? selectedSources(roadmap) : new Set<string>());
	const removal = $derived(roadmap?.entries.find((entry) => entry.id === removalId));

	const dropped = new Dropped();

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		id: formId,
		validators: zod4Client(roadmapSettingsSchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: "never",
		...dropped.events,
		onUpdated: ({ form: updated }) => {
			const outcome = updated.message;

			if (outcome?.kind === "saved") {
				baseline = updated.data;
				reset({ data: updated.data });
				take(outcome.roadmap);
				showSuccess("Saved");

				return;
			}

			if (outcome?.kind === "failed" && outcome.failure.kind === "stale") void invalidate(keys.roadmap(workspace.id));
		},
	});
	const { form: formData, enhance, submitting, message, tainted, isTainted, reset } = form;

	const saving = $derived($submitting || preview?.saving === true);
	const settingsFailure = $derived(
		preview?.outcome?.kind === "failed"
			? preview.outcome.failure
			: $message?.kind === "failed"
				? $message.failure
				: undefined
	);
	const barFailure = $derived.by(() => {
		if (dropped.current) return "Check your connection and try again.";
		if (!settingsFailure) return null;

		return settingsFailure.kind === "stale"
			? "Someone else changed the roadmap. Choose at the top of the page which version to keep."
			: failureMessage(settingsFailure);
	});
	const bar = $derived(saveBarOf(isTainted($tainted) || preview?.saving === true, saving, false));

	$effect(() => {
		if (!roadmap) return;

		const latest = settingsInputOf(roadmap);

		untrack(() => {
			const touched = roadmapSettingsFields.filter((field) => isTainted(field));

			if (!baseline || touched.length === 0) {
				formData.set(latest, { taint: false });
				baseline = latest;

				return;
			}

			const merged = settingsDraftAfter(baseline, latest, $formData, touched);

			if (!merged) return;

			formData.set(merged, { taint: false });
			baseline = latest;
		});
	});

	function linkedReview(): ReviewDialog {
		return roadmap && page.url.searchParams.get("review") === "1"
			? { kind: "ready", frozen: freezeReview(roadmap) }
			: { kind: "closed" };
	}

	function take(next: Roadmap) {
		if (read && next.version >= (roadmap?.version ?? 0)) settled = { over: read, roadmap: next };
	}

	const reread = () => invalidate(keys.roadmap(workspace.id));

	function change(call: (current: Roadmap) => Promise<RoadmapAnswer>): Promise<RoadmapFailure | null> {
		return turns.take("roadmap", async () => {
			if (!roadmap) return { kind: "unavailable" };

			const before = roadmap.version;
			const answer = await call(roadmap);

			if (answer.kind === "refused") {
				if (["stale", "gone", "review_changed"].includes(answer.failure.kind)) void reread();

				return answer.failure;
			}

			if (editorVersion === before) editorVersion = answer.roadmap.version;
			take(answer.roadmap);

			return null;
		});
	}

	async function choosePreset(next: ChosenPreset) {
		choosing = next;
		presetFailure = null;

		const failure = await change(async (current) => {
			const visibility = presetVisibility(current.visibility, next);

			if (visibility.issueLists === current.visibility.issueLists) return { kind: "done", roadmap: current };

			const { version, title, description } = current;

			return answerOf(
				api.PATCH("/workspaces/{workspaceId}/roadmap", {
					params: { path: { workspaceId: workspace.id } },
					body: { expectedVersion: version, title, description, visibility },
				})
			);
		});

		if (choosing !== next) return;

		choosing = undefined;
		presetFailure = failure;
		if (!failure) chosen = next;
	}

	async function refresh(entry: RoadmapEntry) {
		const { [entry.id]: _, ...others } = rowFailures;

		rowFailures = others;

		await pending.once(entry.id, async () => {
			const failure = await change((current) =>
				answerOf(
					api.POST("/workspaces/{workspaceId}/roadmap/entries/{entryId}/refresh", {
						params: { path: { workspaceId: workspace.id, entryId: entry.id } },
						body: { expectedVersion: current.version },
					})
				)
			);

			if (failure) rowFailures = { ...rowFailures, [entry.id]: changeFailureLine(failure) };
			else showSuccess("Status and date refreshed in the draft");
		});
	}

	async function remove(entry: RoadmapEntry): Promise<string | null> {
		const failure = await change((current) =>
			answerOf(
				api.DELETE("/workspaces/{workspaceId}/roadmap/entries/{entryId}", {
					params: {
						path: { workspaceId: workspace.id, entryId: entry.id },
						query: { expectedVersion: current.version },
					},
				})
			)
		);

		if (failure) return changeFailureLine(failure);

		showSuccess(entry.published ? "Removed from the roadmap and the public page" : "Removed from the roadmap");

		return null;
	}

	async function unpublish(): Promise<string | null> {
		const failure = await change(() =>
			answerOf(api.POST("/workspaces/{workspaceId}/roadmap/unpublish", { params: { path: { workspaceId: workspace.id } } }))
		);

		if (failure) return changeFailureLine(failure);

		showSuccess("The public roadmap is down");

		return null;
	}

	async function publish(frozen: FrozenReview) {
		review = { kind: "publishing", frozen };

		const failure = await change(() =>
			answerOf(
				api.POST("/workspaces/{workspaceId}/roadmap/publish", {
					params: { path: { workspaceId: workspace.id } },
					body: { expectedVersion: frozen.version, expectedDigest: frozen.review.digest },
				})
			)
		);

		if (failure) {
			review = publishFailureDialog(frozen, failure);

			return;
		}

		closeReview();
		showSuccess("Published");
	}

	function openReview() {
		if (roadmap) review = { kind: "ready", frozen: freezeReview(roadmap) };
	}

	async function reviewAgain() {
		review = { kind: "loading" };

		await reread();

		if (review.kind === "loading") openReview();
	}

	function closeReview() {
		review = { kind: "closed" };

		if (page.url.searchParams.has("review")) {
			void goto(roadmapSettingsPath(workspace.slug), { shallow: true, replace: true, reset: false });
		}
	}

	async function latestAfterConflict(): Promise<Roadmap | undefined> {
		const before = roadmap?.version;

		await reread();

		return roadmap?.version === before ? undefined : roadmap;
	}

	function edit(entry: RoadmapEntry) {
		editorVersion = roadmap?.version ?? 0;
		editor = { kind: "open", target: { kind: "edit", entry }, standing: { kind: "editing" } };
	}

	function add(source: EntrySource) {
		if (!roadmap) return;

		editorVersion = roadmap.version;
		editor = {
			kind: "open",
			target: { kind: "add", source, content: newEntryContent(roadmap.entries) },
			standing: { kind: "editing" },
		};
	}

	function editFromReview(entryId: string) {
		const entry = roadmap?.entries.find((candidate) => candidate.id === entryId);

		closeReview();

		if (entry) edit(entry);
	}

	async function editTitleFromReview() {
		closeReview();

		await tick();
		titleInput?.focus();
	}

	async function saveMineAnyway() {
		if (!roadmap) return;

		baseline = settingsInputOf(roadmap);
		$formData.expectedVersion = roadmap.version;

		await tick();
		form.submit();
	}

	function discardMine() {
		if (!roadmap) return;

		baseline = settingsInputOf(roadmap);
		reset({ data: baseline });
		message.set(undefined);
		dropped.current = false;
	}
</script>

<svelte:head><title>Public roadmap · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Public roadmap"
	description="Choose what the public sees, write the public copy, preview it and publish."
	Icon={MapIcon}
>
	{#snippet saveBar()}
		{#if roadmap}
			<SaveBar {bar} {formId} failure={barFailure} ondiscard={discardMine} />
		{/if}
	{/snippet}

	{#if view.kind === "loading"}
		<LoadingStack label="Loading the public roadmap">
			<Skeleton class="h-28 w-full" />
			<Skeleton class="h-20 w-full" />
			<Skeleton class="h-48 w-full" />
		</LoadingStack>
	{:else if view.kind === "forbidden"}
		<Alert.Root variant="muted">
			<div class="col-span-full flex flex-col gap-0.5">
				<Eyebrow>No access · admin only</Eyebrow>
				<Alert.Title>Only administrators manage the public roadmap</Alert.Title>
				<Alert.Description>
					What {workspace.name} shares publicly is decided by its administrators. Ask one of them to change it.
				</Alert.Description>
			</div>
		</Alert.Root>
	{:else if view.kind === "unavailable"}
		<LoadFailure resource="the roadmap" retry />
	{:else if roadmap && publication}
		<RoadmapPublicationHeader
			{publication}
			{selfHosted}
			members={data.members}
			{timezone}
			workspace={workspace.slug}
			onreview={openReview}
			onunpublish={() => (confirmingUnpublish = true)}
		/>

		<RoadmapPresetChooser
			{preset}
			{intended}
			{conflicts}
			choosing={activity.kind === "choosing_preset" ? activity.preset : choosing}
			failure={preview?.failure ?? presetFailure}
			onchoose={choosePreset}
			onremove={(entry) => (removalId = entry.id)}
		/>

		<section class="flex flex-col gap-3" aria-labelledby="roadmap-entries">
			<div class="flex flex-wrap items-end justify-between gap-3">
				<SettingsSectionHeader id="roadmap-entries" title="Entries" count={roadmap.entries.length}>
					Each entry has its own public copy. Internal names, descriptions and comments are never published.
				</SettingsSectionHeader>
				<RoadmapSourcePicker
					{kinds}
					{projects}
					{selected}
					workspaceId={workspace.id}
					workspace={workspace.slug}
					opened={preview?.picker?.opened}
					outcome={preview?.picker?.outcome}
					onpick={add}
				/>
			</div>

			<RoadmapEntryList
				entries={roadmap.entries}
				visibility={roadmap.visibility}
				refreshing={(entry) =>
					pending.busy(entry.id) || (activity.kind === "refreshing" && activity.entryId === entry.id)}
				failures={rowFailures}
				onedit={edit}
				onrefresh={refresh}
				onremove={(entry) => (removalId = entry.id)}
			/>
		</section>

		<form
			id={formId}
			method="POST"
			action="?/settings"
			use:enhance
			class="flex flex-col gap-4"
			aria-labelledby="roadmap-page"
		>
			<input type="hidden" name="workspaceId" value={workspace.id} />
			<input type="hidden" name="expectedVersion" value={$formData.expectedVersion} />

			<SettingsSectionHeader id="roadmap-page" title="Roadmap page">
				The heading readers see, and what the whole roadmap is allowed to show. An entry can hide more, never less.
			</SettingsSectionHeader>

			{#if settingsFailure}
				<Alert.Root variant={settingsFailure.kind === "stale" ? "warning" : "destructive"}>
					{#if settingsFailure.kind === "stale"}
						<TriangleAlert aria-hidden="true" />
					{:else}
						<CircleAlert aria-hidden="true" />
					{/if}
					<Alert.Title>The roadmap page was not saved</Alert.Title>
					<Alert.Description>
						<span class="block">{failureMessage(settingsFailure)}</span>
						{#if settingsFailure.kind === "stale"}
							<span class="mt-2 flex flex-wrap gap-2">
								<Button size="sm" variant="secondary" disabled={saving} onclick={saveMineAnyway}>Save mine anyway</Button>
								<Button size="sm" variant="ghost" disabled={saving} onclick={discardMine}>Discard mine</Button>
							</span>
						{/if}
					</Alert.Description>
				</Alert.Root>
			{/if}

			<DroppedSubmission {dropped} />

			<Form.Field {form} name="title">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Public title</Form.Label>
						<Input
							{...props}
							bind:ref={titleInput}
							bind:value={$formData.title}
							disabled={saving}
							autocomplete="off"
							placeholder="Northwind roadmap"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>Required before the roadmap can be published.</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Field {form} name="description">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Public description</Form.Label>
						<Textarea {...props} rows={4} bind:value={$formData.description} disabled={saving} />
					{/snippet}
				</Form.Control>
				<Form.Description>Plain text shown under the title. Optional.</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<RowGroup>
				{#each visibilityOrder as field (field)}
					<SettingRow {form} name={field} label={visibilityLabels[field]} hint={visibilityHints[field]}>
						{#snippet control(props)}
							<Switch {...props} bind:checked={$formData[field]} disabled={saving} class="sm:justify-self-end" />
						{/snippet}
					</SettingRow>
				{/each}
			</RowGroup>

			<div class="flex flex-wrap gap-2">
				<Button type="submit" loading={saving}>{saving ? "Saving" : "Save roadmap page"}</Button>
			</div>
		</form>

		{#if editor.kind === "open"}
			{#key editor.target}
				<RoadmapEntryEditor
					target={editor.target}
					standing={editor.standing}
					{roadmap}
					workspaceId={workspace.id}
					bind:version={editorVersion}
					source={preview?.source}
					onstale={latestAfterConflict}
					onstanding={(standing) => {
						if (editor.kind === "open") editor = { ...editor, standing };
					}}
					onclose={() => (editor = { kind: "closed" })}
					onsaved={(saved) => {
						const added = editor.kind === "open" && editor.target.kind === "add";

						take(saved);
						editor = { kind: "closed" };
						showSuccess(added ? "Added to the draft" : "Saved in the draft");
					}}
				/>
			{/key}
		{/if}

		{#if review.kind !== "closed"}
			<RoadmapReviewDialog
				dialog={review}
				entries={roadmap.entries}
				published={roadmap.publication !== undefined}
				workspace={workspace.slug}
				onclose={closeReview}
				onreread={reviewAgain}
				onpublish={publish}
				oneditentry={editFromReview}
				oneditroadmap={editTitleFromReview}
			/>
		{/if}

		<RoadmapUnpublishDialog
			open={confirmingUnpublish}
			unpublishing={activity.kind === "unpublishing"}
			onconfirm={unpublish}
			oncancel={() => (confirmingUnpublish = false)}
		/>

		<RoadmapRemoveEntryDialog
			entry={removal}
			entries={roadmap.entries}
			removing={activity.kind === "removing"}
			onconfirm={remove}
			oncancel={() => (removalId = undefined)}
		/>
	{/if}
</SettingsPage>
