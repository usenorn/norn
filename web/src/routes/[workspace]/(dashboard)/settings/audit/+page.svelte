<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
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
	import { api } from "#lib/api/index.js";
	import { sessionHeader } from "#lib/account/accounts.js";
	import {
		actionLabel,
		actorLabel,
		auditActions,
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

	let loaded = $state<AuditRecord | null>(null);
	let filters = $state<AuditFilters>({ ...noAuditFilters });
	let working = $state(false);
	let exporting = $state(false);
	let exportFailed = $state(false);

	const workspace = $derived(page.data.workspace);
	const record = $derived<AuditRecord>(loaded ?? preview?.record ?? data.record);
	const busy = $derived(preview?.busy ?? working);
	const shown = $derived(preview?.filters ?? filters);
	const retention = $derived(
		record.kind === "ready" || record.kind === "empty" || record.kind === "unlicensed"
			? record.retentionDays
			: 0
	);
	const events = $derived(record.kind === "ready" ? record.events : []);
	const selected = $derived(events.find((event) => event.id === page.url.searchParams.get("section")));
	const readable = $derived(record.kind === "ready" || record.kind === "empty");

	function query(cursor?: string) {
		const applied = preview?.filters ?? filters;

		return {
			limit: 50,
			...(cursor ? { cursor } : {}),
			...(applied.action ? { action: [applied.action] } : {}),
			...(applied.actor ? { actor: applied.actor } : {}),
			...(applied.resourceKind ? { resourceKind: applied.resourceKind } : {}),
			...(applied.from ? { from: new Date(`${applied.from}T00:00:00Z`).toISOString() } : {}),
			...(applied.to ? { to: new Date(`${applied.to}T00:00:00Z`).toISOString() } : {}),
		};
	}

	async function read(cursor?: string) {
		working = true;

		const { data: found, error, response } = await api.GET("/workspaces/{workspaceId}/audit", {
			params: { path: { workspaceId: workspace.id }, query: query(cursor) },
		});

		working = false;

		if (error) {
			if (response.status === 503) {
				loaded = { kind: "unlicensed", retentionDays: retention };
			} else if (response.status === 403) {
				loaded = { kind: "forbidden" };
			} else {
				loaded = { kind: "unavailable" };
			}

			return;
		}

		if (!found) return;

		const carried = cursor && record.kind === "ready" ? record.events : [];
		const combined = [...carried, ...found.events];

		loaded =
			combined.length === 0
				? { kind: "empty", retentionDays: found.retentionDays }
				: {
						kind: "ready",
						events: combined,
						nextCursor: found.nextCursor,
						retentionDays: found.retentionDays,
					};
	}

	function clearFilters() {
		filters = { ...noAuditFilters };
		void read();
	}

	function exportPath(): string {
		const applied = preview?.filters ?? filters;
		const params = new URLSearchParams();

		if (applied.action) params.set("action", applied.action);
		if (applied.actor) params.set("actor", applied.actor);
		if (applied.resourceKind) params.set("resourceKind", applied.resourceKind);
		if (applied.from) params.set("from", new Date(`${applied.from}T00:00:00Z`).toISOString());
		if (applied.to) params.set("to", new Date(`${applied.to}T00:00:00Z`).toISOString());

		const search = params.toString();

		return `/v1/workspaces/${workspace.id}/audit/export${search ? `?${search}` : ""}`;
	}

	async function exportRecord() {
		exporting = true;
		exportFailed = false;

		try {
			const response = await fetch(exportPath(), {
				credentials: "same-origin",
				headers: { [sessionHeader]: page.data.acting?.slot ?? "" },
			});

			if (!response.ok) {
				exportFailed = true;

				return;
			}

			const blob = await response.blob();
			const url = URL.createObjectURL(blob);
			const link = document.createElement("a");

			link.href = url;
			link.download = "norn-audit.ndjson";
			link.click();

			URL.revokeObjectURL(url);
		} catch {
			exportFailed = true;
		} finally {
			exporting = false;
		}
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
			<Button
				variant="ghost"
				size="sm"
				disabled={exporting || busy}
				onclick={exportRecord}
			>
				<Download aria-hidden="true" />
				{exporting ? "Exporting…" : "Export"}
			</Button>
		{/if}
	{/snippet}
	{#if exportFailed}
		<Notice variant="destructive" title="The export did not finish">
			Check your connection and try again.
		</Notice>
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
	{:else if record.kind === "unavailable"}
		<Notice variant="destructive" title="Could not load the audit log">
			Check your connection and reload.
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
						bind:value={filters.action}
						onValueChange={() => read()}
						disabled={busy}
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
						bind:value={filters.resourceKind}
						onValueChange={() => read()}
						disabled={busy}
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
						bind:value={filters.from}
						onchange={() => read()}
						disabled={busy}
					/>
				</div>

				<div class="flex flex-col gap-1.5">
					<Label for="audit-to">To</Label>
					<Input
						id="audit-to"
						type="date"
						bind:value={filters.to}
						onchange={() => read()}
						disabled={busy}
					/>
				</div>
			</div>

			{#if filtersApplied(shown)}
				<div class="flex items-center gap-3">
					<Button variant="ghost" size="sm" onclick={clearFilters} disabled={busy}>
						Clear filters
					</Button>
				</div>
			{/if}
		</section>

		{#if record.kind === "empty"}
			<Empty.Root>
				<Empty.Media variant="icon"><ScrollText aria-hidden="true" /></Empty.Media>
				<Empty.Header>
					<Empty.Title>
						{filtersApplied(shown) ? "Nothing matches those filters" : "Nothing recorded yet"}
					</Empty.Title>
					<Empty.Description>
						{#if filtersApplied(shown)}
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

			<div class="flex items-center justify-between gap-3">
				<SupportingText size="caption">Records are kept for {retention} days.</SupportingText>
				{#if record.kind === "ready" && record.nextCursor}
					<Button
						variant="secondary"
						size="sm"
						disabled={busy}
						onclick={() => read(record.kind === "ready" ? record.nextCursor : undefined)}
					>
						{busy ? "Loading…" : "Load more"}
					</Button>
				{/if}
			</div>
		{/if}
	{/if}
</SettingsPage>
