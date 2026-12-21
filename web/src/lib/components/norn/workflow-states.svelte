<script lang="ts">
	import OrderMenu from "#lib/components/norn/order-menu.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto, invalidate } from "$app/navigation";
	import { keys } from "#lib/api/keys.js";
	import { page } from "$app/state";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import StatusIcon from "./status-icon.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { api } from "#lib/api/index.js";
	import {
		categoryHints,
		categoryLabels,
		conflictFailure,
		removalBlocker,
		reordered,
		stateCategories,
		stateFailureMessage,
		statesOf,
		type StateCategory,
		type StateFailure,
		type StateList,
		type WorkflowState,
	} from "#lib/team/states.js";
	import { workflowStateSchema } from "#lib/team/workflow-state-schema.js";
	import type { Team } from "#lib/team/teams.js";
	import { showSuccess } from "#lib/toast/toasts.js";

	const formId = "workflow-state-form";

	let {
		workspaceId,
		team,
		list,
		locked = false,
	}: { workspaceId: string; team: Team; list: StateList; locked?: boolean } = $props();


	let submitted = $state<WorkflowState[] | null>(null);
	let failure = $state<StateFailure | null>(null);
	let editingId = $state("");
	let working = $state("");
	let removing = $state(false);
	let reassignTo = $state("");
	let composing = $state(false);

	const states = $derived(submitted ?? statesOf(list));
	const removalId = $derived(page.url.searchParams.get("remove") ?? "");
	const removalState = $derived(states.find((state) => state.id === removalId) ?? null);
	const blocker = $derived(removalState ? removalBlocker(states, removalState) : null);
	const alternatives = $derived(states.filter((state) => state.id !== removalId));
	const editing = $derived(states.find((state) => state.id === editingId) ?? null);

	const form = superForm(defaults(zod4(workflowStateSchema)), {
		id: formId,
		SPA: true,
		validators: zod4Client(workflowStateSchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: false,
		onUpdate: async ({ form: pendingForm }) => {
			if (!pendingForm.valid) return;

			failure = null;
			const body = { name: pendingForm.data.name, category: pendingForm.data.category };

			try {
				const result = editing
					? await api.PATCH("/workspaces/{workspaceId}/teams/{teamId}/states/{stateId}", {
							params: { path: { workspaceId, teamId: team.id, stateId: editing.id } },
							body,
						})
					: await api.POST("/workspaces/{workspaceId}/teams/{teamId}/states", {
							params: { path: { workspaceId, teamId: team.id } },
							body,
						});

				if (result.data) {
					showSuccess(editing
						? `${result.data.name} was saved.`
						: `${result.data.name} was added.`);
					stopEditing();
					await refresh();

					return;
				}

				const problem = result.error;

				if (problem && "code" in problem && typeof problem.code === "string") {
					const conflict = conflictFailure(problem.code, editing ?? states[0]);

					if (conflict?.kind === "name_taken") {
						setError(pendingForm, "name", stateFailureMessage(conflict));

						return;
					}

					if (conflict) {
						failure = conflict;

						return;
					}
				}

				if (problem?.status === 403) {
					failure = { kind: "forbidden" };

					return;
				}

				failure = { kind: "unavailable" };
			} catch {
				failure = { kind: "unavailable" };
			}
		},
	});
	const { form: formData, enhance, submitting } = form;

	const busy = $derived(locked || $submitting || working !== "" || removing);
	const opensLocked = $derived(locked || working !== "" || removing);

	async function refresh() {
		const { data } = await api.GET("/workspaces/{workspaceId}/teams/{teamId}/states", {
			params: { path: { workspaceId, teamId: team.id } },
		});

		if (data) submitted = data;

		await invalidate(keys.page(page.route.id));
	}

	function startEditing(state: WorkflowState) {
		editingId = state.id;
		failure = null;
		formData.set({ name: state.name, category: state.category }, { taint: false });
		composing = true;
	}

	function startAdding() {
		editingId = "";
		failure = null;
		formData.set({ name: "", category: "not_started" }, { taint: false });
		composing = true;
	}

	function stopEditing() {
		composing = false;
		editingId = "";
		formData.set({ name: "", category: "not_started" }, { taint: false });
	}

	async function move(state: WorkflowState, delta: number) {
		const stateIds = reordered(states, state.id, delta);
		if (stateIds.every((id, index) => id === states[index].id)) return;

		working = state.id;
		failure = null;

		try {
			const { data, error } = await api.PUT(
				"/workspaces/{workspaceId}/teams/{teamId}/states/order",
				{ params: { path: { workspaceId, teamId: team.id } }, body: { stateIds } }
			);

			if (data) {
				submitted = data;
				showSuccess(`${state.name} moved to position ${stateIds.indexOf(state.id) + 1} of ${stateIds.length}.`);
				await invalidate(keys.page(page.route.id));

				return;
			}

			failure = error?.status === 403 ? { kind: "forbidden" } : { kind: "unavailable" };
		} catch {
			failure = { kind: "unavailable" };
		} finally {
			working = "";
		}
	}

	async function promote(state: WorkflowState, role: "default" | "completion") {
		working = state.id;
		failure = null;

		try {
			const path = { workspaceId, teamId: team.id, stateId: state.id };
			const { data, error } =
				role === "default"
					? await api.POST(
							"/workspaces/{workspaceId}/teams/{teamId}/states/{stateId}/default",
							{ params: { path } }
						)
					: await api.POST(
							"/workspaces/{workspaceId}/teams/{teamId}/states/{stateId}/completion",
							{ params: { path } }
						);

			if (data) {
				submitted = data;
				showSuccess(
					role === "default"
						? `New issues now start in ${state.name}.`
						: `${state.name} now counts as finished.`
				);
				await invalidate(keys.page(page.route.id));

				return;
			}

			if (error && "code" in error && typeof error.code === "string") {
				const conflict = conflictFailure(error.code, state);

				if (conflict) {
					failure = conflict;

					return;
				}
			}

			failure = error?.status === 403 ? { kind: "forbidden" } : { kind: "unavailable" };
		} catch {
			failure = { kind: "unavailable" };
		} finally {
			working = "";
		}
	}

	function removeHref(state: WorkflowState): string {
		const next = new URL(page.url.href);
		next.searchParams.set("remove", state.id);

		return `${next.pathname}${next.search}`;
	}

	async function closeRemoval() {
		const next = new URL(page.url.href);
		next.searchParams.delete("remove");
		reassignTo = "";

		await goto(next, { replace: true, reset: false });
	}

	async function confirmRemoval() {
		if (!removalState || !reassignTo) return;

		removing = true;
		failure = null;

		try {
			const { error } = await api.DELETE(
				"/workspaces/{workspaceId}/teams/{teamId}/states/{stateId}",
				{
					params: {
						path: { workspaceId, teamId: team.id, stateId: removalState.id },
						query: { replacementStateId: reassignTo },
					},
				}
			);

			if (error) {
				if ("code" in error && typeof error.code === "string") {
					const conflict = conflictFailure(error.code, removalState);

					if (conflict) {
						failure = conflict;

						return;
					}
				}

				failure = error.status === 403 ? { kind: "forbidden" } : { kind: "unavailable" };

				return;
			}

			const target = states.find((state) => state.id === reassignTo);
			showSuccess(`${removalState.name} was removed. Its issues moved to ${target?.name ?? "another state"}.`);
			await closeRemoval();
			await refresh();
		} catch {
			failure = { kind: "unavailable" };
		} finally {
			removing = false;
		}
	}
</script>

<section class="flex flex-col gap-4">
	<div class="flex flex-col gap-1">
		<Heading size="label">States</Heading>
		<SupportingText>
			The steps an issue moves through in {team.name}. Name them however this team talks; the four
			categories are what let progress add up across teams that use different words.
		</SupportingText>
	</div>

	{#if failure && !composing}
		<Notice variant="destructive" title="Couldn’t update workflow states">
			{stateFailureMessage(failure)}
		</Notice>
	{/if}

	{#if list.kind === "loading"}
		<Skeleton class="h-40" aria-busy="true" />
	{:else if list.kind === "unavailable"}
		<SupportingText>
			We could not load this team's states.
		</SupportingText>
	{:else}
		<ol class="flex flex-col rounded-lg border border-line-default">
			{#each states as state, index (state.id)}
				{@const blocked = removalBlocker(states, state)}
				<li class="flex flex-col border-b border-line-subtle last:border-b-0">
					<div class="flex items-center gap-2 px-3 py-1.5">
						<StatusIcon category={state.category} name={state.name} />
						<span class="min-w-0 flex-1 truncate text-md text-ink-900">{state.name}</span>

						{#if state.isDefault}
							<span
								class="shrink-0 rounded-sm bg-paper-2 px-1.5 py-0.5 text-xs font-medium text-ink-600"
							>
								Default
							</span>
						{/if}
						{#if state.isCompletion}
							<span
								class="shrink-0 rounded-sm bg-paper-2 px-1.5 py-0.5 text-xs font-medium text-ink-600"
							>
								Completion
							</span>
						{/if}

						<span class="shrink-0 text-sm text-muted-foreground max-sm:sr-only">
							{categoryLabels[state.category]}
						</span>

						<OrderMenu
							name={state.name}
							{index}
							total={states.length}
							disabled={busy}
							onmove={(delta) => move(state, delta)}
						>
							{#snippet edit()}
								<DropdownMenu.Item disabled={opensLocked} onSelect={() => startEditing(state)}>Edit</DropdownMenu.Item>
								{#if !state.isDefault}
									<DropdownMenu.Item onSelect={() => promote(state, "default")}>Start new issues here</DropdownMenu.Item>
								{/if}
								{#if !state.isCompletion && state.category === "complete"}
									<DropdownMenu.Item onSelect={() => promote(state, "completion")}>Count this as finished</DropdownMenu.Item>
								{/if}
							{/snippet}
							{#snippet remove()}
								<DropdownMenu.Item variant="destructive" disabled={blocked !== null} title={blocked ? stateFailureMessage(blocked) : undefined}>
									{#snippet child({ props })}
										<a {...props} href={blocked ? undefined : removeHref(state)}>
											Remove
											{#if blocked}
												<span class="sr-only">{stateFailureMessage(blocked)}</span>
											{/if}
										</a>
									{/snippet}
								</DropdownMenu.Item>
							{/snippet}
						</OrderMenu>
					</div>

					{#if removalId === state.id}
						<div class="flex flex-col gap-3 border-t border-line-subtle bg-paper-1 px-3 py-3">
							{#if blocker}
								<SupportingText>
									{stateFailureMessage(blocker)}
								</SupportingText>
								<div>
									<Button variant="secondary" size="sm" onclick={closeRemoval}>Close</Button>
								</div>
							{:else}
								<div class="flex flex-col gap-1">
									<span class="text-sm font-medium text-ink-900">
										Remove {state.name}
									</span>
									<SupportingText>
										Choose where its issues go. Every issue in {state.name} moves there, and what
										already happened to them stays in their history.
									</SupportingText>
								</div>

								<Select.Root
									type="single"
									value={reassignTo}
									disabled={removing}
									onValueChange={(value) => (reassignTo = value)}
								>
									<Select.Trigger aria-label="Move issues to">
										{alternatives.find((candidate) => candidate.id === reassignTo)?.name ??
											"Choose a state"}
									</Select.Trigger>
									<Select.Content>
										{#each alternatives as candidate (candidate.id)}
											<Select.Item value={candidate.id} label={candidate.name}>
												{candidate.name}
											</Select.Item>
										{/each}
									</Select.Content>
								</Select.Root>

								<div class="flex gap-2">
									<Button
										variant="destructive"
										size="sm"
										disabled={removing || !reassignTo}
										onclick={confirmRemoval}
									>
										{removing ? "Removing" : "Remove and move issues"}
									</Button>
									<Button variant="secondary" size="sm" disabled={removing} onclick={closeRemoval}>
										Keep it
									</Button>
								</div>
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ol>

		<div>
			<Button variant="secondary" disabled={opensLocked} onclick={startAdding}>
				<Chisel name="add" />
				Add a state
			</Button>
		</div>
	{/if}
</section>

<Dialog.Root
	bind:open={composing}
	onOpenChange={(open) => {
		if (!open) stopEditing();
	}}
>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{editing ? `Edit ${editing.name}` : "Add a state"}</Dialog.Title>
			<Dialog.Description>
				{editing
					? "Rename it, or say which of the four categories it belongs to."
					: `A new step for issues in ${team.name}. It is added after the last state.`}
			</Dialog.Description>
		</Dialog.Header>

		{#if failure}
			<Notice variant="destructive" title="Couldn’t update workflow states">
				{stateFailureMessage(failure)}
			</Notice>
		{/if}

		<form id={formId} method="POST" use:enhance class="flex flex-col gap-4">
			<Form.Field {form} name="name">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Name</Form.Label>
						<Input
							{...props}
							disabled={$submitting}
							placeholder="Ready for review"
							bind:value={$formData.name}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Field {form} name="category">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>Category</Form.Label>
						<Select.Root
							type="single"
							value={$formData.category}
							disabled={$submitting}
							onValueChange={(value) => ($formData.category = value as StateCategory)}
						>
							<Select.Trigger {...props}>{categoryLabels[$formData.category]}</Select.Trigger>
							<Select.Content>
								{#each stateCategories as category (category)}
									<Select.Item value={category} label={categoryLabels[category]}>
										{categoryLabels[category]}
									</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					{/snippet}
				</Form.Control>
				<Form.Description>
					{categoryHints[$formData.category]}
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
		</form>

		<Dialog.Footer>
			<Button variant="secondary" disabled={$submitting} onclick={stopEditing}>Cancel</Button>
			<Button type="submit" form={formId} disabled={$submitting}>
				{$submitting ? "Saving" : editing ? "Save state" : "Add state"}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
