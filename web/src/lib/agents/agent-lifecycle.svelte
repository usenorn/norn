<script lang="ts">
	import { page } from "$app/state";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine } from "#lib/api/attempt.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import { showSuccess } from "#lib/toast/toasts.js";
	import {
		agentLifecycleFailure,
		agentLifecycleFailureMessage,
		type AgentLifecycleAction,
	} from "./agent-record";
	import type { Agent } from "./agents";
	import CredentialDialog from "./credential-dialog.svelte";

	let {
		open = $bindable(false),
		action,
		agent,
		workspace,
		onchanged,
	}: {
		open?: boolean;
		action: AgentLifecycleAction;
		agent: Agent | null;
		workspace: { id: string; name: string };
		onchanged: (agent: Agent) => void;
	} = $props();

	let issued = $state.raw<{ agent: Agent; value: string } | null>(null);

	const copy = $derived(
		{
			rotate: {
				title: `Issue a new credential for ${agent?.name}?`,
				description:
					"The current credential stops working immediately. The replacement is shown once.",
				action: "Issue credential",
			},
			disable: {
				title: `Disable ${agent?.name}?`,
				description:
					"Its credential stops working immediately. Its saved authority stays available if you enable it later.",
				action: "Disable agent",
			},
			enable: {
				title: `Enable ${agent?.name}?`,
				description: "Its latest saved authority is restored and a fresh credential is shown once.",
				action: "Enable agent",
			},
		}[action]
	);

	async function disable(asked: Agent): Promise<string | null> {
		const outcome = await attempt({
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/agents/{agentId}", {
					params: { path: { workspaceId: workspace.id, agentId: asked.id } },
				}),
		});

		if (outcome.kind !== "done") return refusal(outcome);

		onchanged({ ...asked, status: "disabled", disabledAt: new Date().toISOString() });
		showSuccess(`${asked.name} is disabled.`);

		return null;
	}

	async function issue(asked: Agent, path: "credential" | "enable"): Promise<string | null> {
		const params = { path: { workspaceId: workspace.id, agentId: asked.id } };
		const outcome = await attempt({
			run: () =>
				path === "credential"
					? api.POST("/workspaces/{workspaceId}/agents/{agentId}/credential", { params })
					: api.POST("/workspaces/{workspaceId}/agents/{agentId}/enable", { params }),
		});

		if (outcome.kind !== "done") return refusal(outcome);

		issued = outcome.value;
		onchanged(outcome.value.agent);

		return null;
	}

	function refusal(outcome: Parameters<typeof outcomeLine>[0]): string {
		return outcomeLine(
			outcome,
			outcome.kind === "refused"
				? agentLifecycleFailureMessage(agentLifecycleFailure(outcome.problem, outcome.status))
				: ""
		);
	}

	async function confirm(): Promise<string | null> {
		if (!agent) return null;
		if (action === "disable") return disable(agent);

		return issue(agent, action === "enable" ? "enable" : "credential");
	}
</script>

<ConfirmDialog
	bind:open
	title={copy.title}
	description={copy.description}
	action={copy.action}
	destructive={action === "disable"}
	onconfirm={confirm}
/>

<CredentialDialog
	open={issued !== null}
	agent={issued?.agent ?? null}
	value={issued?.value ?? ""}
	origin={page.url.origin}
	workspaceName={workspace.name}
	rotated
	onclose={() => (issued = null)}
/>
