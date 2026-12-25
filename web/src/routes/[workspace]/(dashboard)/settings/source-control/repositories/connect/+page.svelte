<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import { unknownLine } from "#lib/api/attempt.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import { repositoryOffer } from "#lib/source-control/offer.remote.js";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { untrack } from "svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { defaults, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import X from "@lucide/svelte/icons/x";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

	import { keys } from "#lib/api/keys.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import {
		connectionLabel,
		offeredMatching,
		providerLabel,
		repositoryCount,
		sourceControlPath,
		type ConnectRepositoriesOutcome,
		type RepositoryOffer,
		type SourceControlConnection,
	} from "#lib/source-control/source-control.js";
	import {
		connectRepositoriesFormId,
		connectRepositoriesSchema,
		repositoryNameSchema,
		type ConnectRepositoriesInput,
	} from "#lib/source-control/source-control-schema.js";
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

	const revealedAtOnce = 100;
	const searchableFrom = 10;

	const form = superForm<ConnectRepositoriesInput, ConnectRepositoriesOutcome>(
		defaults(
			{ connectionId: untrack(() => (view.kind === "choose" ? view.chosenId : "")) },
			zod4(connectRepositoriesSchema)
		),
		{
			id: connectRepositoriesFormId,
			validators: zod4Client(connectRepositoriesSchema),
			dataType: "json",
			resetForm: false,
			invalidateAll: false,
			onSubmit: () => {
				failure = null;
				asked = $fields.fullNames.length;
			},
			onResult: ({ result }) => {
				if (result.type === "redirect") showSuccess(`Connected ${repositoryCount(asked)}`);
			},
			onUpdated: ({ form: answered }) => {
				if (answered.message?.kind === "partial") {
					void invalidate(keys.sourceControlConnect(workspace.id));
				}
			},
			onError: () => {
				failure = unknownLine;
			},
		}
	);

	const { form: fields, enhance, submitting, message: outcome } = form;

	let asked = 0;
	let failure = $state<string | null>(null);
	let typed = $state("");
	let typedFailure = $state<string | null>(null);
	let search = $state("");
	let revealed = $state(revealedAtOnce);
	let refreshing = $state(false);
	let setAside: Record<string, string[]> = {};

	const connections = $derived(view.kind === "choose" ? view.connections : []);
	const chosen = $derived(connections.find((one) => one.id === $fields.connectionId));
	const offering = $derived(
		!preview && chosen?.authKind === "app"
			? repositoryOffer({ workspaceId: workspace.id, connectionId: chosen.id })
			: null
	);
	const offer = $derived.by<RepositoryOffer | undefined>(() => {
		if (preview) return view.kind === "choose" ? view.offer : undefined;

		return offering?.error ? { kind: "unreadable" } : offering?.current;
	});
	const offered = $derived(offer?.kind === "offered" ? offer.repositories : []);
	const connected = $derived(
		view.kind === "choose"
			? (view.connected ?? []).filter((one) => one.connectionId === chosen?.id).map((one) => one.fullName)
			: []
	);
	const selectable = $derived(offeredMatching(offered, connected, ""));
	const matching = $derived(offeredMatching(offered, connected, search));
	const chosenCount = $derived($fields.fullNames.length);

	function toggle(fullName: string, on: boolean) {
		$fields.fullNames = on
			? [...$fields.fullNames, fullName]
			: $fields.fullNames.filter((one) => one !== fullName);
	}

	function addTyped() {
		const name = repositoryNameSchema.safeParse(typed);

		if (!name.success) {
			typedFailure = name.error.issues[0].message;

			return;
		}

		if (connected.includes(name.data)) {
			typedFailure = `${name.data} is already connected.`;

			return;
		}

		if (!$fields.fullNames.includes(name.data)) toggle(name.data, true);

		typed = "";
		typedFailure = null;
	}

	function choose(connection: SourceControlConnection) {
		setAside = { ...setAside, [$fields.connectionId]: $fields.fullNames };
		$fields.connectionId = connection.id;
		$fields.fullNames = setAside[connection.id] ?? [];
		search = "";
		revealed = revealedAtOnce;
	}

	async function refresh() {
		if (refreshing) return;

		refreshing = true;

		try {
			await offering?.refresh();
		} catch {
			showFailure("The repositories could not be read again.");
		} finally {
			refreshing = false;
		}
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
			<LoadFailure resource="the connections" retry />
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
					<Alert.Title>
						{chosenCount > 0 ? "Some repositories were not connected" : "Some repositories were not routed"}
					</Alert.Title>
					<Alert.Description>
						<ul class="mt-1 flex list-disc flex-col gap-1 pl-4">
							{#each $outcome.refused as refusal (refusal.fullName)}
								<li>
									{refusal.fullName}
									{refusal.connected ? "is connected, but routing it failed" : ""} — {refusal.line}
								</li>
							{/each}
						</ul>
						{#if $outcome.connected > 0}
							<p class="mt-2">
								{repositoryCount($outcome.connected)} connected.
								<a href={sourceControlPath(workspace.slug)} class="underline">See what Norn watches</a>.
							</p>
						{/if}
					</Alert.Description>
				</Alert.Root>
			{/if}

			<form method="POST" use:enhance class="flex flex-col gap-6">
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
										<Button variant="secondary" disabled={$submitting} onclick={() => choose(connection)}>
											Use this one
										</Button>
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

					{#if chosen?.authKind === "app" && !offer}
						<LoadingStack label="Asking {providerLabel(chosen.provider)} what this credential reaches">
							<Skeleton class="h-8 w-full" />
							<Skeleton class="h-8 w-full" />
							<Skeleton class="h-8 w-full" />
						</LoadingStack>
					{:else if offer?.kind === "unreadable"}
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

					{#if selectable.length > searchableFrom}
						<Input
							type="search"
							aria-label="Find a repository"
							placeholder="Find a repository"
							bind:value={search}
						/>
						{#if matching.length === 0}
							<SupportingText>No repository matches.</SupportingText>
						{/if}
					{/if}

					{#if matching.length > 0}
						<ul class="flex flex-col gap-1">
							{#each matching.slice(0, revealed) as available (available.externalId)}
								<li>
									<label class="flex items-start gap-2 rounded-md px-1 py-1.5 hover:bg-paper-1">
										<Checkbox
											disabled={$submitting}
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
						{#if matching.length > revealed}
							<Button
								variant="secondary"
								size="sm"
								class="self-start"
								onclick={() => (revealed += revealedAtOnce)}
							>
								Show {Math.min(revealedAtOnce, matching.length - revealed)} more
							</Button>
						{/if}
					{/if}

					{#if view.connected === null}
						<LoadFailure resource="which repositories are already connected" retry />
					{:else if connected.length > 0}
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
								disabled={$submitting}
								aria-invalid={typedFailure ? true : undefined}
								oninput={() => (typedFailure = null)}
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
					<ControlFailure line={typedFailure} />

					<Form.Field {form} name="fullNames">
						<Form.Control>
							{#snippet children({ props })}
								<input {...props} type="hidden" value={$fields.fullNames.join(",")} />
							{/snippet}
						</Form.Control>
						<Form.FieldErrors />
					</Form.Field>

					{#if chosenCount > 0}
						<div class="flex flex-col gap-1.5">
							<p class="text-sm text-ink-900" aria-live="polite">{repositoryCount(chosenCount)} chosen</p>
							<ul class="flex flex-wrap gap-1.5">
								{#each $fields.fullNames as fullName (fullName)}
									<li class="max-w-full">
										<Button
											variant="outline"
											size="sm"
											class="max-w-full"
											disabled={$submitting}
											aria-label="Remove {fullName}"
											onclick={() => toggle(fullName, false)}
										>
											<span class="truncate">{fullName}</span>
											<X aria-hidden="true" />
										</Button>
									</li>
								{/each}
							</ul>
						</div>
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
									{#each teams ?? [] as team (team.id)}
										<NativeSelect.Option value={team.id}>{team.key} · {team.name}</NativeSelect.Option>
									{/each}
								</NativeSelect.Root>
							{/snippet}
						</Form.Control>
						<Form.FieldErrors />
					</Form.Field>

					{#if teams === null}
						<LoadFailure resource="the teams" retry />
					{/if}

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
					<Button type="submit" loading={$submitting} disabled={chosenCount === 0}>
						{$submitting ? `Connecting ${repositoryCount(chosenCount)}` : "Connect them"}
					</Button>
					<Button variant="secondary" href={sourceControlPath(workspace.slug)}>Cancel</Button>
				</div>
				<ControlFailure line={failure} />
			</form>
		{/if}
	</SettingsBody>
</div>
