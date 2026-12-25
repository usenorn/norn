<script lang="ts">
	import Chisel from "#lib/components/norn/chisel.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import { untrack } from "svelte";
	import { defaults, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import { page } from "$app/state";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine } from "#lib/api/attempt.js";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import Tag from "#lib/components/norn/tag.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import { runnersPath } from "#lib/runners/runners.js";
	import { agentsPath } from "./agents";
	import { entriesOf, type Choices } from "#lib/issues/choices.js";
	import { delegateIssueSchema, type DelegateIssueInput } from "./delegate-schema";
	import {
		delegationFailureMessage,
		readDelegationFailure,
		type IssueDelegation,
		type Member,
	} from "./delegation";

	let {
		open = $bindable(false),
		written = $bindable({ agentAccountId: "", brief: "" }),
		workspaceId,
		issueId,
		reference,
		agents: choices,
		ondelegated,
	}: {
		open?: boolean;
		written?: DelegateIssueInput;
		workspaceId: string;
		issueId: string;
		reference: string;
		agents: Choices<Member>;
		ondelegated: (delegation: IssueDelegation) => void;
	} = $props();

	const formId = "delegate-issue-form";

	let failure = $state<string | null>(null);

	const form = superForm(defaults(untrack(() => written), zod4(delegateIssueSchema)), {
		id: formId,
		SPA: true,
		validators: zod4Client(delegateIssueSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: entered }) => {
			if (!entered.valid) return;

			failure = null;

			const outcome = await attempt({
				run: () =>
					api.POST("/workspaces/{workspaceId}/issues/{issueId}/delegation", {
						params: { path: { workspaceId, issueId } },
						body: {
							agentAccountId: entered.data.agentAccountId,
							brief: entered.data.brief || undefined,
						},
					}),
			});

			if (outcome.kind !== "done") {
				failure = outcomeLine(
					outcome,
					delegationFailureMessage(
						readDelegationFailure(outcome.kind === "refused" ? outcome.problem : undefined)
					)
				);

				return;
			}

			entered.data = { agentAccountId: "", brief: "" };
			open = false;
			ondelegated(outcome.value);
		},
	});

	const { form: formData, enhance, submitting } = form;

	$effect(() => {
		written = { ...$formData };
	});

	const agents = $derived(entriesOf(choices));
	const chosen = $derived(agents.find((agent) => agent.accountId === $formData.agentAccountId));
	const mcpOnly = $derived(chosen !== undefined && !chosen.hasRunner);

	function nameOf(agent: Member): string {
		return agent.displayName || agent.email || "An agent";
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content variant="scrollable" class="sm:max-w-144">
		<Dialog.Header>
			<Dialog.Title>Hand {reference} to an agent</Dialog.Title>
			<Dialog.Description>
				Norn does not run anything itself. Delegating announces the work so whatever runs your
				agents can pick it up, and records who is holding it.
			</Dialog.Description>
		</Dialog.Header>

		{#if choices.kind === "loading"}
			<div class="flex min-h-24 flex-col gap-2" role="status" aria-label="Loading agents">
				<Skeleton class="h-4 w-16" />
				<Skeleton class="h-9 w-full" />
			</div>
		{:else if choices.kind === "unavailable"}
			<SupportingText size="body">
				The agents within reach of this issue could not be loaded. Close this and try again.
			</SupportingText>
			<Dialog.Footer>
				<Button variant="secondary" onclick={() => (open = false)}>Close</Button>
			</Dialog.Footer>
		{:else if agents.length === 0}
			<SupportingText size="body">
				No agent is within your reach on this issue. An agent reaches you when you registered
				it, when it is open to the whole workspace, or when it belongs to a project you are on
				and this issue belongs to that project.
			</SupportingText>
			<Button
				href={agentsPath(page.params.workspace ?? "")}
				variant="link"
				size="inline"
				class="w-fit"
			>
				Register an agent
			</Button>
			<Dialog.Footer>
				<Button variant="secondary" onclick={() => (open = false)}>Close</Button>
			</Dialog.Footer>
		{:else}
			<form method="POST" id={formId} use:enhance class="flex min-w-0 flex-col gap-4">
				<Form.Field {form} name="agentAccountId">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>Agent</Form.Label>
							<Select.Root
								type="single"
								value={$formData.agentAccountId}
								disabled={$submitting}
								onValueChange={(value) => ($formData.agentAccountId = value)}
							>
								<Select.Trigger {...props}>
									{chosen ? nameOf(chosen) : "Choose an agent"}
								</Select.Trigger>
								<Select.Content>
									{#each agents as agent (agent.accountId)}
										<Select.Item value={agent.accountId} label={nameOf(agent)}>
											<Chisel name="agents" class="size-3.5 text-muted-foreground" aria-hidden="true" />
											{nameOf(agent)}
											{#if !agent.hasRunner}
												<Tag name="MCP only" class="ml-auto" />
											{/if}
										</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>

				{#if mcpOnly && chosen}
					<Alert.Root variant="muted">
						<CircleAlert aria-hidden="true" />
						<Alert.Title>{nameOf(chosen)} has no machine connected</Alert.Title>
						<Alert.Description>
							It can still read and change this issue through an AI client, but there is nowhere
							for it to run code, so the work waits until a computer is connected to it. You can
							hand it over anyway — it starts as soon as one is.
						</Alert.Description>
						<Alert.Action>
							<Button
								href={runnersPath(page.params.workspace ?? "")}
								variant="link"
								size="inline"
							>
								Connect a machine
							</Button>
						</Alert.Action>
					</Alert.Root>
				{/if}

				<Form.Field {form} name="brief">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>What it is being asked to do</Form.Label>
							<Textarea
								{...props}
								bind:value={$formData.brief}
								disabled={$submitting}
								rows={4}
								placeholder="Reproduce the retry bug, fix it, and prove it with the failing test first."
							/>
						{/snippet}
					</Form.Control>
					<Form.Description>
						Optional. This travels with the event, so the runtime that picks the work up reads it.
					</Form.Description>
					<Form.FieldErrors />
				</Form.Field>

				<ControlFailure line={failure} />

				<Dialog.Footer>
					<Button
						type="button"
						variant="secondary"
						disabled={$submitting}
						onclick={() => (open = false)}
					>
						Cancel
					</Button>
					<Form.Button loading={$submitting}>
						{$submitting ? "Handing it over…" : "Delegate"}
					</Form.Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
