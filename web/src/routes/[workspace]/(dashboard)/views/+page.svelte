<script lang="ts">
	import OrderMenu from "#lib/components/norn/order-menu.svelte";
	import Illustration from "#lib/components/norn/illustration.svelte";
	import { indexBody } from "#lib/components/norn/index-body.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Notice from "#lib/components/norn/notice.svelte";
	import Retry from "#lib/components/norn/retry.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { untrack } from "svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { keys } from "#lib/api/keys.js";
	import { page } from "$app/state";
	import { defaults, setError, setMessage, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import Bookmark from "@lucide/svelte/icons/bookmark";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { api } from "#lib/api/index.js";
	import { attempt, type ApiResult } from "#lib/api/attempt.js";
	import { Overlay } from "#lib/api/overlay.svelte.js";
	import { Turns } from "#lib/api/turns.js";
	import { listCursor } from "#lib/shortcuts/list-cursor.svelte.js";
	import { holdShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import { viewSchema } from "#lib/views/view-schema.js";
	import {
		arranged,
		listingFor,
		reordered,
		scopeOf,
		sharingLabels,
		sharingNotes,
		sharings,
		viewFailureMessage,
		viewPath,
		viewsOf,
		viewFailureOf,
		type SavedView,
		type ViewFailure,
		type ViewListing,
	} from "#lib/views/views.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { viewsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import { keepsFocus } from "#lib/keep-focus.js";
	import { showSuccess } from "#lib/toast/toasts.js";

	const formId = "saved-view-form";

	let { data }: PageProps = $props();

	const changes = new Overlay<SavedView[]>();
	const turns = new Turns();

	const preview = $derived(
		import.meta.env.DEV ? viewsPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	let refused = $state.raw<{ viewId: string; failure: ViewFailure } | null>(null);

	const slug = $derived(data.workspace.slug);

	const listing = $derived<ViewListing>(preview?.listing ?? listingFor(data.views && changes.over(data.views)));
	const views = $derived(viewsOf(listing));
	const teams = $derived(preview?.teams ?? data.teams ?? []);
	const working = $derived(preview?.working ?? "");

	const removalId = $derived(preview?.removing ?? page.url.searchParams.get("remove") ?? "");
	const removing = $derived(views.find((view) => view.id === removalId) ?? null);
	const editingId = $derived(preview?.editing ?? page.url.searchParams.get("edit") ?? "");
	const editing = $derived(views.find((view) => view.id === editingId) ?? null);

	const cursor = listCursor(() => ({
		rows: views,
		open: (view) => void goto(viewPath(slug, view)),
	}));

	holdShortcuts(() => Boolean(editing || removing));

	const form = superForm(defaults(zod4(viewSchema)), {
		id: formId,
		SPA: true,
		validators: zod4Client(viewSchema),
		resetForm: false,
		invalidateAll: false,
		onSubmit: () => {
			refused = null;
		},
		onUpdate: async ({ form: pending }) => {
			const view = editing;

			if (!pending.valid || !view) return;

			const outcome = await attempt({
				run: () =>
					api.PATCH("/workspaces/{workspaceId}/saved-views/{savedViewId}", {
						params: { path: { workspaceId: data.workspace.id, savedViewId: view.id } },
						body: {
							name: pending.data.name,
							sharing: pending.data.sharing,
							...(pending.data.sharing === "team" ? { teamId: pending.data.teamId } : {}),
						},
					}),
			});

			if (outcome.kind !== "done") {
				const failed = viewFailureOf(outcome);

				if (failed.kind === "team_required") {
					setError(pending, "teamId", viewFailureMessage(failed));
				} else {
					setMessage(pending, failed);
				}

				return;
			}

			const saved = outcome.value;

			keep((held) => held.map((each) => (each.id === saved.id ? saved : each)));
			showSuccess(`${saved.name} was saved.`);
			await closePanels();
		},
	});

	const { form: formData, enhance, submitting, message } = form;

	const homeless = $derived(
		refused !== null && !views.some((view) => view.id === refused?.viewId)
	);
	const failure = $derived<ViewFailure | null>(
		preview?.failure ?? (homeless ? (refused?.failure ?? null) : null)
	);
	const busy = $derived(working !== "" || $submitting);

	function clearFailure() {
		refused = null;
		message.set(undefined);
	}

	function withoutPanels(): URL {
		const next = new URL(page.url.href);

		next.searchParams.delete("remove");
		next.searchParams.delete("edit");

		return next;
	}

	async function closePanels() {
		clearFailure();

		await goto(withoutPanels(), { replace: true, reset: false });
	}

	function panelHref(key: "remove" | "edit", view: SavedView): string {
		const next = new URL(page.url.href);
		next.searchParams.delete(key === "remove" ? "edit" : "remove");
		next.searchParams.set(key, view.id);

		return `${next.pathname}${next.search}`;
	}

	const openedId = $derived(editing?.id ?? "");
	let filledId = "";

	$effect(() => {
		if (editingId === "") filledId = "";
		if (openedId === "" || openedId === filledId) return;

		filledId = openedId;
		untrack(fill);
	});

	function fill() {
		if (!editing) return;

		const { name, sharing, teamId } = editing;

		formData.set({ name, sharing, teamId: teamId ?? "" }, { taint: false });
	}

	function keep(change: (views: SavedView[]) => SavedView[]) {
		changes.settle(changes.begin(change), data.views);
		void invalidate(keys.views(data.workspace.id));
	}

	async function perform(
		viewId: string,
		change: (views: SavedView[]) => SavedView[],
		run: () => Promise<ApiResult<unknown>>
	): Promise<boolean> {
		const id = changes.begin(change);
		const outcome = await turns.take("views", () => attempt({ run }));

		if (outcome.kind !== "done") {
			changes.drop(id);
			refused = { viewId, failure: viewFailureOf(outcome) };

			return false;
		}

		changes.settle(id, data.views);
		void invalidate(keys.views(data.workspace.id));

		return true;
	}

	async function confirmRemoval() {
		const view = removing;

		if (!view) return;

		clearFailure();

		const removed = perform(
			view.id,
			(held) => held.filter((each) => each.id !== view.id),
			() =>
				api.DELETE("/workspaces/{workspaceId}/saved-views/{savedViewId}", {
					params: {
						path: { workspaceId: data.workspace.id, savedViewId: view.id },
						query: { acknowledgedSharing: view.sharing },
					},
				})
		);

		await goto(withoutPanels(), { replace: true, reset: false });

		if (await removed) showSuccess(`${view.name} was removed.`);
	}

	async function move(view: SavedView, delta: number) {
		const savedViewIds = reordered(views, view.id, delta);

		if (savedViewIds.every((id, index) => id === views[index].id)) return;

		clearFailure();

		await perform(
			view.id,
			(held) => arranged(held, savedViewIds),
			() =>
				api.PUT("/workspaces/{workspaceId}/saved-views/order", {
					params: { path: { workspaceId: data.workspace.id } },
					body: { savedViewIds },
				})
		);
	}

	function removalCopy(view: SavedView): string {
		switch (view.sharing) {
			case "team":
				return `${view.name} is shared with ${view.teamName ?? "a team"}. Removing it takes it off the sidebar for everyone on that team.`;
			case "workspace":
				return `${view.name} is shared with everyone in ${data.workspace.name}. Removing it takes it off their sidebar too.`;
			default:
				return `Remove ${view.name}? It is only yours, so nothing else changes.`;
		}
	}

	function removalLabel(view: SavedView): string {
		switch (view.sharing) {
			case "team":
				return `Remove for ${view.teamName ?? "the team"}`;
			case "workspace":
				return "Remove for everyone";
			default:
				return "Remove view";
		}
	}
</script>

<svelte:head><title>Views · {data.workspace.name} · Norn</title></svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	<div class="flex-none border-b border-line-default">
		<PageBar>
			<Bookmark class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
			<Heading as="h1" class="shrink-0">Views</Heading>
		</PageBar>
	</div>

	<div class="flex-1 overflow-auto">
		<div
			class={indexBody({ layout: "collection" })}
			{@attach keepsFocus}
		>

			{#if failure}
				<Notice variant="destructive" title="Couldn’t update the saved view">
					{viewFailureMessage(failure)}
				</Notice>
			{/if}

			{#if listing.kind === "loading"}
				<Skeleton class="h-40" aria-busy="true" />
			{:else if listing.kind === "unavailable"}
				<div class="flex flex-col items-start gap-3">
					<SupportingText>
						We could not load your saved views. Nothing changed &mdash; wait a moment and try again.
					</SupportingText>
					<Retry source={keys.views(data.workspace.id)} />
				</div>
			{:else if listing.kind === "empty"}
				<div class="flex flex-col items-center gap-3 py-10 text-center">
					<Illustration subject="spool" />
					<Heading size="title">No saved views yet</Heading>
					<p class="max-w-100 text-md leading-normal text-muted-foreground text-pretty">
						Set up the issues screen the way you want it &mdash; a team, a tab, a grouping &mdash;
						then save it. Keep it to yourself, or share it with a team so everyone opens the same
						question through their own permissions.
					</p>
					<div>
						<Button href={workspacePath(slug, "/issues")} variant="secondary" size="sm">
							Go to issues
						</Button>
					</div>
				</div>
			{:else}
				<ul class="flex flex-col divide-y divide-line-subtle rounded-lg border border-line-default">
					{#each views as view, index (view.id)}
						<li class="cursor-row flex flex-col motion-row hover:bg-accent" {...cursor.props(view)}>
							<div class="grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-0.5 px-4 py-2.5 sm:grid-cols-[minmax(0,1fr)_auto_auto]">
								<a
									href={viewPath(slug, view)}
									class="min-w-0 flex-[1_1_140px] truncate text-issue font-medium text-foreground hover:text-link"
								>
									{view.name}
								</a>
								<span class="truncate caption text-ink-600">
									{scopeOf(view)}
									{#if !view.editable} · {view.createdByName ?? "Someone else"}{/if}
								</span>
								<div class="max-sm:col-start-2 max-sm:row-span-2 max-sm:row-start-1">
									{#snippet edit()}
										<DropdownMenu.Item>
											{#snippet child({ props })}
												<a {...props} href={panelHref("edit", view)}>Edit</a>
											{/snippet}
										</DropdownMenu.Item>
									{/snippet}
									{#snippet removeView()}
										<DropdownMenu.Item variant="destructive">
											{#snippet child({ props })}
												<a {...props} href={panelHref("remove", view)}>Remove</a>
											{/snippet}
										</DropdownMenu.Item>
									{/snippet}
									<OrderMenu
										name={view.name}
										{index}
										total={views.length}
										disabled={busy}
										onmove={(delta) => move(view, delta)}
										edit={view.editable ? edit : undefined}
										remove={view.editable ? removeView : undefined}
									/>
								</div>
							</div>

							{#if refused?.viewId === view.id}
								<div class="px-4 pb-3">
									<Notice variant="destructive" title="Couldn’t update the saved view">
										{viewFailureMessage(refused.failure)}
									</Notice>
								</div>
							{/if}

							{#if editing?.id === view.id}
								<div class="flex flex-col gap-4 border-t border-line-subtle bg-paper-2 px-3 py-4">
									<form method="POST" id={formId} use:enhance class="flex flex-col gap-4">
										{#if $message}
											<Notice variant="destructive" title="Couldn’t update the saved view">
												{viewFailureMessage($message)}
											</Notice>
										{/if}
										<Form.Field {form} name="name">
											<Form.Control>
												{#snippet children({ props })}
													<Form.Label>Name</Form.Label>
													<Input {...props} disabled={busy} bind:value={$formData.name} />
												{/snippet}
											</Form.Control>
											<Form.FieldErrors />
										</Form.Field>

										<Form.Field {form} name="sharing">
											<Form.Control>
												{#snippet children({ props })}
													<Form.Label>Who sees it</Form.Label>
													<Select.Root
														type="single"
														name={props.name}
														bind:value={$formData.sharing}
														disabled={busy}
													>
														<Select.Trigger {...props}>
															{sharingLabels[$formData.sharing]}
														</Select.Trigger>
														<Select.Content>
															{#each sharings as sharing (sharing)}
																<Select.Item value={sharing} label={sharingLabels[sharing]}>
																	{sharingLabels[sharing]}
																</Select.Item>
															{/each}
														</Select.Content>
													</Select.Root>
												{/snippet}
											</Form.Control>
											<Form.Description>{sharingNotes[$formData.sharing]}</Form.Description>
											<Form.FieldErrors />
										</Form.Field>

										{#if $formData.sharing === "team"}
											<Form.Field {form} name="teamId">
												<Form.Control>
													{#snippet children({ props })}
														<Form.Label>Team</Form.Label>
														<Select.Root
															type="single"
															name={props.name}
															bind:value={$formData.teamId}
															disabled={busy}
														>
															<Select.Trigger {...props}>
																{teams.find((team) => team.id === $formData.teamId)?.name ??
																	"Choose a team"}
															</Select.Trigger>
															<Select.Content>
																{#each teams as team (team.id)}
																	<Select.Item value={team.id} label={team.name}>
																		{team.name}
																	</Select.Item>
																{/each}
															</Select.Content>
														</Select.Root>
													{/snippet}
												</Form.Control>
												<Form.FieldErrors />
											</Form.Field>
										{/if}
									</form>
									<div class="flex flex-wrap gap-2">
										<Button type="submit" form={formId} size="sm" loading={$submitting} disabled={busy}>
											{$submitting ? "Saving" : "Save changes"}
										</Button>
										<Button variant="secondary" size="sm" disabled={busy} onclick={closePanels}>
											Cancel
										</Button>
									</div>
								</div>
							{/if}

							{#if removing?.id === view.id}
								<div class="flex flex-col gap-3 border-t border-line-subtle bg-paper-2 px-3 py-4">
									<p class="text-md leading-normal text-ink-900 text-pretty">
										{removalCopy(view)}
									</p>
									<div class="flex flex-wrap gap-2">
										<Button
											variant="destructive"
											size="sm"
											disabled={busy}
											onclick={confirmRemoval}
										>
											{working === view.id ? "Removing" : removalLabel(view)}
										</Button>
										<Button variant="secondary" size="sm" disabled={busy} onclick={closePanels}>
											Keep it
										</Button>
									</div>
								</div>
							{/if}
						</li>
					{/each}
				</ul>

				<SupportingText>
					This order is yours alone. Rearranging a shared view here never moves it in anyone else's
					sidebar.
				</SupportingText>
			{/if}
		</div>
	</div>

	<ShortcutBar ids={["cursor-down", "cursor-open", "issue-new", "search", "help"]} />
</div>
