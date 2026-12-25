<script lang="ts">
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { attempt, outcomeLine, unknownLine, type Outcome } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { pollWhileVisible } from "#lib/api/polling.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { showFailure, showSuccess } from "#lib/toast/toasts.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { superForm } from "sveltekit-superforms";
	import { zod4Client } from "sveltekit-superforms/adapters";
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
		failureMessage,
		providerLabel,
		refusalLine,
		routeLabel,
		sourceControlConnectionPath,
		sourceControlPath,
		type MirrorDirection,
		type SourceControlRepository,
		type SourceControlRepositoryView,
		type SourceControlRoute,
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

	const awaitedDeliveryMs = 15_000;

	let held = $state.raw<{ over: SourceControlRepositoryView; routes: SourceControlRoute[] } | null>(
		null
	);
	let routeFailure = $state<string | null>(null);
	let refusals = $state.raw<Record<string, string>>({});
	let confirming = $state(false);

	const refresh = () => invalidate(keys.page(page.route.id));
	const removing = new Pending();
	const edits = new SettingEdits<SourceControlRepository>(refresh);

	const loaded = $derived<SourceControlRepositoryView>(preview?.view ?? data.view);
	const view = $derived.by<SourceControlRepositoryView>(() => {
		if (loaded.kind !== "detail") return loaded;

		return {
			...loaded,
			repository: edits.over(loaded.repository),
			routes: held?.over === loaded ? held.routes : loaded.routes,
		};
	});
	const workspace = $derived(page.data.workspace);
	const timezone = $derived(page.data.session?.account?.timezone ?? "UTC");
	const shownRouteFailure = $derived(
		routeFailure ?? (preview?.failure ? failureMessage(preview.failure) : null)
	);
	const awaitingDelivery = $derived(
		!preview &&
			loaded.kind === "detail" &&
			!loaded.deliveriesUnavailable &&
			loaded.deliveries.length === 0
	);

	$effect(() => {
		if (awaitingDelivery) return pollWhileVisible(refresh, awaitedDeliveryMs);
	});

	const teamName = $derived((id: string) => {
		const team = data.teams.find((one) => one.id === id);

		return team ? `${team.key} · ${team.name}` : "A team you cannot see";
	});

	const lineOf = (outcome: Outcome<unknown>) =>
		outcomeLine(outcome, outcome.kind === "refused" ? refusalLine(outcome.problem) : "");

	function keepRoutes(routes: SourceControlRoute[]) {
		held = { over: loaded, routes };
		void refresh();
	}

	// svelte-ignore state_referenced_locally
	const routeForm = superForm(data.form, {
		validators: zod4Client(addRouteSchema),
		resetForm: true,
		invalidateAll: false,
		applyAction: "never",
		onSubmit: () => {
			routeFailure = null;
		},
		onUpdated: ({ form: answered }) => {
			const outcome = answered.message;

			if (outcome?.kind === "failed") routeFailure = outcome.line;
			if (outcome?.kind !== "done" || view.kind !== "detail") return;

			keepRoutes([outcome.value, ...view.routes]);
			showSuccess("Route added");
		},
		onError: () => {
			routeFailure = unknownLine;
		},
	});

	const { form: routeFields, enhance: routeEnhance, submitting: routing } = routeForm;

	async function restoreRoute({ repositoryId, teamId, pathPrefix }: SourceControlRoute) {
		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/source-control/repositories/{repositoryId}/routes", {
					params: { path: { workspaceId: workspace.id, repositoryId } },
					body: { teamId, pathPrefix: pathPrefix || undefined },
				}),
		});

		if (outcome.kind !== "done") showFailure(lineOf(outcome));
		else if (view.kind === "detail") keepRoutes([outcome.value, ...view.routes]);
	}

	async function removeRoute(route: SourceControlRoute) {
		refusals = { ...refusals, [route.id]: "" };

		await removing.once(route.id, async () => {
			const outcome = await attempt({
				run: () =>
					api.DELETE("/workspaces/{workspaceId}/source-control/routes/{routeId}", {
						params: { path: { workspaceId: workspace.id, routeId: route.id } },
					}),
			});

			if (outcome.kind !== "done") {
				refusals = { ...refusals, [route.id]: lineOf(outcome) };

				return;
			}

			if (view.kind === "detail") keepRoutes(view.routes.filter((one) => one.id !== route.id));

			showSuccess("Route removed", { action: "Undo", onaction: () => void restoreRoute(route) });
		});
	}

	function change(
		control: string,
		patch: Pick<
			Partial<SourceControlRepository>,
			"syncDirection" | "webhooksDisabled" | "announceDescription"
		>
	) {
		if (loaded.kind !== "detail") return;

		const { repository } = loaded;

		void edits.perform({
			control,
			loaded: () => (loaded.kind === "detail" ? loaded.repository : repository),
			change: (current) => ({ ...current, ...patch }),
			run: () =>
				api.PATCH("/workspaces/{workspaceId}/source-control/repositories/{repositoryId}", {
					params: { path: { workspaceId: workspace.id, repositoryId: repository.id } },
					body: patch,
				}),
			confirmed: (updated) => () => updated,
			refused: refusalLine,
		});
	}

	async function disconnect(): Promise<string | null> {
		if (view.kind !== "detail") return null;

		const { id, fullName } = view.repository;
		const outcome = await attempt({
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/source-control/repositories/{repositoryId}", {
					params: { path: { workspaceId: workspace.id, repositoryId: id } },
				}),
		});

		if (outcome.kind !== "done") return lineOf(outcome);

		await goto(sourceControlPath(workspace.slug));
		showSuccess(`${fullName} is disconnected`);

		return null;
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
			<LoadFailure resource="this repository" retry />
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

			<SectionPanel>
				<Heading>Routes</Heading>
				<SupportingText>
					A route narrows which team the changes under a path belong to. The longest matching path
					wins, and a route with no path is where everything else goes.
				</SupportingText>

				{#if view.routesUnavailable}
					<LoadFailure resource="its routes" retry />
				{:else if view.routes.length === 0}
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
									<ControlFailure line={refusals[route.id]} />
								</div>
								<Button
									variant="secondary"
									onclick={() => removeRoute(route)}
									loading={removing.busy(route.id)}
									aria-label="Remove the route for {routeLabel(route)}"
								>
									Remove
								</Button>
							</li>
						{/each}
					</ul>
				{/if}

				<form method="POST" action="?/addRoute" use:routeEnhance class="flex flex-col gap-4 border-t border-line-subtle pt-4">
					<Form.Field form={routeForm} name="teamId">
						<Form.Control>
							{#snippet children({ props })}
								<Form.Label>Team</Form.Label>
								<NativeSelect.Root
									{...props}
									disabled={$routing}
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
									disabled={$routing}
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
						<Button type="submit" loading={$routing}>Add a route</Button>
					</div>
					<ControlFailure line={shownRouteFailure} />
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
						onCheckedChange={(checked) => change("webhooks", { webhooksDisabled: checked === true })}
					/>
					<div class="flex flex-col gap-0.5">
						<Label for="webhooks-disabled">This forge cannot reach Norn</Label>
						<SupportingText>
							Read this repository on a schedule instead of waiting to be told. Norn stops
							installing and repairing a webhook here, and changes are noticed at the interval
							below rather than at once.
						</SupportingText>
						<ControlFailure line={edits.failure("webhooks")} />
					</div>
				</div>

				<div class="flex flex-col gap-1">
					<Label for="sync-direction">Direction</Label>
					<NativeSelect.Root
						id="sync-direction"
						value={view.repository.syncDirection ?? "both"}
						onchange={(event) =>
							change("direction", { syncDirection: event.currentTarget.value as MirrorDirection })}
						class="max-w-md"
					>
						{#each directionOrder as option (option)}
							<NativeSelect.Option value={option}>{directionLabel(option)}</NativeSelect.Option>
						{/each}
					</NativeSelect.Root>
					<ControlFailure line={edits.failure("direction")} />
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
						onCheckedChange={(checked) => change("announce", { announceDescription: checked === true })}
					/>
					<div class="flex flex-col gap-0.5">
						<Label for="announce-description">Carry the issue description too</Label>
						<SupportingText>
							The description as it stood when the change arrived, whole. It is written once and
							never rewritten, so a description edited later stays in Norn alone.
						</SupportingText>
						<ControlFailure line={edits.failure("announce")} />
					</div>
				</div>
			</SectionPanel>

			<SectionPanel>
				<Heading>What the platform sent</Heading>

				{#if view.deliveriesUnavailable}
					<LoadFailure resource="what the platform sent" retry />
				{:else if view.deliveries.length === 0}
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

				<Button variant="secondary" onclick={() => (confirming = true)} class="self-start">
					Disconnect
				</Button>
			</SectionPanel>
		{/if}
	</SettingsBody>
</div>

{#if view.kind === "detail"}
	<ConfirmDialog
		bind:open={confirming}
		title="Disconnect {view.repository.fullName}?"
		description="Its routes go with it and Norn stops watching it. Links and mirrors already on issues stay exactly as readable."
		action="Disconnect"
		onconfirm={disconnect}
	/>
{/if}
