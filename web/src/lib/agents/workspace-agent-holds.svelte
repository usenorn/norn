<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { api } from "#lib/api/index.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { keys } from "#lib/api/keys.js";
	import HoldRule from "./hold-rule.svelte";
	import { approvalsPath, type AgentHold, type WorkspaceAgentSettings } from "./agents";

	let {
		workspace,
		settings,
		locked = false,
	}: {
		workspace: { id: string; slug: string; name: string };
		settings: WorkspaceAgentSettings | null;
		locked?: boolean;
	} = $props();

	const edits = new SettingEdits<WorkspaceAgentSettings>(() => invalidate(keys.page(page.route.id)));
	const none: WorkspaceAgentSettings = { holdDocWrites: "never" };

	const current = $derived(edits.over(settings ?? none));

	function save(holdDocWrites: AgentHold) {
		void edits.perform({
			control: "holdDocWrites",
			loaded: () => settings ?? none,
			change: (value) => ({ ...value, holdDocWrites }),
			run: (body) =>
				api.PUT("/workspaces/{workspaceId}/agent-settings", {
					params: { path: { workspaceId: workspace.id } },
					body,
				}),
			confirmed: (answer) => () => answer,
			refused: () => `Only an administrator of ${workspace.name} can change this.`,
		});
	}
</script>

<section class="flex flex-col gap-4" aria-labelledby="agent-doc-holds-heading">
	<div class="flex flex-col gap-1">
		<Heading id="agent-doc-holds-heading">
			Docs
		</Heading>
		<SupportingText>
			Hold what an agent writes in {workspace.name}'s docs until a person agrees to it. Approving
			applies the change as the agent, so the doc's history still says which one wrote it.
		</SupportingText>
	</div>

	{#if settings === null}
		<LoadFailure resource="this workspace’s agent settings" retry />
	{:else}
		<div class="flex flex-col gap-3 rounded-lg border border-line-default p-4">
			<HoldRule
				title="Doc writes"
				detail="A new doc, or an edit to one, waits until somebody has read it."
				options={["never", "always"]}
				value={current.holdDocWrites}
				disabled={locked}
				failure={edits.failure("holdDocWrites")}
				onchange={save}
			/>
		</div>

		{#if locked}
			<SupportingText>
				Only an administrator of {workspace.name} can change this.
			</SupportingText>
		{:else if current.holdDocWrites !== "never"}
			<SupportingText>
				Held doc writes wait on the
				<a href={approvalsPath(workspace.slug)} class="text-ink-900 underline underline-offset-2">
					approvals screen
				</a>
				until somebody decides.
			</SupportingText>
		{:else}
			<SupportingText>
				Nothing is held. An agent that may edit a doc changes it straight away.
			</SupportingText>
		{/if}
	{/if}
</section>
