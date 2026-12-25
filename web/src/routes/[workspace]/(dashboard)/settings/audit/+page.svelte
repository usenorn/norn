<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { navigating, page } from "$app/state";
	import Download from "@lucide/svelte/icons/download";
	import ScrollText from "@lucide/svelte/icons/scroll-text";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import DirectoryBack from "#lib/settings/directory-back.svelte";
	import { settingsDetailHref } from "#lib/settings/navigation.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadMore from "#lib/components/norn/load-more.svelte";
	import { formatBytes } from "#lib/attachments/attachments.js";
	import { AuditExport } from "#lib/audit/audit-export.svelte.js";
	import { attempt } from "#lib/api/attempt.js";
	import { Further } from "#lib/api/further.svelte.js";
	import { api } from "#lib/api/index.js";
	import { sessionHeader } from "#lib/account/accounts.js";
	import {
		actionLabel,
		actorLabel,
		auditActions,
		auditExportPath,
		auditFilterSearch,
		auditFilters,
		auditPage,
		auditQuery,
		authLabel,
		detailPairs,
		filtersApplied,
		noAuditFilters,
		resourceKinds,
		resourceLabel,
		type AuditEvent,
		type AuditFilters,
		type AuditRecord,
	} from "#lib/audit/audit.js";
	import { onDateAndTime } from "#lib/time.js";
	import type { PageProps } from "./$types";
	import { auditPreviewStates } from "./preview";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? auditPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const workspace = $derived(page.data.workspace);
	const record = $derived<AuditRecord>(preview?.record ?? data.record);
	const arriving = $derived(
		navigating.to && !navigating.shallow && navigating.to.url.pathname === page.url.pathname
			? auditFilters(navigating.to.url.searchParams)
			: null
	);
	const settled = $derived(preview?.filters ?? data.filters);
	const filters = $derived(arriving ?? settled);
	const filtering = $derived(auditFilterSearch(filters) !== auditFilterSearch(settled));
	const retention = $derived(
		record.kind === "ready" || record.kind === "empty" ? record.retentionDays : 0
	);
	const history = new Further<AuditEvent>(() => ({
		source: record,
		scope: `${workspace.id}${auditFilterSearch(settled)}`,
		nextCursor: record.kind === "ready" ? record.nextCursor : undefined,
		read: readMore,
		keyOf: (event) => event.id,
	}));
	const events = $derived(record.kind === "ready" ? history.after(record.events) : []);
	const exporting = new AuditExport();
	const running = $derived(preview?.busy || exporting.state.kind === "running");
	const selected = $derived(events.find((event) => event.id === page.url.searchParams.get("section")));
	const readable = $derived(record.kind === "ready" || record.kind === "empty");

	$effect(() => () => exporting.stop());

	async function readMore(cursor: string) {
		const outcome = await attempt({
			run: () =>
				api.GET("/workspaces/{workspaceId}/audit", {
					params: {
						path: { workspaceId: workspace.id },
						query: { ...auditQuery(settled, workspace.timezone), limit: auditPage, cursor },
					},
				}),
		});

		return outcome.kind === "done"
			? { rows: outcome.value.events, nextCursor: outcome.value.nextCursor }
			: null;
	}

	function filter(change: Partial<AuditFilters>) {
		void goto(`${page.url.pathname}${auditFilterSearch({ ...filters, ...change })}`, {
			reset: false,
		});
	}

	function exportRecord() {
		void exporting.start(auditExportPath(workspace.id, settled, workspace.timezone), {
			[sessionHeader]: page.data.acting?.slot ?? "",
		});
	}

	function occurred(event: AuditEvent): string {
		return onDateAndTime(event.occurredAt, workspace.timezone);
	}
</script>

<svelte:head><title>Audit log · {workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Audit log"
	description="Workspace activity and changes"
	meta={readable ? String(events.length) : record.kind}
>
	{#snippet actions()}
		{#if readable}
			{#if exporting.state.kind === "running" && exporting.state.received > 0}
				<Metadata size="label">{formatBytes(exporting.state.received)}</Metadata>
			{/if}
			<Button variant="ghost" size="sm" loading={running} disabled={filtering} onclick={exportRecord}>
				{#if !running}<Download aria-hidden="true" />{/if}
				{running ? "Exporting…" : "Export"}
			</Button>
			{#if exporting.state.kind === "running"}
				<Button variant="ghost" size="sm" onclick={() => exporting.stop()}>Stop</Button>
			{/if}
		{/if}
	{/snippet}
	{#if exporting.state.kind === "failed"}
		<Notice variant="destructive" title="The export did not finish">{exporting.state.line}</Notice>
	{/if}

	{#if record.kind === "loading"}
		<LoadingStack label="Loading audit events">
			<div class="grid grid-cols-2 gap-3 @min-[46rem]/settings:grid-cols-4">
				{#each [0, 1, 2, 3] as field (field)}
					<Skeleton class="h-14 w-full" />
				{/each}
			</div>
			<Skeleton class="h-64 w-full" />
		</LoadingStack>
	{:else if record.kind === "unlicensed"}
		<SectionPanel tone="inset">
			<div class="flex flex-col gap-1">
				<Heading>
					The audit log is not part of this instance's licence
				</Heading>
				<SupportingText>
					Norn is still recording what happens. Reading the record needs a licence that
					covers the audit log.
				</SupportingText>
			</div>
			<SupportingText>
				Nothing recorded so far is lost, and nothing is being removed while this is off.
			</SupportingText>
		</SectionPanel>
	{:else if record.kind === "forbidden"}
		<Notice variant="muted" title="You may not read the audit log">
			Audit access is granted per person and is separate from administering {workspace.name}.
			Ask an administrator to grant it on the members screen.
		</Notice>
	{:else if selected}
		<DirectoryBack label="Audit log" href={settingsDetailHref(page.url)} />
		<SectionPanel>
			<Heading>{actionLabel(selected.action)}</Heading>
			<dl class="flex flex-col divide-y divide-line-default">
				{#each [
					["When", occurred(selected)],
					["Outcome", selected.outcome],
					["Who", actorLabel(selected.actor)],
					["Authentication", authLabel(selected.actor)],
					["Resource", resourceLabel(selected)],
					["From", selected.sourceIp ?? "—"],
					...detailPairs(selected),
				] as [key, value]}
					<div class="grid grid-cols-[minmax(0,30%)_minmax(0,1fr)] gap-4 py-3 text-md wrap-anywhere">
						<dt class="text-muted-foreground">{key}</dt>
						<dd>{value}</dd>
					</div>
				{/each}
			</dl>
		</SectionPanel>
	{:else}
		<section class="flex flex-col gap-3">
			<div class="grid grid-cols-2 gap-3 @min-[46rem]/settings:grid-cols-4">
				<div class="flex flex-col gap-1.5">
					<Label for="audit-action">Action</Label>
					<Select.Root
						type="single"
						value={filters.action}
						onValueChange={(value) => filter({ action: value as AuditFilters["action"] })}
					>
						<Select.Trigger id="audit-action">
							{filters.action ? actionLabel(filters.action) : "Any action"}
						</Select.Trigger>
						<Select.Content>
							<Select.Item value="">Any action</Select.Item>
							{#each auditActions as action (action)}
								<Select.Item value={action}>{actionLabel(action)}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>

				<div class="flex flex-col gap-1.5">
					<Label for="audit-resource">Resource</Label>
					<Select.Root
						type="single"
						value={filters.resourceKind}
						onValueChange={(resourceKind) => filter({ resourceKind })}
					>
						<Select.Trigger id="audit-resource">
							{filters.resourceKind ? filters.resourceKind.replace(/_/g, " ") : "Any resource"}
						</Select.Trigger>
						<Select.Content>
							<Select.Item value="">Any resource</Select.Item>
							{#each resourceKinds as kind (kind)}
								<Select.Item value={kind}>{kind.replace(/_/g, " ")}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>

				<div class="flex flex-col gap-1.5">
					<Label for="audit-from">From</Label>
					<Input
						id="audit-from"
						type="date"
						value={filters.from}
						onchange={(event) => filter({ from: event.currentTarget.value })}
					/>
				</div>

				<div class="flex flex-col gap-1.5">
					<Label for="audit-to">To</Label>
					<Input
						id="audit-to"
						type="date"
						value={filters.to}
						onchange={(event) => filter({ to: event.currentTarget.value })}
					/>
				</div>
			</div>

			{#if filtersApplied(filters)}
				<div class="flex items-center gap-3">
					<Button variant="ghost" size="sm" onclick={() => filter(noAuditFilters)}>
						Clear filters
					</Button>
				</div>
			{/if}
		</section>

		{#if filtering && record.kind !== "ready"}
			<LoadingStack label="Loading audit events">
				<Skeleton class="h-64 w-full" />
			</LoadingStack>
		{:else if record.kind === "unavailable"}
			<LoadFailure resource="the audit log" retry />
		{:else if record.kind === "empty"}
			<Empty.Root>
				<Empty.Media variant="icon"><ScrollText aria-hidden="true" /></Empty.Media>
				<Empty.Header>
					<Empty.Title>
						{filtersApplied(filters) ? "Nothing matches those filters" : "Nothing recorded yet"}
					</Empty.Title>
					<Empty.Description>
						{#if filtersApplied(filters)}
							Widen the date range or clear the filters.
						{:else}
							Sign-ins, membership changes, tokens and configuration changes appear here as they
							happen.
						{/if}
						Records are kept for {retention} days.
					</Empty.Description>
				</Empty.Header>
			</Empty.Root>
		{:else}
			<div class={["motion-control", filtering && "opacity-60"]} aria-busy={filtering}>
			<RowGroup>
				{#each events as event (event.id)}
					<DirectoryRow
						title={actionLabel(event.action)}
						description={actorLabel(event.actor) + " · " + resourceLabel(event)}
						glyph="history"
						href={settingsDetailHref(page.url, event.id)}
					>
						{#snippet trailing()}
							<Metadata format="number" class="hidden @min-[34rem]/settings:inline">{occurred(event)}</Metadata>
						{/snippet}
						{#snippet detail()}
							<Metadata class="whitespace-normal @min-[34rem]/settings:hidden">
								{actorLabel(event.actor)} · {occurred(event)}
							</Metadata>
							{#if event.outcome !== "succeeded"}
								<span class="text-xs font-medium text-destructive">{event.outcome}</span>
							{/if}
						{/snippet}
					</DirectoryRow>
				{/each}
			</RowGroup>
			</div>

			{#if history.nextCursor}
				<LoadMore loading={history.loading} failed={history.failed} onmore={() => history.more()} />
			{/if}
			<SupportingText size="caption">Records are kept for {retention} days.</SupportingText>
		{/if}
	{/if}
</SettingsPage>
