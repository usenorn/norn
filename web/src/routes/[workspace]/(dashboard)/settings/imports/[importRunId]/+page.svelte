<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import Tag from "#lib/components/norn/tag.svelte";
	import { keys } from "#lib/api/keys.js";
	import { onDateAndTime } from "#lib/time.js";
	import CsvFileForm from "#lib/imports/csv-file-form.svelte";
	import CsvShapeForm from "#lib/imports/csv-shape-form.svelte";
	import LinearScopeForm from "#lib/imports/linear-scope-form.svelte";
	import MappingForm from "#lib/imports/mapping-form.svelte";
	import PreviewForm from "#lib/imports/preview-form.svelte";
	import ReportPanel from "#lib/imports/report-panel.svelte";
	import RunProgress from "#lib/imports/run-progress.svelte";
	import SourceKeyForm from "#lib/imports/source-key-form.svelte";
	import { readCatalogue, readStalePreview } from "#lib/imports/steps.js";
	import {
		counted,
		csvSettings,
		failureMessage,
		failureTitle,
		importsPath,
		pollIntervalMs,
		sourceName,
		statusLabel,
		statusTone,
		working,
		type ImportFailure,
		type ImportMappingPlan,
		type ImportRunView,
	} from "#lib/imports/imports.js";
	import { importRunPreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import SettingsBody from "#lib/settings/settings-body.svelte";
	import SettingsBackBar from "#lib/settings/settings-back-bar.svelte";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? importRunPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let awaitingFrom = $state<string | null>(null);
	let loaded = $state.raw<ImportRunView | null>(null);
	let localFailure = $state.raw<ImportFailure | null>(null);
	let replacingKey = $state(false);
	let retrying = $state(false);

	const workspace = $derived(page.data.workspace);
	const view = $derived<ImportRunView>(loaded ?? preview?.view ?? data.view);
	const failure = $derived(preview?.failure ?? localFailure);
	const run = $derived("run" in view ? view.run : null);
	const title = $derived(
		run ? run.sourceLabel || sourceName(run.sourceKind) : "Import"
	);

	async function advanced() {
		loaded = null;
		localFailure = null;
		awaitingFrom = run?.status ?? null;

		await invalidate(keys.page(page.route.id));
	}

	async function stale() {
		if (!run) return;

		const result = await readStalePreview(workspace.id, run);

		if (result.ok) {
			loaded = result.view;
			localFailure = { kind: "preview_stale" };
		} else {
			localFailure = result.failure;
		}
	}

	function show(next: ImportRunView) {
		loaded = next;
		localFailure = null;
		replacingKey = false;
	}

	function fail(next: ImportFailure | null) {
		localFailure = next;
	}

	function replan(plan: ImportMappingPlan) {
		if (view.kind !== "mapping") return;

		loaded = { ...view, plan };
	}

	async function retry() {
		if (!run) return;

		retrying = true;
		localFailure = null;

		try {
			const result = await readCatalogue(workspace.id, run);

			if (result.ok) {
				loaded = result.view;
			} else {
				localFailure = result.failure;
			}
		} finally {
			retrying = false;
		}
	}

	$effect(() => {
		if (!working(view.kind) && awaitingFrom === null) return;

		const timer = setInterval(() => {
			void invalidate(keys.page(page.route.id));
		}, pollIntervalMs);

		return () => clearInterval(timer);
	});

	// A phase is asked for over HTTP and carried out by a worker, so the run has not moved yet
	// when the request comes back. Reading it once at that moment sees the state it was already
	// in, and a screen that only polls while the run is working would stop looking before it
	// ever started: the phase runs, finishes, and the operator watches a button that appears to
	// have done nothing. Waiting on the status changing rather than on it becoming a working one
	// also covers a small file, which is read and settled between two polls.
	$effect(() => {
		if (awaitingFrom !== null && run && run.status !== awaitingFrom) awaitingFrom = null;
	});
</script>

<svelte:head><title>{title} · {workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<SettingsBody>
		{#snippet header()}
			<SettingsBackBar href={importsPath(workspace.slug)} label="Imports" />
			{#if !run}<h1 class="sr-only">Import details</h1>{/if}
		{/snippet}
		{#if failure}
			<Alert.Root variant={failure.kind === "would_triage" ? "warning" : "destructive"}>
				<TriangleAlert aria-hidden="true" />
				<Alert.Title>{failureTitle(failure)}</Alert.Title>
				<Alert.Description>{failureMessage(failure)}</Alert.Description>
			</Alert.Root>
		{/if}

		{#if view.kind === "not_found"}
			<Notice variant="destructive" title="That import is not here">
				It belongs to another workspace, or it was never started.
			</Notice>
		{:else if view.kind === "forbidden"}
			<Notice variant="muted" title="You may not run imports here">
				Ask an administrator of {workspace.name}.
			</Notice>
		{:else if view.kind === "unavailable"}
			<LoadFailure resource="this import" retry />
		{:else if view.kind === "loading"}
			<SupportingText>Loading this import…</SupportingText>
		{:else if run}
			<section class="flex flex-col gap-2">
				<ActionGroup>
					<Heading as="h1">{title}</Heading>
					<Tag name={statusLabel(run.status)} color={statusTone(run.status)} />
				</ActionGroup>
				<SupportingText>
					{sourceName(run.sourceKind)} · started {onDateAndTime(
						run.createdAt,
						workspace.timezone
					)}
					{#if run.finishedAt}
						· finished {onDateAndTime(run.finishedAt, workspace.timezone)}
					{/if}
				</SupportingText>
			</section>

			<RunProgress {run} busy={working(view.kind)} />

			{#if view.kind === "connect"}
				<section class="flex flex-col gap-5">
					<div class="flex flex-col gap-1">
						<Heading>
							Point this run at the backlog
						</Heading>
						<SupportingText>
							Nothing is read until you say which part of the source to read, and nothing is
							created until you have seen what would be created.
						</SupportingText>
					</div>

					{#if run.sourceKind === "csv"}
						<CsvFileForm
							workspaceId={workspace.id}
							{run}
							onview={show}
							onfailure={fail}
						/>
					{:else}
						<SourceKeyForm
							workspaceId={workspace.id}
							{run}
							settings={run.settings ?? {}}
							submitLabel="Save the key and read what it can see"
							pendingLabel="Asking the source…"
							onview={show}
							onfailure={fail}
						/>
					{/if}
				</section>
			{:else if view.kind === "catalogue"}
				{#if run.sourceKind === "csv"}
					{@const file = csvSettings(run)}
					<Alert.Root variant="muted">
						<CircleAlert aria-hidden="true" />
						<Alert.Title>Reading {file.fileName || "the uploaded file"}</Alert.Title>
						<Alert.Description>
							Upload a different file by starting another import; this run keeps the file it was
							given.
						</Alert.Description>
					</Alert.Root>

					<CsvShapeForm
						workspaceId={workspace.id}
						{run}
						catalogue={view.catalogue}
						onview={show}
						onadvanced={advanced}
						onfailure={fail}
					/>
				{:else}
					{#if replacingKey}
						<SourceKeyForm
							workspaceId={workspace.id}
							{run}
							settings={run.settings ?? {}}
							askPolicy={false}
							submitLabel="Use this key instead"
							pendingLabel="Asking the source…"
							oncancel={() => (replacingKey = false)}
							onview={show}
							onfailure={fail}
						/>
					{:else}
						<Notice variant="muted" title="A key is stored for this run">
							It is held encrypted and is never shown again, here or anywhere else. Replace it if
							you gave the wrong one.
							{#snippet actions()}
								<Button variant="secondary" size="sm" onclick={() => (replacingKey = true)}>
									Replace the key
								</Button>
							{/snippet}
						</Notice>

						<LinearScopeForm
							workspaceId={workspace.id}
							{run}
							catalogue={view.catalogue}
							onadvanced={advanced}
							onfailure={fail}
						/>
					{/if}
				{/if}
			{:else if view.kind === "staging"}
				<section class="flex flex-col gap-1">
					<Heading>Reading the source</Heading>
					<SupportingText>
						Norn is draining the source into a copy of its own. Nothing in {workspace.name} has
						changed and nothing will until you approve what this would do. You can leave this page;
						the run carries on without it.
					</SupportingText>
				</section>
			{:else if view.kind === "rate_limited"}
				<section class="flex flex-col gap-4 rounded-lg border border-warning/40 p-4">
					<div class="flex flex-col gap-1">
						<Heading>
							The source is throttling this instance
						</Heading>
						<SupportingText>
							{#if view.resumesAt}
								It has asked to be left alone until {onDateAndTime(
									view.resumesAt,
									workspace.timezone
								)}. Nothing is lost — what was already read stays read, and the run picks up where
								it stopped.
							{:else}
								It has asked to be left alone for a while. Nothing is lost — what was already read
								stays read, and the run picks up where it stopped.
							{/if}
						</SupportingText>
					</div>

					<div>
						<Button variant="secondary" size="sm" disabled={retrying} onclick={retry}>
							{retrying ? "Asking again…" : "Ask the source again"}
						</Button>
					</div>
				</section>
			{:else if view.kind === "source_refused"}
				<SectionPanel tone="danger">
					<div class="flex flex-col gap-1">
						<Heading>
							The source would not hand that over
						</Heading>
						<SupportingText>
							{view.reason ??
								"The source answered, but not with what this run asked it for. That is usually a key without enough access, or a workspace it cannot see."}
						</SupportingText>
					</div>

					<div class="flex flex-wrap gap-2">
						<Button variant="secondary" size="sm" disabled={retrying} onclick={retry}>
							{retrying ? "Asking again…" : "Ask the source again"}
						</Button>
						{#if run.sourceKind !== "csv"}
							<Button variant="ghost" size="sm" onclick={() => show({ kind: "connect", run })}>
								Use a different key
							</Button>
						{/if}
					</div>
				</SectionPanel>
			{:else if view.kind === "encryption_unavailable"}
				<SectionPanel tone="inset">
					<div class="flex flex-col gap-1">
						<Heading>
							This instance cannot hold a source key
						</Heading>
						<SupportingText>
							A key for the source you are importing from is stored encrypted, and this instance
							has no encryption key to seal it with. Until it has one, no import that needs a key
							can be configured or read.
						</SupportingText>
					</div>
					<SupportingText>
						An operator sets <span class="font-mono text-ink-900">NORN_SECURITY_ENCRYPTION_KEY</span>
						to 32 base64-encoded random bytes and restarts the instance. This run keeps its place and
						carries on from here afterwards.
					</SupportingText>
				</SectionPanel>
			{:else if view.kind === "staged"}
				<section class="flex flex-col gap-4">
					<div class="flex flex-col gap-1">
						<Heading>The source has been read</Heading>
						<SupportingText>
							{counted(run.staged, "record is", "records are")} held in this run's own copy, and
							{workspace.name} is untouched. Next, say what each thing the source named becomes
							here.
							{#if view.plan.mappings.length > 0}
								{counted(view.plan.mappings.length, "concept", "concepts")} came back;
								{view.plan.complete
									? "all of them are decided."
									: `${view.plan.mappings.filter((mapping) => !mapping.decision).length} still have no answer.`}
							{/if}
						</SupportingText>
					</div>

					<div>
						<Button onclick={() => show({ ...view, kind: "mapping" })}>
							Decide what becomes what
						</Button>
					</div>
				</section>
			{:else if view.kind === "mapping"}
				<MappingForm
					workspaceId={workspace.id}
					{run}
					plan={view.plan}
					targets={view.targets}
					onplan={replan}
					onadvanced={advanced}
					onfailure={fail}
				/>
			{:else if view.kind === "preview"}
				<PreviewForm
					workspaceId={workspace.id}
					{run}
					preview={view.preview}
					onadvanced={advanced}
					onstale={stale}
					onfailure={fail}
				/>
			{:else if view.kind === "triage_ack"}
				<PreviewForm
					workspaceId={workspace.id}
					{run}
					preview={view.preview}
					teams={view.teams}
					onadvanced={advanced}
					onstale={stale}
					onfailure={fail}
				/>
			{:else if view.kind === "preview_stale"}
				<PreviewForm
					workspaceId={workspace.id}
					{run}
					preview={view.preview}
					teams={run.acknowledgeTriage ? [] : view.preview.triageTeams}
					stale
					onadvanced={advanced}
					onstale={stale}
					onfailure={fail}
				/>
			{:else if view.kind === "executing"}
				<section class="flex flex-col gap-1">
					<Heading>Importing</Heading>
					<SupportingText>
						Norn is applying exactly what you approved, recording each thing it creates so the run
						can be taken back afterwards. You can leave this page; it carries on without it.
					</SupportingText>
				</section>
			{:else if view.kind === "reverting"}
				<section class="flex flex-col gap-1">
					<Heading>Taking the import back</Heading>
					<SupportingText>
						Norn is removing what this run created, in the reverse of the order it created it.
						Anything a person has touched since is kept.
					</SupportingText>
				</section>
			{:else if view.kind === "imported"}
				<Notice variant="success" title="The import finished">
					{counted(run.processed, "record was handled", "records were handled")}. Everything it
					created is listed below and can be taken back for as long as this run is kept.
				</Notice>

				<ReportPanel
					workspaceId={workspace.id}
					{run}
					report={view.report}
					timezone={workspace.timezone}
					onadvanced={advanced}
					onfailure={fail}
				/>
			{:else if view.kind === "reverted"}
				<Notice variant="muted" title="This import has been taken back">
					What it created has been removed, apart from anything a person had touched since. The
					record of the run is kept so you can see what happened.
				</Notice>

				<ReportPanel
					workspaceId={workspace.id}
					{run}
					report={view.report}
					timezone={workspace.timezone}
					onadvanced={advanced}
					onfailure={fail}
				/>
			{:else if view.kind === "failed"}
				<Notice variant="destructive" title="This import stopped partway">
					{run.phaseError ?? "The run stopped before it finished."}
					{counted(run.processed, "record was handled", "records were handled")} before it
					stopped. What it had already created is still here and is listed below; taking the run
					back removes exactly that.
				</Notice>

				<ReportPanel
					workspaceId={workspace.id}
					{run}
					report={view.report}
					timezone={workspace.timezone}
					onadvanced={advanced}
					onfailure={fail}
				/>
			{/if}
		{/if}
	</SettingsBody>
</div>
