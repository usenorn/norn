<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { defaults, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import Import from "@lucide/svelte/icons/import";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import { api } from "#lib/api/index.js";
	import { onDateAndTime } from "#lib/time.js";
	import { startImportSchema } from "#lib/imports/import-schema.js";
	import {
		counted,
		failureMessage,
		failureTitle,
		importFailure,
		importPath,
		sourceName,
		sourceNote,
		statusLabel,
		statusTone,
		type ImportFailure,
		type ImportsView,
	} from "#lib/imports/imports.js";
	import { importsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	const formId = "start-import-form";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? importsPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let localFailure = $state.raw<ImportFailure | null>(null);

	const workspace = $derived(page.data.workspace);
	const view = $derived<ImportsView>(preview?.view ?? data.view);
	const failure = $derived(preview?.failure ?? localFailure);
	const sources = $derived(view.kind === "sources" ? view.sources : []);
	const runs = $derived(view.kind === "sources" ? view.runs : []);

	const form = superForm(defaults(zod4(startImportSchema)), {
		id: formId,
		SPA: true,
		validators: zod4Client(startImportSchema),
		resetForm: false,
		onUpdate: async ({ form: entered }) => {
			if (!entered.valid) return;

			localFailure = null;

			try {
				const { data: started, error } = await api.POST("/workspaces/{workspaceId}/imports", {
					params: { path: { workspaceId: workspace.id } },
					body: {
						sourceKind: entered.data.sourceKind,
						sourceLabel: entered.data.sourceLabel || undefined,
					},
				});

				if (error) {
					localFailure = importFailure(error);

					return;
				}

				if (!started) {
					localFailure = { kind: "unavailable" };

					return;
				}

				await goto(importPath(workspace.slug, started.id));
			} catch {
				localFailure = { kind: "unavailable" };
			}
		},
	});
	const { form: formData, enhance, submitting } = form;

	$effect(() => {
		const first = sources[0]?.kind;

		if (first && !$formData.sourceKind) {
			formData.update((entered) => ({ ...entered, sourceKind: first }), { taint: false });
		}
	});

	const busy = $derived(preview?.busy || $submitting);
	const chosen = $derived($formData.sourceKind);
</script>

<svelte:head><title>Imports · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Imports"
	description="Stage, review and reverse backlog migrations."
	Icon={Import}
	meta={view.kind === "loading" ? "loading" : `${runs.length} recent runs`}
>
			{#if failure}
				<Notice variant="destructive" title={failureTitle(failure)}>
					{failureMessage(failure)}
				</Notice>
			{/if}

			{#if view.kind === "forbidden"}
				<Notice variant="muted" title="You may not run imports here">
					Ask an administrator of {workspace.name}.
				</Notice>
			{:else if view.kind === "unavailable"}
				<Notice variant="destructive" title="Could not load the imports">
					Check your connection and reload.
				</Notice>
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

					{#if runs.length === 0}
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

						{#if view.nextCursor}
							<SupportingText size="caption">
								Older runs are kept. This page shows the most recent {runs.length}.
							</SupportingText>
						{/if}
					{/if}
				</section>

				<SectionDisclosure title="Start an import" expanded={runs.length === 0 || Boolean(failure)}>
					<form method="POST" id={formId} use:enhance class="flex flex-col gap-5">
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
