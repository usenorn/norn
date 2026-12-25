<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import Import from "@lucide/svelte/icons/import";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { LastGood } from "#lib/settings/last-good.js";
	import StaleNotice from "#lib/settings/stale-notice.svelte";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import { api } from "#lib/api/index.js";
	import { attempt } from "#lib/api/attempt.js";
	import { Further } from "#lib/api/further.svelte.js";
	import { keys } from "#lib/api/keys.js";
	import { pollWhileVisible } from "#lib/api/polling.js";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadMore from "#lib/components/norn/load-more.svelte";
	import StepFailure from "#lib/imports/step-failure.svelte";
	import { onDateAndTime } from "#lib/time.js";
	import { startImportSchema } from "#lib/imports/import-schema.js";
	import {
		counted,
		importPath,
		runPageSize,
		sourceName,
		sourceNote,
		statusLabel,
		statusTone,
		working,
		workingPollMs,
		type ImportFailure,
		type ImportRun,
		type ImportsView,
		type StartImportOutcome,
	} from "#lib/imports/imports.js";
	import { importsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? importsPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let localFailure = $state.raw<ImportFailure | null>(null);

	const workspace = $derived(page.data.workspace);
	const lastGood = new LastGood<ImportsView>((read, last) =>
		read.kind === "sources" && last.kind === "sources" && read.runs === null
			? { ...read, runs: last.runs, nextCursor: last.nextCursor }
			: read
	);
	const reading = $derived(lastGood.read(workspace.id, preview?.view ?? data.view));
	const view = $derived(reading.view);
	const failure = $derived(preview?.failure ?? localFailure);
	const sources = $derived(view.kind === "sources" ? view.sources : []);
	const recent = $derived(view.kind === "sources" ? view.runs : []);

	const further = new Further<ImportRun>(() => ({
		source: view,
		scope: workspace.id,
		nextCursor: view.kind === "sources" ? view.nextCursor : undefined,
		read: async (cursor) => {
			const outcome = await attempt({
				run: () =>
					api.GET("/workspaces/{workspaceId}/imports", {
						params: { path: { workspaceId: workspace.id }, query: { limit: runPageSize, cursor } },
					}),
			});

			return outcome.kind === "done"
				? { rows: outcome.value.runs, nextCursor: outcome.value.nextCursor }
				: null;
		},
		keyOf: (run) => run.id,
	}));
	const runs = $derived(recent ? further.after(recent) : []);
	const underway = $derived(!preview && runs.some((run) => working(run.status)));

	$effect(() => {
		if (underway) return () => void invalidate(keys.workspaceScope(workspace.id));
	});

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		validators: zod4Client(startImportSchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: () => {
			localFailure = null;
		},
		onUpdated: ({ form: posted }) => settle(posted.message),
		onError: () => {
			localFailure = { kind: "unavailable" };
		},
	});
	const { form: formData, enhance, submitting, message } = form;

	settle($message);

	function settle(outcome: StartImportOutcome | undefined) {
		if (outcome) localFailure = outcome.failure;
	}

	$effect(() => {
		if (!underway) return;

		return pollWhileVisible(() => invalidate(keys.page(page.route.id)), workingPollMs);
	});

	const busy = $derived(preview?.busy || $submitting);
	const chosen = $derived($formData.sourceKind);
</script>

<svelte:head><title>Imports · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Imports"
	description="Stage, review and reverse backlog migrations."
	Icon={Import}
	meta={view.kind === "loading" ? "loading" : recent ? `${runs.length} recent runs` : undefined}
>
			{#if reading.missed}
				<StaleNotice />
			{/if}

			{#if view.kind === "forbidden"}
				<Notice variant="muted" title="You may not run imports here">
					Ask an administrator of {workspace.name}.
				</Notice>
			{:else if view.kind === "unavailable"}
				<LoadFailure resource="the imports" retry />
			{:else if view.kind === "loading"}
				<LoadingStack label="Loading imports">
					<Skeleton class="h-32 w-full" />
					<Skeleton class="h-20 w-full" />
				</LoadingStack>
			{:else}
				<section class="flex flex-col gap-3">
					<div class="flex flex-col gap-1">
						<Heading>Runs</Heading>
						<SupportingText>
							Newest first. A run you started but never finished is still here, and picks up where
							you left it.
						</SupportingText>
					</div>

					{#if recent === null}
						<LoadFailure resource="the runs" retry />
					{:else if runs.length === 0}
						<Empty.Root>
							<Empty.Media variant="icon"><Import aria-hidden="true" /></Empty.Media>
							<Empty.Header>
								<Empty.Title>No import runs yet</Empty.Title>
								<Empty.Description>Nothing has been imported into {workspace.name} yet.</Empty.Description>
							</Empty.Header>
						</Empty.Root>
					{:else}
						<RowGroup as="ul">
							{#each runs as run (run.id)}
								<li class="border-b border-line-subtle last:border-b-0">
									<a
										href={importPath(workspace.slug, run.id)}
										class="flex flex-col gap-1.5 p-3 motion-control hover:bg-accent"
									>
										<ActionGroup>
											<span class="truncate text-sm text-ink-900">
												{run.sourceLabel || sourceName(run.sourceKind)}
											</span>
											<Tag name={statusLabel(run.status)} color={statusTone(run.status)} />
										</ActionGroup>
										<SupportingText size="caption">
											{sourceName(run.sourceKind)} · started {onDateAndTime(
												run.createdAt,
												workspace.timezone
											)}
											{#if run.finishedAt}
												· finished {onDateAndTime(run.finishedAt, workspace.timezone)}
											{/if}
										</SupportingText>
										<SupportingText size="caption">
											{counted(run.staged, "record read", "records read")} ·
											{counted(run.processed, "record handled", "records handled")}
										</SupportingText>
										{#if run.phaseError}
											<p class="text-xs text-destructive">{run.phaseError}</p>
										{/if}
									</a>
								</li>
							{/each}
						</RowGroup>

						{#if further.nextCursor}
							<LoadMore
								loading={further.loading}
								failed={further.failed}
								onmore={() => further.more()}
							/>
						{/if}
					{/if}
				</section>

				<SectionDisclosure title="Start an import" expanded={recent?.length === 0 || Boolean(failure)}>
					<form method="POST" action="?/start" use:enhance class="flex flex-col gap-5">
						<div class="flex flex-col gap-1">
							<Heading>Bring a backlog across</Heading>
							<SupportingText>
								Norn reads the source into a copy of its own first, shows you exactly what it would
								create, and applies nothing until you say so. Everything an import makes is recorded,
								so a run can be taken back afterwards.
							</SupportingText>
						</div>

						{#if sources.length === 0}
							<Notice variant="muted" title="This instance carries no import sources">
								An operator decides which trackers an instance can read from.
							</Notice>
						{:else}
							<Form.Field {form} name="sourceKind">
								<Form.Control>
									{#snippet children({ props })}
										<Form.Label>Where the backlog is coming from</Form.Label>
										<Select.Root
											type="single"
											name={props.name}
											value={$formData.sourceKind}
											disabled={busy}
											onValueChange={(value) => ($formData.sourceKind = value)}
										>
											<Select.Trigger {...props}>
												{chosen ? sourceName(chosen) : "Choose a source"}
											</Select.Trigger>
											<Select.Content>
												{#each sources as source (source.kind)}
													<Select.Item value={source.kind} label={sourceName(source.kind)}>
														{sourceName(source.kind)}
													</Select.Item>
												{/each}
											</Select.Content>
										</Select.Root>
									{/snippet}
								</Form.Control>
								{#if chosen}
									<Form.Description>
										{sourceNote(chosen)}
									</Form.Description>
								{/if}
								<Form.FieldErrors />
							</Form.Field>

							<Form.Field {form} name="sourceLabel">
								<Form.Control>
									{#snippet children({ props })}
										<Form.Label>Name this run</Form.Label>
										<Input
											{...props}
											bind:value={$formData.sourceLabel}
											disabled={busy}
											placeholder="Engineering backlog"
											autocomplete="off"
										/>
									{/snippet}
								</Form.Control>
								<Form.Description>
									Optional. It only makes this run easier to find later.
								</Form.Description>
								<Form.FieldErrors />
							</Form.Field>

							<StepFailure failure={$submitting ? null : failure} />

							<div>
								<Form.Button loading={$submitting} disabled={busy}>
									{$submitting ? "Starting…" : "Start an import"}
								</Form.Button>
							</div>
						{/if}
					</form>
				</SectionDisclosure>
			{/if}
</SettingsPage>
