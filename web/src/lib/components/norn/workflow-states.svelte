<script lang="ts">
	import OrderMenu from "#lib/components/norn/order-menu.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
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
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import {
		categoryHints,
		categoryLabels,
		inOrder,
		promoted,
		readStateFailure,
		removalBlocker,
		reordered,
		stateCategories,
		stateFailureMessage,
		statesOf,
		withStates,
		type StateCategory,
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


	const edits = new SettingEdits<StateList>(refresh);

	let editingId = $state("");
	let chosen = $state.raw<{ from: string; to: string } | null>(null);
	let composing = $state(false);
	let moved = $state("");

	const states = $derived(statesOf(edits.over(list)));
	const removalId = $derived(page.url.searchParams.get("remove") ?? "");
	const removalState = $derived(states.find((state) => state.id === removalId) ?? null);
	const blocker = $derived(removalState ? removalBlocker(states, removalState) : null);
	const reassignTo = $derived(chosen?.from === removalId ? chosen.to : "");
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

			const body = { name: pendingForm.data.name, category: pendingForm.data.category };
			const path = { workspaceId, teamId: team.id };
			const target = editing;

			const line = await edits.perform({
				control: "save",
				loaded: () => list,
				run: () =>
					target
						? api.PATCH("/workspaces/{workspaceId}/teams/{teamId}/states/{stateId}", {
								params: { path: { ...path, stateId: target.id } },
								body,
							})
						: api.POST("/workspaces/{workspaceId}/teams/{teamId}/states", {
								params: { path },
								body,
							}),
				confirmed: (saved) => (value) =>
					withStates(value, (states) =>
						target
							? states.map((state) => (state.id === saved.id ? saved : state))
							: [...states.filter((state) => state.id !== saved.id), saved]
					),
				refused: (problem) => stateFailureMessage(readStateFailure(problem, target ?? states[0])),
			});

			if (line === null) {
				showSuccess(target ? `${body.name} was saved.` : `${body.name} was added.`);
				stopEditing();

				return;
			}

			setError(pendingForm, line === stateFailureMessage({ kind: "name_taken" }) ? "name" : "", line);
		},
	});
	const { form: formData, enhance, errors, submitting, reset } = form;

	const removalOf = (stateId: string) => `remove:${stateId}`;
	const removing = $derived(edits.saving(removalOf(removalId)));

	async function refresh() {
		await Promise.all([
			invalidate(keys.page(page.route.id)),
			invalidate(keys.states(workspaceId)),
		]);
	}

	function startEditing(state: WorkflowState) {
		editingId = state.id;
		reset({ data: { name: state.name, category: state.category } });
		composing = true;
	}

	function startAdding() {
		editingId = "";
		reset({ data: { name: "", category: "not_started" } });
		composing = true;
	}

	function stopEditing() {
		composing = false;
	}

	async function move(state: WorkflowState, delta: number) {
		const stateIds = reordered(states, state.id, delta);
		if (stateIds.every((id, index) => id === states[index].id)) return;

		const line = await edits.perform({
			control: state.id,
			loaded: () => list,
			change: (value) => withStates(value, (states) => inOrder(states, stateIds)),
			run: (value) =>
				api.PUT("/workspaces/{workspaceId}/teams/{teamId}/states/order", {
					params: { path: { workspaceId, teamId: team.id } },
					body: { stateIds: statesOf(value).map((held) => held.id) },
				}),
			confirmed: (answer) => (value) => withStates(value, () => answer),
			refused: (problem) => stateFailureMessage(readStateFailure(problem)),
		});

		if (line === null) {
			moved = `${state.name} moved to position ${stateIds.indexOf(state.id) + 1} of ${stateIds.length}.`;
		}
	}

	async function promote(state: WorkflowState, role: "isDefault" | "isCompletion") {
		const params = { path: { workspaceId, teamId: team.id, stateId: state.id } };

		const line = await edits.perform({
			control: state.id,
			loaded: () => list,
			change: (value) => withStates(value, (states) => promoted(states, state.id, role)),
			run: () =>
				role === "isDefault"
					? api.POST("/workspaces/{workspaceId}/teams/{teamId}/states/{stateId}/default", { params })
					: api.POST("/workspaces/{workspaceId}/teams/{teamId}/states/{stateId}/completion", {
							params,
						}),
			confirmed: (answer) => (value) => withStates(value, () => answer),
			refused: (problem) => stateFailureMessage(readStateFailure(problem, state)),
		});

		if (line !== null) return;

		showSuccess(
			role === "isDefault"
				? `New issues now start in ${state.name}.`
				: `${state.name} now counts as finished.`
		);
	}

	function removeHref(state: WorkflowState): string {
		const next = new URL(page.url.href);
		next.searchParams.set("remove", state.id);

		return `${next.pathname}${next.search}`;
	}

	async function closeRemoval() {
		const next = new URL(page.url.href);
		next.searchParams.delete("remove");
		chosen = null;
		edits.forgive(removalOf(removalId));

		await goto(next, { replace: true, reset: false });
	}

	async function confirmRemoval() {
		const removed = removalState;
		const target = states.find((state) => state.id === reassignTo);

		if (!removed || !target || removing) return;

		const line = await edits.perform({
			control: removalOf(removed.id),
			loaded: () => list,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/teams/{teamId}/states/{stateId}", {
					params: {
						path: { workspaceId, teamId: team.id, stateId: removed.id },
						query: { replacementStateId: target.id },
					},
				}),
			confirmed: () => (value) =>
				withStates(value, (states) => states.filter((state) => state.id !== removed.id)),
			refused: (problem) => stateFailureMessage(readStateFailure(problem, removed)),
		});

		if (line !== null) return;

		showSuccess(`${removed.name} was removed. Its issues moved to ${target.name}.`);
		if (removalId === removed.id) await closeRemoval();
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

	<p class="sr-only" aria-live="polite">{moved}</p>

	{#if list.kind === "loading"}
		<Skeleton class="h-40" aria-busy="true" />
	{:else if list.kind === "unavailable"}
		<LoadFailure resource="this team’s states" retry />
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
							disabled={locked}
							onmove={(delta) => move(state, delta)}
						>
							{#snippet edit()}
								<DropdownMenu.Item onSelect={() => startEditing(state)}>Edit</DropdownMenu.Item>
								{#if !state.isDefault}
									<DropdownMenu.Item onSelect={() => promote(state, "isDefault")}>Start new issues here</DropdownMenu.Item>
								{/if}
								{#if !state.isCompletion && state.category === "complete"}
									<DropdownMenu.Item onSelect={() => promote(state, "isCompletion")}>Count this as finished</DropdownMenu.Item>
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

					{#if edits.failure(state.id)}
						<div class="px-3 pb-2">
							<ControlFailure line={edits.failure(state.id)} />
						</div>
					{/if}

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
									onValueChange={(value) => (chosen = { from: state.id, to: value })}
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
										disabled={!reassignTo}
										loading={removing}
										onclick={confirmRemoval}
									>
										Remove and move issues
									</Button>
									<Button variant="secondary" size="sm" disabled={removing} onclick={closeRemoval}>
										Keep it
									</Button>
								</div>
								<ControlFailure line={edits.failure(removalOf(state.id))} />
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ol>

		<div>
			<Button variant="secondary" disabled={locked} onclick={startAdding}>
				<Chisel name="add" />
				Add a state
			</Button>
		</div>
	{/if}
</section>

<Dialog.Root
	bind:open={
		() => composing,
		(open) => {
			if (open || !$submitting) composing = open;
		}
	}
>
	<Dialog.Content showCloseButton={!$submitting}>
		<Dialog.Header>
			<Dialog.Title>{editing ? `Edit ${editing.name}` : "Add a state"}</Dialog.Title>
			<Dialog.Description>
				{editing
					? "Rename it, or say which of the four categories it belongs to."
					: `A new step for issues in ${team.name}. It is added after the last state.`}
			</Dialog.Description>
		</Dialog.Header>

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

		<ControlFailure line={$errors._errors?.join(" ")} />

		<Dialog.Footer>
			<Button variant="secondary" disabled={$submitting} onclick={stopEditing}>Cancel</Button>
			<Button type="submit" form={formId} loading={$submitting}>
				{editing ? "Save state" : "Add state"}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
