<script lang="ts">
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { attempt, outcomeLine, unknownLine } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import PersonSelect from "#lib/workspace/person-select.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";

	import { api } from "#lib/api/index.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import {
		failureMessage,
		providerLabel,
		refusalLine,
		sourceControlPath,
		type SCMIdentity,
	} from "#lib/source-control/source-control.js";
	import { mapIdentitySchema } from "#lib/source-control/source-control-schema.js";
	import { scmIdentityPreviewStates } from "./preview";
	import type { SCMIdentityView } from "./+page.server";
	import type { PageData } from "./$types";
	import SettingsBackBar from "#lib/settings/settings-back-bar.svelte";
	import SettingsBody from "#lib/settings/settings-body.svelte";

	let { data }: { data: PageData } = $props();

	const preview = $derived(
		import.meta.env.DEV
			? scmIdentityPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined,
	);

	let held = $state.raw<{ over: SCMIdentityView; identities: SCMIdentity[] } | null>(null);
	let failure = $state<string | null>(null);
	let refusals = $state.raw<Record<string, string>>({});

	const removing = new Pending();
	const view = $derived<SCMIdentityView>(preview?.view ?? data.view);
	const workspace = $derived(page.data.workspace);

	const identities = $derived.by(() => {
		if (held?.over === view) return held.identities;

		return view.kind === "ready" ? view.identities : [];
	});
	const shown = $derived(failure ?? (preview?.failure ? failureMessage(preview.failure) : null));

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		validators: zod4Client(mapIdentitySchema),
		resetForm: true,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: () => {
			failure = null;
		},
		onUpdated: ({ form: answered }) => {
			const outcome = answered.message;

			if (outcome?.kind === "failed") failure = outcome.line;
			if (outcome?.kind !== "done") return;

			keep([outcome.value, ...identities]);
			showSuccess(`${outcome.value.login} is mapped to ${personOf(outcome.value)}`);
		},
		onError: () => {
			failure = unknownLine;
		},
	});

	const { form: fields, enhance, submitting } = form;

	function personOf(identity: SCMIdentity): string {
		return identity.accountName || "somebody here";
	}

	function keep(next: SCMIdentity[]) {
		held = { over: view, identities: next };
		void invalidate(keys.page(page.route.id));
	}

	async function restore({ accountId, provider, login }: SCMIdentity) {
		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/source-control/identities", {
					params: { path: { workspaceId: workspace.id } },
					body: { accountId, provider, login },
				}),
		});

		if (outcome.kind === "done") keep([outcome.value, ...identities]);
		else {
			showFailure(
				outcomeLine(outcome, outcome.kind === "refused" ? refusalLine(outcome.problem) : "")
			);
		}
	}

	async function unmap(identity: SCMIdentity) {
		refusals = { ...refusals, [identity.id]: "" };

		await removing.once(identity.id, async () => {
			const outcome = await attempt({
				run: () =>
					api.DELETE("/workspaces/{workspaceId}/source-control/identities/{identityId}", {
						params: { path: { workspaceId: workspace.id, identityId: identity.id } },
					}),
			});

			if (outcome.kind === "done") {
				keep(identities.filter((one) => one.id !== identity.id));
				showSuccess(`${identity.login} is no longer mapped`, {
					action: "Undo",
					onaction: () => void restore(identity),
				});

				return;
			}

			refusals = {
				...refusals,
				[identity.id]: outcomeLine(
					outcome,
					outcome.kind === "refused" ? refusalLine(outcome.problem) : ""
				),
			};
		});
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
			<LoadFailure resource="the mapped identities" retry />
		{:else}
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
									{providerLabel(identity.provider)} · {identity.accountName || "Somebody no longer in this workspace"}
								</p>
								<ControlFailure line={refusals[identity.id]} />
							</div>
							<Button
								variant="secondary"
								onclick={() => unmap(identity)}
								loading={removing.busy(identity.id)}
								aria-label="Unmap {identity.login}"
							>
								Unmap
							</Button>
						</li>
					{/each}
				</ul>
			{/if}

			<form method="POST" action="?/map" use:enhance class="flex flex-col gap-4 rounded-lg border border-line-subtle p-4">
				<Heading>Map somebody</Heading>

				<Form.Field {form} name="accountId">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Member</Form.Label>
							<PersonSelect
								{...props}
								workspaceId={workspace.id}
								value={$fields.accountId}
								known={data.members}
								unset="Choose a member"
								disabled={$submitting}
								onpick={(accountId) => ($fields.accountId = accountId)}
							/>
							<input type="hidden" name={props.name} value={$fields.accountId} />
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
								disabled={$submitting}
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
							<Input {...props} disabled={$submitting} bind:value={$fields.login} placeholder="their-handle" />
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>

				<div class="flex flex-wrap gap-2">
					<Button type="submit" loading={$submitting}>Map them</Button>
				</div>
				<ControlFailure line={shown} />
			</form>
		{/if}
	</SettingsBody>
</div>
