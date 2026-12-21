<script lang="ts">
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { page } from "$app/state";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";

	import { api } from "#lib/api/index.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import {
		detailOf,
		failureMessage,
		providerLabel,
		sourceControlFailure,
		sourceControlPath,
		type SCMIdentity,
		type SourceControlFailure,
	} from "#lib/source-control/source-control.js";
	import { mapIdentitySchema } from "#lib/source-control/source-control-schema.js";
	import { scmIdentityPreviewStates } from "./preview";
	import type { PageData } from "./$types";
	import SettingsBackBar from "#lib/settings/settings-back-bar.svelte";
	import SettingsBody from "#lib/settings/settings-body.svelte";

	let { data }: { data: PageData } = $props();

	const preview = $derived(
		import.meta.env.DEV
			? scmIdentityPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined,
	);

	let loaded = $state.raw<SCMIdentity[] | undefined>(undefined);
	let failure = $state.raw<SourceControlFailure | undefined>(undefined);
	let failureDetail = $state("");
	let removing = $state("");

	const view = $derived(preview?.view ?? data.view);
	const workspace = $derived(page.data.workspace);

	const identities = $derived(loaded ?? (view.kind === "ready" ? view.identities : []));
	const shown = $derived(failure ?? preview?.failure);

	const memberName = $derived((id: string) => {
		const member = data.members.find((one) => one.id === id);

		return member ? member.name : "Somebody no longer in this workspace";
	});

	const form = superForm(defaults(zod4(mapIdentitySchema)), {
		id: "map-scm-identity",
		SPA: true,
		validators: zod4Client(mapIdentitySchema),
		resetForm: false,
		onUpdate: async ({ form: entered }) => {
			if (!entered.valid) return;

			failure = undefined;
			failureDetail = "";

			const { data: created, error } = await api.POST(
				"/workspaces/{workspaceId}/source-control/identities",
				{
					params: { path: { workspaceId: workspace.id } },
					body: {
						accountId: entered.data.accountId,
						provider: entered.data.provider,
						login: entered.data.login,
					},
				},
			);

			if (error) {
				const mapped = sourceControlFailure(error);
				const said = detailOf(error, mapped);

				if (mapped.kind === "identity_mapped") {
					setError(entered, "login", said);
				} else {
					failure = mapped;
					failureDetail = said;
				}

				return;
			}

			if (created) loaded = [created, ...identities];
		},
	});

	const { form: fields, enhance, submitting } = form;

	async function unmap(identity: SCMIdentity) {
		removing = identity.id;
		failure = undefined;
		failureDetail = "";

		const { error } = await api.DELETE(
			"/workspaces/{workspaceId}/source-control/identities/{identityId}",
			{ params: { path: { workspaceId: workspace.id, identityId: identity.id } } },
		);

		removing = "";

		if (error) {
			const mapped = sourceControlFailure(error);

			failure = mapped;
			failureDetail = detailOf(error, mapped);

			return;
		}

		loaded = identities.filter((one) => one.id !== identity.id);
	}
</script>

<svelte:head><title>Platform identities · {workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<SettingsBody>
		{#snippet header()}
			<SettingsBackBar href={sourceControlPath(workspace.slug)} label="Source control" />
		{/snippet}
		<div class="flex flex-col gap-1">
			<Heading as="h1">Platform identities</Heading>
			<SupportingText>
				Who each member is on each platform. Norn will not guess this: a handle that resembles
				somebody's name is not evidence, and acting on it would assign their work to a stranger.
				Until a person is mapped here, an assignee from the platform is left alone.
			</SupportingText>
		</div>

		{#if view.kind === "loading"}
			<SupportingText>Reading the mapped identities…</SupportingText>
		{:else if view.kind === "forbidden"}
			<Alert.Root>
				<Alert.Title>You cannot manage identities</Alert.Title>
				<Alert.Description>{failureMessage({ kind: "forbidden" })}</Alert.Description>
			</Alert.Root>
		{:else if view.kind === "unavailable"}
			<Alert.Root variant="destructive">
				<Alert.Title>Source control could not be reached</Alert.Title>
				<Alert.Description>{failureMessage({ kind: "unavailable" })}</Alert.Description>
			</Alert.Root>
		{:else}
			{#if shown}
				<Alert.Root variant="destructive">
					<Alert.Title>Couldn’t update identity links</Alert.Title>
					<Alert.Description>{failureDetail || failureMessage(shown)}</Alert.Description>
				</Alert.Root>
			{/if}

			{#if identities.length === 0}
				<SupportingText>
					Nobody is mapped yet, so no assignee crosses in either direction.
				</SupportingText>
			{:else}
				<ul class="flex flex-col gap-2">
					{#each identities as identity (identity.id)}
						<li class="flex items-center justify-between gap-3 rounded-md border border-line-subtle px-3 py-2">
							<div class="flex min-w-0 flex-col gap-0.5">
								<p class="truncate text-sm font-medium text-ink-900">{identity.login}</p>
								<p class="text-xs text-muted-foreground wrap-anywhere">
									{providerLabel(identity.provider)} · {memberName(identity.accountId)}
								</p>
							</div>
							<Button
								variant="secondary"
								onclick={() => unmap(identity)}
								disabled={removing === identity.id}
							>
								{removing === identity.id ? "Removing…" : "Unmap"}
							</Button>
						</li>
					{/each}
				</ul>
			{/if}

			<form method="POST" use:enhance class="flex flex-col gap-4 rounded-lg border border-line-subtle p-4">
				<Heading>Map somebody</Heading>

				<Form.Field {form} name="accountId">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Member</Form.Label>
							<NativeSelect.Root
								{...props}
								bind:value={$fields.accountId}
							>
								<NativeSelect.Option value="">Choose a member</NativeSelect.Option>
								{#each data.members as member (member.id)}
									<NativeSelect.Option value={member.id}>{member.name}</NativeSelect.Option>
								{/each}
							</NativeSelect.Root>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>

				<Form.Field {form} name="provider">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Platform</Form.Label>
							<NativeSelect.Root
								{...props}
								bind:value={$fields.provider}
							>
								<NativeSelect.Option value="github">GitHub</NativeSelect.Option>
								<NativeSelect.Option value="gitlab">GitLab</NativeSelect.Option>
							</NativeSelect.Root>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>

				<Form.Field {form} name="login">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Handle</Form.Label>
							<Input {...props} bind:value={$fields.login} placeholder="their-handle" />
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>

				<div class="flex flex-wrap gap-2">
					<Button type="submit" disabled={$submitting}>
						{$submitting ? "Mapping…" : "Map them"}
					</Button>
				</div>
			</form>
		{/if}
	</SettingsBody>
</div>
