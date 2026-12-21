<script lang="ts">
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

	import { keys } from "#lib/api/keys.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import {
		connectionLabel,
		providerLabel,
		sourceControlPath,
		type SourceControlConnection,
	} from "#lib/source-control/source-control.js";
	import { connectRepositoriesSchema } from "#lib/source-control/source-control-schema.js";
	import { connectRepositoriesPreviewStates } from "./preview";
	import type { PageData } from "./$types";
	import SettingsBackBar from "#lib/settings/settings-back-bar.svelte";
	import SettingsBody from "#lib/settings/settings-body.svelte";

	let { data }: { data: PageData } = $props();

	const preview = $derived(
		import.meta.env.DEV
			? connectRepositoriesPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined,
	);

	const view = $derived(preview?.view ?? data.view);
	const workspace = $derived(page.data.workspace);
	const teams = $derived(data.teams);

	// svelte-ignore state_referenced_locally
	const form = superForm(data.form, {
		validators: zod4Client(connectRepositoriesSchema),
		dataType: "json",
		resetForm: false,
	});

	const { form: fields, enhance, submitting, delayed, message: outcome } = form;

	let typed = $state("");
	let refreshing = $state(false);

	const chosen = $derived(view.kind === "choose" ? view.chosen : undefined);
	const offered = $derived(view.kind === "choose" ? view.offered : []);
	const connected = $derived(view.kind === "choose" ? view.connected : []);
	const offerUnreadable = $derived(view.kind === "choose" ? view.offerUnreadable : false);

	const selectable = $derived(offered.filter((one) => !connected.includes(one.fullName)));
	const chosenCount = $derived($fields.fullNames.length);

	function toggle(fullName: string, on: boolean) {
		$fields.fullNames = on
			? [...$fields.fullNames, fullName]
			: $fields.fullNames.filter((one) => one !== fullName);
	}

	function addTyped() {
		const name = typed.trim();

		if (!name || $fields.fullNames.includes(name)) return;

		$fields.fullNames = [...$fields.fullNames, name];
		typed = "";
	}

	function connectionHref(connection: SourceControlConnection): string {
		return `?connection=${connection.id}`;
	}

	async function refresh() {
		refreshing = true;

		await invalidate(keys.sourceControlConnect(workspace.id));

		refreshing = false;
	}
</script>

<svelte:head><title>Connect a repository · {workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<SettingsBody>
		{#snippet header()}
			<SettingsBackBar href={sourceControlPath(workspace.slug)} label="Source control" />
		{/snippet}
		<div class="flex flex-col gap-1">
			<Heading as="h1">Connect a repository</Heading>
			<SupportingText>
				Norn watches what you connect here. A branch, commit or pull request naming an issue is
				linked to that issue as it happens.
			</SupportingText>
		</div>

		{#if view.kind === "forbidden"}
			<Alert.Root variant="muted">
				<CircleAlert class="size-icon-row shrink-0" aria-hidden="true" />
				<Alert.Title>You cannot connect repositories here</Alert.Title>
				<Alert.Description>Ask an administrator of {workspace.name}.</Alert.Description>
			</Alert.Root>
		{:else if view.kind === "unavailable"}
			<Alert.Root variant="destructive">
				<TriangleAlert class="size-icon-row shrink-0" aria-hidden="true" />
				<Alert.Title>Source control could not be reached</Alert.Title>
				<Alert.Description>Check your connection and reload.</Alert.Description>
			</Alert.Root>
		{:else if view.kind === "no_connection"}
			<Alert.Root variant="warning">
				<TriangleAlert class="size-icon-row shrink-0" aria-hidden="true" />
				<Alert.Title>No credential is held yet</Alert.Title>
				<Alert.Description>
					Connect the application, or hold a token, before choosing repositories.
					<Button variant="secondary" href={sourceControlPath(workspace.slug)} class="mt-3 self-start">
						Back to source control
					</Button>
				</Alert.Description>
			</Alert.Root>
		{:else}
			{#if $outcome?.kind === "partial"}
				<Alert.Root variant="destructive">
					<TriangleAlert class="size-icon-row shrink-0" aria-hidden="true" />
					<Alert.Title>Some repositories were not connected</Alert.Title>
					<Alert.Description>
						<ul class="mt-1 flex list-disc flex-col gap-1 pl-4">
							{#each $outcome.refused as refusal (refusal)}
								<li>{refusal}</li>
							{/each}
						</ul>
					</Alert.Description>
				</Alert.Root>
			{/if}

			<form method="POST" use:enhance class="flex flex-col gap-6">
				<input type="hidden" name="workspaceId" value={workspace.id} />

				{#if view.connections.length > 1}
					<section class="flex flex-col gap-2 rounded-lg border border-line-subtle p-4">
						<Heading>Credential</Heading>
						<ul class="flex flex-col gap-2">
							{#each view.connections as connection (connection.id)}
								<li class="flex items-center justify-between gap-2">
									<span class="truncate text-sm text-ink-900">
										{providerLabel(connection.provider)} · {connectionLabel(connection)}
									</span>
									{#if connection.id === chosen?.id}
										<Metadata size="label">Chosen</Metadata>
									{:else}
										<Button variant="secondary" href={connectionHref(connection)}>Use this one</Button>
									{/if}
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				<fieldset class="flex flex-col gap-3 rounded-lg border border-line-subtle p-4">
					<div class="flex items-center justify-between">
						<legend class="px-1 text-md font-medium tracking-snug text-ink-900">Repositories</legend>
						{#if chosen?.authKind === "app"}
							<Button variant="secondary" size="sm" onclick={refresh} loading={refreshing}>
								{#if !refreshing}
									<Chisel name="retry" class="size-icon-row" aria-hidden="true" />
								{/if}
								Refresh
							</Button>
						{/if}
					</div>

					{#if offerUnreadable}
						<Alert.Root variant="warning">
							<TriangleAlert class="size-icon-row shrink-0" aria-hidden="true" />
							<Alert.Title>{providerLabel(chosen?.provider ?? "github")} could not be asked what this credential reaches</Alert.Title>
							<Alert.Description>
								The credential may have stopped working. You can still name a repository yourself
								below, and Norn will check it when you connect.
							</Alert.Description>
						</Alert.Root>
					{:else if selectable.length === 0 && offered.length > 0}
						<SupportingText>
							Everything this credential reaches is already connected.
						</SupportingText>
					{:else if offered.length === 0 && chosen?.authKind === "app"}
						<SupportingText>
							This installation was granted no repositories. Grant some on
							{providerLabel(chosen.provider)} and they appear here — or name one below.
						</SupportingText>
					{:else if chosen?.authKind !== "app"}
						<SupportingText>
							This credential is a token, and a token cannot be asked what it reaches. Name the
							repository yourself and Norn checks it when you connect.
						</SupportingText>
					{/if}

					{#if selectable.length > 0}
						<ul class="flex flex-col gap-1">
							{#each selectable as available (available.externalId)}
								<li>
									<label class="flex items-start gap-2 rounded-md px-1 py-1.5 hover:bg-paper-1">
										<Checkbox
											checked={$fields.fullNames.includes(available.fullName)}
											onCheckedChange={(on) => toggle(available.fullName, on === true)}
											aria-label={available.fullName}
										/>
										<span class="flex min-w-0 flex-col">
											<span class="truncate text-sm text-ink-900">{available.fullName}</span>
											{#if available.private}
												<Metadata>Private</Metadata>
											{/if}
										</span>
									</label>
								</li>
							{/each}
						</ul>
					{/if}

					{#if connected.length > 0}
						<SupportingText>
							Already connected: {connected.join(", ")}.
						</SupportingText>
					{/if}

					<div class="flex flex-wrap items-end gap-2">
						<div class="flex min-w-0 flex-1 flex-col gap-1">
							<label for="typed-repository" class="text-sm text-ink-900">
								Or name one yourself
							</label>
							<Input
								id="typed-repository"
								bind:value={typed}
								placeholder="acme/api"
								onkeydown={(event) => {
									if (event.key !== "Enter") return;
									event.preventDefault();
									addTyped();
								}}
							/>
						</div>
						<Button variant="secondary" type="button" onclick={addTyped} disabled={!typed.trim()}>
							Add it
						</Button>
					</div>

					<Form.Field {form} name="fullNames">
						<Form.Control>
							{#snippet children({ props })}
								<input {...props} type="hidden" value={$fields.fullNames.join(",")} />
							{/snippet}
						</Form.Control>
						<Form.FieldErrors />
					</Form.Field>

					{#if chosenCount > 0}
						<p class="text-sm text-ink-900" aria-live="polite">
							{chosenCount === 1 ? "1 repository chosen" : `${chosenCount} repositories chosen`}: {$fields.fullNames.join(
								", ",
							)}
						</p>
					{/if}
				</fieldset>

				<SectionPanel>
					<Heading>Narrow it to a team</Heading>
					<SupportingText>
						By default, this repository can link issues on any team.
						Choose a team only to narrow it — then changes under the path below reach that team and
						nothing else.
					</SupportingText>

					<Form.Field {form} name="teamId">
						<Form.Control>
							{#snippet children({ props })}
								<Form.Label>Team</Form.Label>
								<NativeSelect.Root
									{...props}
									bind:value={$fields.teamId}
								>
									<NativeSelect.Option value="">Any team</NativeSelect.Option>
									{#each teams as team (team.id)}
										<NativeSelect.Option value={team.id}>{team.key} · {team.name}</NativeSelect.Option>
									{/each}
								</NativeSelect.Root>
							{/snippet}
						</Form.Control>
						<Form.FieldErrors />
					</Form.Field>

					{#if $fields.teamId}
						<Form.Field {form} name="pathPrefix">
							<Form.Control>
								{#snippet children({ props })}
									<Form.Label>Path</Form.Label>
									<Input {...props} bind:value={$fields.pathPrefix} placeholder="services/api" />
								{/snippet}
							</Form.Control>
							<Form.Description>
								Left empty, everything in the repository goes to that team.
							</Form.Description>
							<Form.FieldErrors />
						</Form.Field>
					{/if}
				</SectionPanel>

				<SectionPanel>
					<Form.Field {form} name="mirrorLabel">
						<Form.Control>
							{#snippet children({ props })}
								<Form.Label>Label to watch for</Form.Label>
								<Input {...props} bind:value={$fields.mirrorLabel} placeholder="norn" />
							{/snippet}
						</Form.Control>
						<Form.Description>
							A platform issue carrying this label is brought across and kept in step. Everything else
							stays where it is.
						</Form.Description>
						<Form.FieldErrors />
					</Form.Field>
				</SectionPanel>

				<input type="hidden" name="connectionId" value={$fields.connectionId} />

				<div class="flex flex-wrap gap-2">
					<Button type="submit" disabled={$submitting || chosenCount === 0}>
						{$delayed ? "Reading the repositories…" : "Connect them"}
					</Button>
					<Button variant="secondary" href={sourceControlPath(workspace.slug)}>Cancel</Button>
				</div>
			</form>
		{/if}
	</SettingsBody>
</div>
