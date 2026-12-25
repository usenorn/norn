<script lang="ts">
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import TemplateDialog, { type TemplateRefusal } from "./template-dialog.svelte";
	import type { TemplateInput } from "./template-schema";
	import {
		readTemplateFailure,
		templateFailureMessage,
		templateRequest,
		templatesOf,
		withoutTemplate,
		withTemplate,
		type IssueTemplate,
		type TemplateList,
	} from "./templates";

	let {
		workspaceId,
		workspace,
		teamId,
		teamName,
		list,
		locked = false,
	}: {
		workspaceId: string;
		workspace: string;
		teamId: string;
		teamName: string;
		list: TemplateList;
		locked?: boolean;
	} = $props();

	const edits = new SettingEdits<TemplateList>(() => invalidate(keys.page(page.route.id)));

	let dialog = $state<TemplateDialog>();
	let removing = $state.raw<IssueTemplate | null>(null);

	const current = $derived(edits.over(list));
	const templates = $derived(templatesOf(current).filter((template) => template.teamId === teamId));

	async function save(
		input: TemplateInput,
		stored: IssueTemplate | null
	): Promise<TemplateRefusal | null> {
		let field: TemplateRefusal["field"] = "";

		const line = await edits.perform({
			control: "save",
			loaded: () => list,
			run: () =>
				api.PUT("/workspaces/{workspaceId}/issue-templates", {
					params: { path: { workspaceId } },
					body: templateRequest(teamId, input, stored),
				}),
			confirmed: (saved) => (value) => withTemplate(value, saved),
			refused: (problem) => {
				const failure = readTemplateFailure(problem);

				if (failure.kind === "name_used") field = "name";

				return templateFailureMessage(failure);
			},
		});

		if (line !== null) return { field, line };

		showSuccess(stored ? `Saved ${input.name}` : `Added ${input.name}`);

		return null;
	}

	async function forget(): Promise<string | null> {
		const template = removing;

		if (!template) return null;

		const line = await edits.perform({
			control: "remove",
			loaded: () => list,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/issue-templates/{templateId}", {
					params: { path: { workspaceId, templateId: template.id } },
				}),
			confirmed: () => (value) => withoutTemplate(value, template.id),
			refused: (problem) => templateFailureMessage(readTemplateFailure(problem)),
		});

		if (line === null) showSuccess(`Removed ${template.name}`);

		return line;
	}
</script>

<section class="flex flex-col gap-4">
	<div class="flex flex-col gap-1">
		<Heading>Issue templates</Heading>
		<SupportingText>
			Set a starting description and required properties for issues in {teamName}.
		</SupportingText>
	</div>

	{#if current.kind === "loading"}
		<Skeleton class="h-16" aria-busy="true" />
	{:else if current.kind === "unavailable"}
		<LoadFailure resource="this team’s templates" retry />
	{:else if templates.length === 0}
		<SupportingText size="body">{teamName} keeps no templates yet.</SupportingText>
	{:else}
		<ul class="flex flex-col rounded-md border border-line-default">
			{#each templates as template (template.id)}
				<li
					class="flex items-center gap-2 border-b border-line-subtle px-2.75 py-2 last:border-b-0"
				>
					<span class="flex min-w-0 flex-1 flex-col">
						<span class="truncate text-md text-ink-900">{template.name}</span>
						{#if template.description}
							<span class="truncate text-sm text-muted-foreground">{template.description}</span>
						{/if}
						{#if template.requiredFields.length > 0}
							<Metadata>
								Insists on {template.requiredFields.join(", ")}
							</Metadata>
						{/if}
					</span>
					<Button variant="ghost" size="sm" disabled={locked} onclick={() => dialog?.open(template)}>
						Edit
					</Button>
					<Button variant="ghost" size="sm" disabled={locked} onclick={() => (removing = template)}>
						Remove
					</Button>
				</li>
			{/each}
		</ul>
	{/if}

	<div>
		<Button variant="secondary" disabled={locked} onclick={() => dialog?.open(null)}>
			<Chisel name="add" />
			Add a template
		</Button>
	</div>
</section>

<TemplateDialog bind:this={dialog} {workspaceId} {workspace} onsave={save} />

<ConfirmDialog
	bind:open={
		() => removing !== null,
		(open) => {
			if (!open) removing = null;
		}
	}
	title="Remove {removing?.name ?? "this template"}?"
	description="Nobody can start an issue from it any more. Issues already raised from it stay as they are."
	action="Remove template"
	onconfirm={forget}
/>
