<script lang="ts">
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

	import { api } from "#lib/api/index.js";
	import { onDateAndTime } from "#lib/time.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import {
		connectionLabel,
		directionLabel,
		directionOrder,
		deliveryOutcomeLabel,
		detailOf,
		failureMessage,
		providerLabel,
		routeLabel,
		sourceControlConnectionPath,
		sourceControlFailure,
		sourceControlPath,
		type MirrorDirection,
		type SourceControlFailure,
		type SourceControlRepositoryView,
	} from "#lib/source-control/source-control.js";
	import { addRouteSchema } from "#lib/source-control/source-control-schema.js";
	import { sourceControlRepositoryPreviewStates } from "./preview";
	import type { PageData } from "./$types";
	import SettingsBackBar from "#lib/settings/settings-back-bar.svelte";
	import SettingsBody from "#lib/settings/settings-body.svelte";

	let { data }: { data: PageData } = $props();

	const preview = $derived(
		import.meta.env.DEV
			? sourceControlRepositoryPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined,
	);

	let loaded = $state.raw<SourceControlRepositoryView | undefined>(undefined);
	let failure = $state.raw<SourceControlFailure | undefined>(undefined);
	let failureDetail = $state("");
	let removing = $state("");
	let disconnecting = $state(false);
	let confirmingRemove = $state(false);
	let savingDirection = $state(false);
	let savingAnnounce = $state(false);

	const view = $derived(loaded ?? preview?.view ?? data.view);
	const workspace = $derived(page.data.workspace);
	const timezone = $derived(page.data.session?.account?.timezone ?? "UTC");
	const shown = $derived(failure ?? preview?.failure);

	const teamName = $derived((id: string) => {
		const team = data.teams.find((one) => one.id === id);

		return team ? `${team.key} · ${team.name}` : "A team you cannot see";
	});

	function record(error: unknown) {
		const mapped = sourceControlFailure(error as never);

		failure = mapped;
		failureDetail = detailOf(error as never, mapped);
	}

	const routeForm = superForm(defaults(zod4(addRouteSchema)), {
		id: "add-source-control-route",
		SPA: true,
		validators: zod4Client(addRouteSchema),
		resetForm: false,
		onUpdate: async ({ form: entered }) => {
			if (!entered.valid || view.kind !== "detail") return;

			failure = undefined;
			failureDetail = "";

			const { data: added, error } = await api.POST(
				"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}/routes",
				{
					params: {
						path: { workspaceId: workspace.id, repositoryId: view.repository.id },
					},
					body: {
						teamId: entered.data.teamId,
						pathPrefix: entered.data.pathPrefix || undefined,
					},
				},
			);

			if (error) {
				const mapped = sourceControlFailure(error);
				const said = detailOf(error, mapped);

				if (mapped.kind === "already_routed") {
					setError(entered, "pathPrefix", said);
				} else {
					failure = mapped;
					failureDetail = said;
				}

				return;
			}

			if (!added || view.kind !== "detail") return;

			loaded = { ...view, routes: [added, ...view.routes] };
		},
	});

	const { form: routeFields, enhance: routeEnhance, submitting: routing } = routeForm;

	async function removeRoute(routeId: string) {
		if (view.kind !== "detail") return;

		removing = routeId;
		failure = undefined;
		failureDetail = "";

		const { error } = await api.DELETE(
			"/workspaces/{workspaceId}/source-control/routes/{routeId}",
			{ params: { path: { workspaceId: workspace.id, routeId } } },
		);

		removing = "";

		if (error) {
			record(error);

			return;
		}

		if (view.kind !== "detail") return;

		loaded = { ...view, routes: view.routes.filter((route) => route.id !== routeId) };
	}

	async function setDirection(direction: MirrorDirection) {
		if (view.kind !== "detail") return;

		savingDirection = true;
		failure = undefined;
		failureDetail = "";

		const { data: updated, error } = await api.PATCH(
			"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}",
			{
				params: {
					path: { workspaceId: workspace.id, repositoryId: view.repository.id },
				},
				body: { syncDirection: direction },
			},
		);

		savingDirection = false;

		if (error) {
			record(error);

			return;
		}

		if (updated && view.kind === "detail") {
			loaded = { ...view, repository: updated };
		}
	}

	async function setPolling(disabled: boolean) {
		if (view.kind !== "detail") return;

		savingDirection = true;
		failure = undefined;
		failureDetail = "";

		const { data: updated, error } = await api.PATCH(
			"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}",
			{
				params: {
					path: { workspaceId: workspace.id, repositoryId: view.repository.id },
				},
				body: { webhooksDisabled: disabled },
			},
		);

		savingDirection = false;

		if (error) {
			record(error);

			return;
		}

		if (updated && view.kind === "detail") {
			loaded = { ...view, repository: updated };
		}
	}

	async function setAnnounceDescription(announce: boolean) {
		if (view.kind !== "detail") return;

		savingAnnounce = true;
		failure = undefined;
		failureDetail = "";

		const { data: updated, error } = await api.PATCH(
			"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}",
			{
				params: {
					path: { workspaceId: workspace.id, repositoryId: view.repository.id },
				},
				body: { announceDescription: announce },
			},
		);

		savingAnnounce = false;

		if (error) {
			record(error);

			return;
		}

		if (updated && view.kind === "detail") {
			loaded = { ...view, repository: updated };
		}
	}

	async function disconnect() {
		if (view.kind !== "detail") return;

		disconnecting = true;
		failure = undefined;
		failureDetail = "";

		const { error } = await api.DELETE(
			"/workspaces/{workspaceId}/source-control/repositories/{repositoryId}",
			{
				params: { path: { workspaceId: workspace.id, repositoryId: view.repository.id } },
			},
		);

		disconnecting = false;

		if (error) {
			record(error);

			return;
		}

		await goto(sourceControlPath(workspace.slug));
	}
</script>

<svelte:head>
	<title>
		{view.kind === "detail" ? view.repository.fullName : "Repository"} · Source control ·
		{workspace.name} · Norn
	</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<SettingsBody>
		{#snippet header()}
			<SettingsBackBar href={sourceControlPath(workspace.slug)} label="Source control" />
		{/snippet}
		<div class="flex flex-col gap-1">
			<Heading as="h1">
				{view.kind === "detail" ? view.repository.fullName : "Repository"}
			</Heading>
			{#if view.kind === "detail"}
				<SupportingText>
					Reached through
					<a
						href={sourceControlConnectionPath(workspace.slug, view.connection.id)}
						class="underline underline-offset-2"
					>
						{providerLabel(view.connection.provider)} · {connectionLabel(view.connection)}
					</a>
				</SupportingText>
			{/if}
		</div>

		{#if view.kind === "loading"}
			<SupportingText>Reading this repository…</SupportingText>
		{:else if view.kind === "not_found"}
			<Alert.Root>
				<Alert.Title>That repository is gone</Alert.Title>
				<Alert.Description>
					It may have been disconnected.
					<a href={sourceControlPath(workspace.slug)} class="underline">Back to source control</a>.
				</Alert.Description>
			</Alert.Root>
		{:else if view.kind === "forbidden"}
			<Alert.Root>
				<Alert.Title>You cannot manage repositories</Alert.Title>
				<Alert.Description>{failureMessage({ kind: "forbidden" })}</Alert.Description>
			</Alert.Root>
		{:else if view.kind === "unavailable"}
			<Alert.Root variant="destructive">
				<Alert.Title>Source control could not be reached</Alert.Title>
				<Alert.Description>{failureMessage({ kind: "unavailable" })}</Alert.Description>
			</Alert.Root>
		{:else}
			{#if view.connection.authKind === "app"}
				<Alert.Root variant="muted">
					<Alert.Title>Deliveries arrive through the application</Alert.Title>
					<Alert.Description>
						The application has one webhook for everything it is installed on, so this repository
						needs none of its own. Changes are noticed at once.
					</Alert.Description>
				</Alert.Root>
			{:else if !view.repository.hookInstalled && !view.repository.webhooksDisabled}
				<Alert.Root>
					<TriangleAlert aria-hidden="true" />
					<Alert.Title>The webhook is not installed</Alert.Title>
					<Alert.Description>
						Norn could not install it — the token may not administer this repository. The sweep
						keeps trying, and until then changes are noticed on its schedule rather than at once.
					</Alert.Description>
				</Alert.Root>
			{/if}

			{#if shown}
				<Alert.Root variant="destructive">
					<Alert.Title>Couldn’t update the repository</Alert.Title>
					<Alert.Description>{failureDetail || failureMessage(shown)}</Alert.Description>
				</Alert.Root>
			{/if}

			<SectionPanel>
				<Heading>Routes</Heading>
				<SupportingText>
					A route narrows which team the changes under a path belong to. The longest matching path
					wins, and a route with no path is where everything else goes.
				</SupportingText>

				{#if view.routes.length === 0}
					<SupportingText>
						No route narrows this repository, so a change here can link an issue on any team. Add
						one only to restrict it — once a route exists, changes whose paths match none of them
						link nothing.
					</SupportingText>
				{:else}
					<ul class="flex flex-col divide-y divide-line-subtle">
						{#each view.routes as route (route.id)}
							<li class="flex items-center justify-between gap-3 py-2">
								<div class="grid min-w-0 flex-1 gap-1 sm:grid-cols-2 sm:items-baseline sm:gap-4">
									<span class="font-mono text-xs wrap-anywhere text-ink-900">{routeLabel(route)}</span>
									<span class="truncate text-sm text-muted-foreground">{teamName(route.teamId)}</span>
								</div>
								<Button
									variant="secondary"
									onclick={() => removeRoute(route.id)}
									disabled={removing === route.id}
								>
									{removing === route.id ? "Removing…" : "Remove"}
								</Button>
							</li>
						{/each}
					</ul>
				{/if}

				<form method="POST" use:routeEnhance class="flex flex-col gap-4 border-t border-line-subtle pt-4">
					<Form.Field form={routeForm} name="teamId">
						<Form.Control>
							{#snippet children({ props })}
								<Form.Label>Team</Form.Label>
								<NativeSelect.Root
									{...props}
									bind:value={$routeFields.teamId}
								>
									<NativeSelect.Option value="">Choose a team</NativeSelect.Option>
									{#each data.teams as team (team.id)}
										<NativeSelect.Option value={team.id}>{team.key} · {team.name}</NativeSelect.Option>
									{/each}
								</NativeSelect.Root>
							{/snippet}
						</Form.Control>
						<Form.FieldErrors />
					</Form.Field>

					<Form.Field form={routeForm} name="pathPrefix">
						<Form.Control>
							{#snippet children({ props })}
								<Form.Label>Path</Form.Label>
								<Input
									{...props}
									bind:value={$routeFields.pathPrefix}
									placeholder="services/api — leave empty for everything else"
								/>
							{/snippet}
						</Form.Control>
						<Form.Description>
							Matching is by whole path segment, so “api” owns “api/main.go” and leaves
							“apiary/main.go” to whoever owns that.
						</Form.Description>
						<Form.FieldErrors />
					</Form.Field>

					<div class="flex flex-wrap gap-2">
						<Button type="submit" disabled={$routing}>
							{$routing ? "Adding…" : "Add a route"}
						</Button>
					</div>
				</form>
			</SectionPanel>

			<SectionPanel>
				<Heading>Which way work flows</Heading>
				<SupportingText>
					A repository set one way is never touched the other. This is the promise that Norn
					leaves a forge alone when it was told to.
				</SupportingText>
				<div class="flex items-start gap-2.5">
					<Checkbox
						id="webhooks-disabled"
						checked={view.repository.webhooksDisabled ?? false}
						disabled={savingDirection}
						onCheckedChange={(checked) => setPolling(checked === true)}
					/>
					<div class="flex flex-col gap-0.5">
						<Label for="webhooks-disabled">This forge cannot reach Norn</Label>
						<SupportingText>
							Read this repository on a schedule instead of waiting to be told. Norn stops
							installing and repairing a webhook here, and changes are noticed at the interval
							below rather than at once.
						</SupportingText>
					</div>
				</div>

				<div class="flex flex-col gap-1">
					<Label for="sync-direction">Direction</Label>
					<NativeSelect.Root
						id="sync-direction"
						value={view.repository.syncDirection ?? "both"}
						onchange={(event) => setDirection(event.currentTarget.value as MirrorDirection)}
						disabled={savingDirection}
						class="max-w-md"
					>
						{#each directionOrder as option (option)}
							<NativeSelect.Option value={option}>{directionLabel(option)}</NativeSelect.Option>
						{/each}
					</NativeSelect.Root>
				</div>
			</SectionPanel>

			<SectionPanel>
				<Heading>
					What Norn leaves on a change
				</Heading>
				<SupportingText>
					A change that resolves an issue is answered once with a link to it and its title.
				</SupportingText>
				<div class="flex items-start gap-2.5">
					<Checkbox
						id="announce-description"
						checked={view.repository.announceDescription ?? false}
						disabled={savingAnnounce}
						onCheckedChange={(checked) => setAnnounceDescription(checked === true)}
					/>
					<div class="flex flex-col gap-0.5">
						<Label for="announce-description">Carry the issue description too</Label>
						<SupportingText>
							The description as it stood when the change arrived, whole. It is written once and
							never rewritten, so a description edited later stays in Norn alone.
						</SupportingText>
					</div>
				</div>
			</SectionPanel>

			<SectionPanel>
				<Heading>What the platform sent</Heading>

				{#if view.deliveries.length === 0}
					<SupportingText>
						Nothing has arrived yet. Push a branch naming an issue and it appears here.
					</SupportingText>
				{:else}
					<ul class="flex flex-col gap-3">
						{#each view.deliveries as delivery (delivery.id)}
							<li class="flex flex-col gap-0.5">
								<div class="flex flex-wrap items-baseline justify-between gap-2">
									<p class="text-sm text-ink-900">{delivery.event}</p>
									<SupportingText size="caption">
										{onDateAndTime(delivery.receivedAt, timezone)}
									</SupportingText>
								</div>
								<SupportingText>
									{deliveryOutcomeLabel(delivery)}{#if delivery.detail}
										 — {delivery.detail}{/if}
								</SupportingText>
							</li>
						{/each}
					</ul>
				{/if}
			</SectionPanel>

			<SectionPanel tone="danger">
				<Heading>Disconnect this repository</Heading>
				<SupportingText>
					{view.connection.authKind === "app"
						? "Its routes go with it."
						: "Its webhook is removed and its routes go with it."} Links and mirrors already on issues
					stay exactly as readable. The credential itself is untouched.
				</SupportingText>

				{#if confirmingRemove}
					<div class="flex flex-wrap gap-2">
						<Button variant="destructive" onclick={disconnect} disabled={disconnecting}>
							{disconnecting ? "Disconnecting…" : "Yes, disconnect"}
						</Button>
						<Button
							variant="secondary"
							onclick={() => (confirmingRemove = false)}
							disabled={disconnecting}
						>
							Keep it
						</Button>
					</div>
				{:else}
					<Button variant="secondary" onclick={() => (confirmingRemove = true)} class="self-start">
						Disconnect
					</Button>
				{/if}
			</SectionPanel>
		{/if}
	</SettingsBody>
</div>
