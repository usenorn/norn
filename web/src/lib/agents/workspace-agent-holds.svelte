<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "$app/navigation";
	import { page } from "$app/state";
	import { api } from "#lib/api/index.js";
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

	let saved = $state<WorkspaceAgentSettings | null>(null);
	let failed = $state(false);
	let working = $state(false);

	const current = $derived<WorkspaceAgentSettings>(saved ?? settings ?? { holdDocWrites: "never" });
	const disabled = $derived(locked || working);

	async function save(holdDocWrites: AgentHold) {
		working = true;
		failed = false;

		try {
			const { data, error } = await api.PUT("/workspaces/{workspaceId}/agent-settings", {
				params: { path: { workspaceId: workspace.id } },
				body: { holdDocWrites },
			});

			if (error || !data) {
				failed = true;

				return;
			}

			saved = data;
			await invalidate(keys.page(page.route.id));
		} catch {
			failed = true;
		} finally {
			working = false;
		}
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

	{#if failed}
		<Notice variant="destructive" title="Couldn’t update agent access">
			Try again in a moment.
		</Notice>
	{/if}

	{#if settings === null}
		<SupportingText>
			We could not read this workspace's agent settings.
		</SupportingText>
	{:else}
		<div class="flex flex-col gap-3 rounded-lg border border-line-default p-4">
			<HoldRule
				title="Doc writes"
				detail="A new doc, or an edit to one, waits until somebody has read it."
				options={["never", "always"]}
				value={current.holdDocWrites}
				{disabled}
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
