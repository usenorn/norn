<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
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
	import RateLimited from "#lib/imports/rate-limited.svelte";
	import { sourceCatalogue } from "#lib/imports/catalogue.remote.js";
	import { progressOf } from "#lib/imports/steps.js";
	import { pollWhileVisible } from "#lib/api/polling.js";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import {
		counted,
		csvSettings,
		importsPath,
		moved,
		sourceName,
		startingPollMs,
		statusLabel,
		statusTone,
		working,
		workingPollMs,
		type CatalogueAnswer,
		type ImportMappingPlan,
		type ImportRun,
		type ImportRunView,
		type WorkingKind,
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

	let started = $state.raw<{ over: ImportRunView; as: WorkingKind } | null>(null);
	let seen = $state.raw<{ over: ImportRunView; run: ImportRun } | null>(null);
	let answered = $state.raw<CatalogueAnswer | null>(null);
	let deciding = $state.raw<{ runId: string; plan: ImportMappingPlan } | null>(null);
	let previewChanged = $state(false);
	let replacingKey = $state(false);
	let askingAgain = $state(false);
	let askFailure = $state<string | null>(null);

	const workspace = $derived(page.data.workspace);
	const loaded = $derived<ImportRunView>(preview?.view ?? data.view);
	const held = $derived("run" in loaded ? loaded.run : null);
	const latest = $derived(seen?.over === loaded ? seen.run : held);
	const underway = $derived.by<WorkingKind | null>(() => {
		if (latest && working(latest.status)) return latest.status;

		return started?.over === loaded ? started.as : null;
	});
	const every = $derived(
		latest && working(latest.status) ? workingPollMs : startingPollMs
	);
	const asked = $derived(
		loaded.kind === "asking" && !preview
			? sourceCatalogue({
					workspaceId: workspace.id,
					importRunId: loaded.run.id,
					configuredAt: loaded.run.updatedAt,
				})
			: null
	);
	const answer = $derived(
		asked?.current ?? (held?.sourceKind === "csv" && !asked?.error ? answered : null)
	);
	const unanswered = $derived(
		asked !== null && (askingAgain || !asked.loading) && (Boolean(asked.error) || answer?.kind === "unavailable")
	);
	const view = $derived.by<ImportRunView>(() => {
		if (underway && latest) return { kind: underway, run: { ...latest, status: underway } };

		switch (loaded.kind) {
			case "asking":
				if (replacingKey && answer?.kind === "source_refused") {
					return { kind: "connect", run: loaded.run };
				}
				if (!answer || answer.kind === "unavailable") return loaded;

				return answer.kind === "forbidden" ? answer : { ...answer, run: loaded.run };
			case "source_refused":
				return replacingKey ? { kind: "connect", run: loaded.run } : loaded;
			case "staged":
				return deciding?.runId === loaded.run.id
					? { ...loaded, kind: "mapping", plan: deciding.plan }
					: loaded;
			case "preview":
			case "triage_ack":
				return previewChanged
					? { kind: "preview_stale", run: loaded.run, preview: loaded.preview }
					: loaded;
			default:
				return loaded;
		}
	});
	const failure = $derived(preview?.failure);
	const run = $derived("run" in view ? view.run : null);
	const title = $derived(run ? run.sourceLabel || sourceName(run.sourceKind) : "Import");
	const acknowledging = $derived.by(() => {
		if (view.kind === "triage_ack") return view.teams;
		if (view.kind !== "preview_stale") return [];

		return view.run.acknowledgeTriage ? [] : view.preview.triageTeams;
	});

	const reload = () => invalidate(keys.page(page.route.id));

	const begin = (as: WorkingKind) => () => {
		started = { over: loaded, as };
	};

	async function saved() {
		await reload();
		replacingKey = false;
	}

	async function changed(stale: boolean) {
		await reload();
		previewChanged = stale;
	}

	async function askAgain() {
		if (askingAgain) return;

		askingAgain = true;
		askFailure = null;

		try {
			await asked?.refresh();
		} catch {
			askFailure = "The source could not be asked. Check your connection and try again.";
		} finally {
			askingAgain = false;
		}
	}

	async function look() {
		if (!held) return;

		const over = loaded;
		const result = await progressOf(workspace.id, held.id);

		if (!result.ok || over !== loaded) return;

		if (!working(result.value.status) && moved(held, result.value)) {
			await reload();
		} else {
			seen = { over, run: result.value };
		}
	}

	$effect(() => {
		if (asked?.current) answered = asked.current;
	});

	$effect(() => {
		if (!underway || preview) return;

		return pollWhileVisible(look, every);
	});

	$effect(() => {
		if (underway && !preview) return () => void invalidate(keys.workspaceScope(workspace.id));
	});
</script>

<svelte:head><title>{title} · {workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<SettingsBody>
		{#snippet header()}
			<SettingsBackBar href={importsPath(workspace.slug)} label="Imports" />
			{#if !run}<h1 class="sr-only">Import details</h1>{/if}
		{/snippet}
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
							maxFileBytes={view.maxFileBytes}
							{failure}
							onsaved={saved}
						/>
					{:else}
						<SourceKeyForm
							workspaceId={workspace.id}
							{run}
							settings={run.settings ?? {}}
							submitLabel="Save the key and read what it can see"
							pendingLabel="Saving the key…"
							{failure}
							onsaved={saved}
						/>
					{/if}
				</section>
			{:else if view.kind === "asking"}
				{#if unanswered}
					<Notice variant="destructive" title="Couldn’t ask the source">
						Check your connection and try again. What you gave this run is saved.
						{#snippet actions()}
							<Button variant="secondary" size="sm" loading={askingAgain} onclick={askAgain}>
								Try again
							</Button>
						{/snippet}
					</Notice>
				{:else}
					<LoadingStack
						label={run.sourceKind === "csv" ? "Reading the columns" : "Asking the source what it holds"}
					>
						<Skeleton class="h-10 w-full" />
						<Skeleton class="h-32 w-full" />
					</LoadingStack>
				{/if}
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
						rereading={asked?.loading ?? false}
						{failure}
						onsaved={saved}
						onstarted={begin("staging")}
					/>
				{:else}
					{#if replacingKey}
						<SourceKeyForm
							workspaceId={workspace.id}
							{run}
							settings={run.settings ?? {}}
							askPolicy={false}
							submitLabel="Use this key instead"
							pendingLabel="Saving the key…"
							{failure}
							oncancel={() => (replacingKey = false)}
							onsaved={saved}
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
							{failure}
							onstarted={begin("staging")}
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
				<RateLimited
					resumesAt={view.resumesAt}
					timezone={workspace.timezone}
					failure={askFailure}
					onretry={askAgain}
				/>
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
						<Button variant="secondary" size="sm" loading={askingAgain} onclick={askAgain}>
							{askingAgain ? "Asking again…" : "Ask the source again"}
						</Button>
						{#if run.sourceKind !== "csv"}
							<Button variant="ghost" size="sm" onclick={() => (replacingKey = true)}>
								Use a different key
							</Button>
						{/if}
					</div>
					<ControlFailure line={askFailure} />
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
						<Button onclick={() => (deciding = { runId: run.id, plan: view.plan })}>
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
					{failure}
					onplan={(plan) => (deciding = { runId: run.id, plan })}
					onsaved={saved}
				/>
			{:else if view.kind === "preview" || view.kind === "triage_ack" || view.kind === "preview_stale"}
				<PreviewForm
					workspaceId={workspace.id}
					{run}
					preview={view.preview}
					teams={acknowledging}
					stale={view.kind === "preview_stale"}
					{failure}
					onstarted={begin("executing")}
					onchanged={changed}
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
					onstarted={begin("reverting")}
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
					onstarted={begin("reverting")}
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
					onstarted={begin("reverting")}
				/>
			{/if}
		{/if}
	</SettingsBody>
</div>
