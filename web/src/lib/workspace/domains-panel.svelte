<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import CommandSnippet from "#lib/components/norn/command-snippet.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { attempt } from "#lib/api/attempt.js";
	import { api } from "#lib/api/index.js";
	import { pollWhileVisible } from "#lib/api/polling.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { keys } from "#lib/api/keys.js";
	import { onDate, onDateAndTime } from "#lib/time.js";
	import { domainSchema } from "./domain-schema";
	import {
		domainFailure,
		domainFailureCopy,
		domainStatus,
		emailRouting,
		type DomainList,
		type WorkspaceDomain,
	} from "./domains";

	let {
		workspace,
		domains,
		tested,
		paused = false,
	}: {
		workspace: { id: string; name: string; timezone: string };
		domains: DomainList;
		tested: boolean;
		paused?: boolean;
	} = $props();

	const recheckMs = 30_000;

	let removing = $state.raw<WorkspaceDomain | null>(null);
	let confirming = $state(false);
	let sought = $state.raw<string[]>([]);

	const edits = new SettingEdits<DomainList>(() => invalidate(keys.page(page.route.id)));
	const shown = $derived(edits.over(domains));
	const awaited = $derived(
		shown.kind === "available"
			? shown.domains.filter((domain) => !domain.verifiedAt && sought.includes(domain.id))
			: []
	);
	const routing = $derived(emailRouting(shown, tested));

	const refused = (problem: unknown) =>
		domainFailureCopy[domainFailure(problem as Parameters<typeof domainFailure>[0])];

	const withDomain = (domain: WorkspaceDomain) => (list: DomainList) =>
		list.kind === "available"
			? {
					...list,
					domains: list.domains.some((held) => held.id === domain.id)
						? list.domains.map((held) => (held.id === domain.id ? domain : held))
						: [...list.domains, domain],
				}
			: list;

	const withoutDomain = (id: string) => (list: DomainList) =>
		list.kind === "available"
			? { ...list, domains: list.domains.filter((held) => held.id !== id) }
			: list;

	$effect(() => {
		if (paused || awaited.length === 0) return;

		const waiting = awaited;

		return pollWhileVisible(() => recheck(waiting), recheckMs);
	});

	const form = superForm(defaults(zod4(domainSchema)), {
		id: "workspace-domain-form",
		SPA: true,
		validators: zod4Client(domainSchema),
		resetForm: true,
		invalidateAll: false,
		onUpdate: async ({ form: pending, cancel }) => {
			if (!pending.valid) return;

			const line = await edits.perform({
				control: "add",
				loaded: () => domains,
				run: () =>
					api.POST("/workspaces/{workspaceId}/sso/domains", {
						params: { path: { workspaceId: workspace.id } },
						body: { domain: pending.data.domain },
					}),
				confirmed: withDomain,
				refused,
			});

			if (line) setError(pending, "domain", line);
		},
	});

	const { form: formData, enhance, submitting } = form;

	const askForRecord = (domain: WorkspaceDomain) =>
		api.POST("/workspaces/{workspaceId}/sso/domains/{domainId}/verify", {
			params: { path: { workspaceId: workspace.id, domainId: domain.id } },
		});

	async function recheck(waiting: WorkspaceDomain[]) {
		const answers = await Promise.all(
			waiting
				.filter((domain) => !edits.saving(domain.id))
				.map((domain) => attempt({ run: () => askForRecord(domain) }))
		);

		if (answers.some((answer) => answer.kind === "done")) {
			await invalidate(keys.page(page.route.id));
		}
	}

	function verify(domain: WorkspaceDomain) {
		return edits.perform({
			control: domain.id,
			loaded: () => domains,
			run: () => askForRecord(domain),
			confirmed: withDomain,
			refused,
		});
	}

	function seek(domain: WorkspaceDomain) {
		if (!sought.includes(domain.id)) sought = [...sought, domain.id];
		void verify(domain);
	}

	async function remove(): Promise<string | null> {
		const domain = removing;

		if (!domain) return null;

		return edits.perform({
			control: `remove:${domain.id}`,
			loaded: () => domains,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/sso/domains/{domainId}", {
					params: { path: { workspaceId: workspace.id, domainId: domain.id } },
				}),
			confirmed: () => withoutDomain(domain.id),
			refused: (problem) =>
				(problem as { status?: number })?.status === 403
					? "Only an administrator can remove a domain."
					: "The domain was not removed. Try again in a moment.",
		});
	}
</script>

<section class="flex flex-col gap-4">
	<div class="flex flex-col gap-1">
		<Heading>Email domains</Heading>
		<SupportingText>
			People whose email is at a verified domain go straight to {workspace.name}'s provider when
			they sign in. Prove you own a domain by publishing a DNS TXT record on it.
		</SupportingText>
	</div>

	{#if routing.kind === "unrouted"}
		<Notice variant="warning" title="Email sign-in won't offer single sign-on yet">
			Until a domain below is verified, people who enter their email on the sign-in page are asked
			for a password instead of being sent to {workspace.name}'s provider.
		</Notice>
	{/if}

	{#if shown.kind === "unavailable"}
		<LoadFailure resource="the domains" retry />
	{:else if shown.domains.length === 0}
		<SupportingText>No domains yet.</SupportingText>
	{:else}
		<ul class="flex flex-col gap-3">
			{#each shown.domains as domain (domain.id)}
				{@const status = domainStatus(domain)}
				<li class="flex flex-col gap-2 rounded-lg border border-line-subtle p-3">
					<div class="flex flex-wrap items-baseline justify-between gap-2">
						<p class="min-w-0 break-all text-md font-medium text-ink-900">{domain.domain}</p>
						<SupportingText>
							{#if status.kind === "verified"}
								Verified on {onDate(status.at, workspace.timezone)}
							{:else if status.kind === "not_found"}
								Record not found, checked {onDateAndTime(status.checkedAt, workspace.timezone)}
							{:else}
								Waiting for the record
							{/if}
						</SupportingText>
					</div>

					{#if status.kind !== "verified"}
						<div class="flex flex-col gap-1.5">
							<Eyebrow class="text-ink-600">TXT record on {domain.domain}</Eyebrow>
							<CommandSnippet command={domain.record} label="Copy record" />
							{#if sought.includes(domain.id) && status.kind === "not_found"}
								<SupportingText>
									A new record can take a while to appear. Norn keeps checking while this page is open.
								</SupportingText>
							{/if}
						</div>
					{/if}

					<ControlFailure line={edits.failure(domain.id)} />

					<div class="flex flex-wrap gap-2">
						{#if status.kind !== "verified"}
							<Button size="sm" loading={edits.saving(domain.id)} onclick={() => seek(domain)}>
								Verify
							</Button>
						{/if}
						<Button
							variant="secondary"
							size="sm"
							onclick={() => {
								removing = domain;
								confirming = true;
							}}
						>
							Remove
						</Button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}

	<form id="workspace-domain-form" method="POST" use:enhance class="flex flex-col gap-2 sm:flex-row sm:items-start">
		<Form.Field {form} name="domain" class="flex-1">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label class="sr-only">Domain</Form.Label>
					<Input
						{...props}
						autocapitalize="none"
						spellcheck="false"
						placeholder="northwind.co"
						disabled={$submitting}
						bind:value={$formData.domain}
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Button type="submit" variant="secondary" loading={$submitting}>
			Add domain
		</Button>
	</form>
</section>

<ConfirmDialog
	bind:open={confirming}
	title="Remove {removing?.domain}?"
	description="People with an email at {removing?.domain} are no longer sent to {workspace.name}'s provider when they sign in. Adding it back means proving you own it again."
	action="Remove domain"
	onconfirm={remove}
/>
