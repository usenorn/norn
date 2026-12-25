<script lang="ts">
	import { sectionPanel } from "#lib/components/norn/section-panel.svelte";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as Form from "#lib/components/ui/form/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import { memberName, type Membership } from "#lib/workspace/members.js";
	import Notice from "#lib/components/norn/notice.svelte";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import type { Team } from "#lib/team/teams.js";
	import { projectDetailsSchema, type ProjectDetailsInput } from "./project-details-schema";
	import { teamsChoice, type Project, type ProjectRefusal } from "./projects";

	let {
		project,
		members,
		teams,
		locked = false,
		onsave,
		ondirty,
	}: {
		project: Project;
		members: Membership[];
		teams: Team[];
		locked?: boolean;
		onsave: (input: ProjectDetailsInput) => Promise<ProjectRefusal | null>;
		ondirty: (dirty: boolean) => void;
	} = $props();

	// svelte-ignore state_referenced_locally
	const held = {
		name: project.name,
		description: project.description,
		agentInstructions: project.agentInstructions ?? "",
		targetOn: project.targetOn ?? "",
		leadAccountId: project.leadAccountId ?? "",
		teamIds: project.teamIds ?? [],
	};

	type TextField = Exclude<keyof ProjectDetailsInput, "teamIds">;

	const refusedFieldLines: Record<TextField, string> = {
		name: "Choose a different name.",
		description: "Shorten the description.",
		agentInstructions: "Shorten the instructions.",
		targetOn: "Use a date like 2026-09-30.",
		leadAccountId: "Choose somebody else to lead this.",
	};

	const form = superForm(defaults(held, zod4(projectDetailsSchema)), {
		id: "project-details-form",
		SPA: true,
		validators: zod4Client(projectDetailsSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid) return;

			const refusal = await onsave(pending.data);

			if (!refusal) return;

			const named = refusal.fields.filter(
				(field): field is TextField => field in refusedFieldLines
			);

			for (const field of named) {
				setError(pending, field, refusedFieldLines[field]);
			}

			if (named.length === 0) setError(pending, "", refusal.line);
		},
	});

	const { form: formData, enhance, errors, submitting } = form;

	const people = $derived(members.filter((member) => member.kind !== "agent"));
	const leadName = $derived(
		people.find((member) => member.accountId === $formData.leadAccountId)
	);

	const dirty = $derived(
		$formData.name !== held.name ||
			$formData.description !== held.description ||
			$formData.agentInstructions !== held.agentInstructions ||
			$formData.targetOn !== held.targetOn ||
			$formData.leadAccountId !== held.leadAccountId ||
			$formData.teamIds.join() !== held.teamIds.join()
	);

	$effect(() => {
		ondirty(dirty);
	});
</script>

<form
	id="project-details-form"
	method="POST"
	use:enhance
	class={sectionPanel({ tone: "emphasis" })}
>
	{#if $errors._errors}
		<Notice variant="destructive" title="Couldn’t save the project">
			{$errors._errors.join(" ")}
		</Notice>
	{/if}

	<Form.Field {form} name="name">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>Name</Form.Label>
				<Input {...props} bind:value={$formData.name} disabled={locked || $submitting} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Field {form} name="description">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>Description</Form.Label>
				<Textarea
					{...props}
					rows={6}
					bind:value={$formData.description}
					disabled={locked || $submitting}
				/>
			{/snippet}
		</Form.Control>
		<Form.Description>
			Describe the goal and how your team will know it’s done.
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Field {form} name="agentInstructions">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>Instructions for agents on this project</Form.Label>
				<Textarea
					{...props}
					rows={8}
					bind:value={$formData.agentInstructions}
					disabled={locked || $submitting}
				/>
			{/snippet}
		</Form.Control>
		<Form.Description>
			Norn saves these instructions, but agents don’t read them yet.
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<div class="flex flex-col gap-4 sm:flex-row">
		<Form.Field {form} name="targetOn" class="flex-1">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>Target date</Form.Label>
					<Input
						{...props}
						type="date"
						bind:value={$formData.targetOn}
						disabled={locked || $submitting}
						variant="code"
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>

		<Form.Field {form} name="leadAccountId" class="flex-1">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>Lead</Form.Label>
					<Select.Root
						type="single"
						name={props.name}
						value={$formData.leadAccountId}
						disabled={locked || $submitting}
						onValueChange={(value) => ($formData.leadAccountId = value)}
					>
						<Select.Trigger {...props}>
							{leadName ? memberName(leadName) : "Nobody yet"}
						</Select.Trigger>
						<Select.Content>
							<Select.Item value="">Nobody yet</Select.Item>
							{#each people as member (member.accountId)}
								<Select.Item value={member.accountId}>{memberName(member)}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</div>

	{#if teams.length > 0}
		<Form.Field {form} name="teamIds">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>Teams</Form.Label>
					<Select.Root
						type="multiple"
						name={props.name}
						value={$formData.teamIds}
						disabled={locked || $submitting}
						onValueChange={(value) => ($formData.teamIds = value)}
					>
						<Select.Trigger {...props}>
							{teamsChoice($formData.teamIds, teams)}
						</Select.Trigger>
						<Select.Content>
							{#each teams as team (team.id)}
								<Select.Item value={team.id} label={team.name}>
									<TeamKey key={team.key} />
									{team.name}
								</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				{/snippet}
			</Form.Control>
			<Form.Description>
				The project appears under each selected team. Leave this empty for a workspace project.
			</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
	{/if}
</form>
