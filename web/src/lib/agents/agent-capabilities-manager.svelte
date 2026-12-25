<script lang="ts">
	import { afterNavigate, goto } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import type { Infer, SuperValidated } from "sveltekit-superforms";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine, type Outcome } from "#lib/api/attempt.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { keys } from "#lib/api/keys.js";
	import { holdShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import { showSuccess } from "#lib/toast/toasts.js";
	import AgentCapabilitiesPanel from "./agent-capabilities-panel.svelte";
	import LibraryPickerDialog from "./library-picker-dialog.svelte";
	import McpConnectForm from "./mcp-connect-form.svelte";
	import McpServerDialog from "./mcp-server-dialog.svelte";
	import SkillDialog from "./skill-dialog.svelte";
	import {
		capabilityFailure,
		capabilityFailureMessage,
		mcpSignIn,
		pulledLine,
		unattached,
		withServer,
		withSkill,
		withoutCapability,
		type AgentMcpServer,
		type AgentSkill,
		type ListedRows,
		type AgentCapabilityFailure,
		type AgentCapabilityKind,
		type AgentLibraryListing,
		type CapabilityDialogPreview,
		type CapabilityRows,
		type McpConnectOutcome,
		type McpServerAction,
		type McpServerDialogMode,
		type McpServerEntry,
		type SkillAction,
		type SkillDialogMode,
		type SkillEntry,
	} from "./agent-capabilities";
	import { mcpConnectFormId, type mcpConnectSchema } from "./agent-capability-schemas";

	type Confirmation =
		| { kind: "delete-skill"; id: string; name: string; shared: boolean }
		| { kind: "detach-skill"; id: string; name: string }
		| { kind: "delete-server"; id: string; name: string; shared: boolean }
		| { kind: "detach-server"; id: string; name: string }
		| { kind: "disconnect"; id: string; name: string };

	let {
		workspace,
		agentId,
		rows: given,
		library,
		canManage,
		canManageLibrary,
		selfHosted,
		connectForm,
		outcome,
		dialog,
	}: {
		workspace: { id: string; slug: string };
		agentId?: string;
		rows: CapabilityRows;
		library?: AgentLibraryListing;
		canManage: boolean;
		canManageLibrary: boolean;
		selfHosted: boolean;
		connectForm: SuperValidated<Infer<typeof mcpConnectSchema>, AgentCapabilityFailure>;
		outcome: McpConnectOutcome;
		dialog?: CapabilityDialogPreview;
	} = $props();

	let skillOpen = $state(false);
	let skillMode = $state.raw<SkillDialogMode>({ kind: "add" });
	let serverOpen = $state(false);
	let serverMode = $state.raw<McpServerDialogMode>({ kind: "add" });
	let pickerOpen = $state(false);
	let pickerKind = $state<AgentCapabilityKind>("skill");
	let confirmation = $state.raw<Confirmation | null>(null);
	let confirming = $state(false);
	let connecting = $state(false);
	let connectingId = $state<string | null>(null);
	let connector = $state<{
		choose: (serverId: string) => void;
		start: (serverId: string) => void;
	} | null>(null);
	let changed = $state.raw<{ over: CapabilityRows; rows: ListedRows } | null>(null);
	let pullFailures = $state.raw<Record<string, string>>({});
	let told = $state.raw<McpConnectOutcome>({ kind: "none" });

	const pulling = new Pending();

	holdShortcuts(() => skillOpen || serverOpen || pickerOpen || confirming);

	const loaded = $derived(given);
	const rows = $derived<CapabilityRows>(changed?.over === loaded ? changed.rows : loaded);
	const shownOutcome = $derived(outcome.kind === "none" ? told : outcome);

	afterNavigate(() => {
		if (!page.url.searchParams.has("connection")) return;

		const next = new URL(page.url.href);

		told = outcome;
		next.searchParams.delete("connection");
		next.searchParams.delete("reference");
		void goto(next, { replace: true, reset: false });
	});

	const listedSkills = $derived(rows.kind === "listed" ? rows.skills.map((entry) => entry.skill) : []);
	const listedServers = $derived(rows.kind === "listed" ? rows.servers.map((entry) => entry.server) : []);
	const librarySkills = $derived(
		library?.kind === "ready" ? unattached(library.library.skills.map((entry) => entry.skill), listedSkills) : []
	);
	const libraryServers = $derived(
		library?.kind === "ready"
			? unattached(library.library.mcpServers.map((entry) => entry.server), listedServers)
			: []
	);

	$effect(() => {
		if (dialog === "skill") skillOpen = true;
		if (dialog === "mcp") serverOpen = true;
		if (dialog === "picker-skill" || dialog === "picker-mcp") {
			pickerKind = dialog === "picker-skill" ? "skill" : "mcp";
			pickerOpen = true;
		}
	});

	function apply(change: (rows: ListedRows) => ListedRows) {
		if (rows.kind === "listed") changed = { over: loaded, rows: change(rows) };
	}

	function refresh() {
		void Promise.all([
			agentId ? invalidate(keys.agentCapabilities(workspace.id, agentId)) : null,
			invalidate(keys.agentLibrary(workspace.id)),
		]);
	}

	function skillSaved(skill: AgentSkill) {
		apply((held) => withSkill(held, skill));
		showSuccess(`${skill.name} is saved.`);
		if (agentId && skill.library) refresh();
	}

	function serverSaved(server: AgentMcpServer) {
		const signedOut = mcpSignIn(server).kind === "signed_out";

		apply((held) => withServer(held, server));
		showSuccess(`${server.name} is saved.`, {
			detail: signedOut ? "Runs leave it out until someone signs in." : undefined,
			action: signedOut ? "Sign in" : undefined,
			onaction: signedOut ? () => signIn(server.id) : undefined,
		});
		if (agentId && server.library) refresh();
	}

	function skillAttached(skill: AgentSkill) {
		apply((held) => ({ ...held, skills: [...held.skills, { skill, shared: true }] }));
		showSuccess(`${skill.name} is now in use.`);
	}

	function serverAttached(server: AgentMcpServer) {
		apply((held) => ({ ...held, servers: [...held.servers, { server, shared: true }] }));
		showSuccess(`${server.name} is now in use.`);
	}

	function addSkill() {
		if (skillMode.kind !== "add") skillMode = { kind: "add" };
		skillOpen = true;
	}

	function addServer() {
		if (serverMode.kind !== "add") serverMode = { kind: "add" };
		serverOpen = true;
	}

	function ask(next: Confirmation) {
		confirmation = next;
		confirming = true;
	}

	function attach(kind: AgentCapabilityKind) {
		pickerKind = kind;
		pickerOpen = true;
	}

	function onskill(entry: SkillEntry, action: SkillAction) {
		const { skill } = entry;

		switch (action) {
			case "edit":
				skillMode = { kind: "rewrite", skill };
				skillOpen = true;
				return;
			case "pull":
				void pull(skill);
				return;
			case "detach":
				ask({ kind: "detach-skill", id: skill.id, name: skill.name });
				return;
			case "delete":
				ask({ kind: "delete-skill", id: skill.id, name: skill.name, shared: skill.library });
				return;
		}
	}

	function onserver(entry: McpServerEntry, action: McpServerAction) {
		const { server } = entry;

		switch (action) {
			case "edit":
				serverMode = { kind: "edit", server };
				serverOpen = true;
				return;
			case "disconnect":
				ask({ kind: "disconnect", id: server.id, name: server.name });
				return;
			case "detach":
				ask({ kind: "detach-server", id: server.id, name: server.name });
				return;
			case "delete":
				ask({ kind: "delete-server", id: server.id, name: server.name, shared: server.library });
				return;
		}
	}

	function pull(skill: AgentSkill) {
		return pulling.once(skill.id, async () => {
			pullFailures = { ...pullFailures, [skill.id]: "" };

			const outcome = await attempt({
				run: () =>
					api.POST("/workspaces/{workspaceId}/agent-skills/{skillId}/pull", {
						params: { path: { workspaceId: workspace.id, skillId: skill.id } },
					}),
			});

			if (outcome.kind !== "done") {
				pullFailures = { ...pullFailures, [skill.id]: refusal(outcome) };

				return;
			}

			const pulled = outcome.value;

			apply((held) => withSkill(held, pulled));
			showSuccess(pulledLine(skill, pulled));
		});
	}

	function refusal(outcome: Outcome<unknown>): string {
		return outcomeLine(
			outcome,
			outcome.kind === "refused"
				? capabilityFailureMessage(capabilityFailure(outcome.problem, outcome.status))
				: ""
		);
	}

	function carryOut(chosen: Confirmation) {
		const path = { workspaceId: workspace.id };

		switch (chosen.kind) {
			case "delete-skill":
				return api.DELETE("/workspaces/{workspaceId}/agent-skills/{skillId}", {
					params: { path: { ...path, skillId: chosen.id } },
				});
			case "delete-server":
				return api.DELETE("/workspaces/{workspaceId}/agent-mcp-servers/{serverId}", {
					params: { path: { ...path, serverId: chosen.id } },
				});
			case "disconnect":
				return api.DELETE("/workspaces/{workspaceId}/agent-mcp-servers/{serverId}/connection", {
					params: { path: { ...path, serverId: chosen.id } },
				});
			case "detach-skill":
				return api.DELETE("/workspaces/{workspaceId}/agents/{agentId}/library-skills/{skillId}", {
					params: { path: { ...path, agentId: agentId ?? "", skillId: chosen.id } },
				});
			case "detach-server":
				return api.DELETE(
					"/workspaces/{workspaceId}/agents/{agentId}/library-mcp-servers/{serverId}",
					{ params: { path: { ...path, agentId: agentId ?? "", serverId: chosen.id } } }
				);
		}
	}

	async function confirm(): Promise<string | null> {
		const chosen = confirmation;

		if (!chosen) return null;

		const outcome = await attempt<unknown>({ run: () => carryOut(chosen) });

		if (outcome.kind !== "done") return refusal(outcome);

		if (chosen.kind === "disconnect") {
			apply((held) => ({
				...held,
				servers: held.servers.map((entry) =>
					entry.server.id === chosen.id
						? { ...entry, server: { ...entry.server, connection: undefined } }
						: entry
				),
			}));
			showSuccess(`${chosen.name} is signed out.`);

			return null;
		}

		apply((held) => withoutCapability(held, chosen.id));
		showSuccess(
			chosen.kind === "delete-skill" || chosen.kind === "delete-server"
				? `${chosen.name} is deleted.`
				: `This agent no longer uses ${chosen.name}.`
		);

		return null;
	}

	function connect(serverId: string) {
		connectingId = serverId;
		connector?.choose(serverId);
	}

	function signIn(serverId: string) {
		connectingId = serverId;
		connector?.start(serverId);
	}

	const confirmationTitle = $derived.by(() => {
		switch (confirmation?.kind) {
			case "delete-skill":
				return `Delete ${confirmation.name}?`;
			case "delete-server":
				return `Delete ${confirmation.name}?`;
			case "detach-skill":
			case "detach-server":
				return `Stop using ${confirmation.name}?`;
			case "disconnect":
				return `Sign ${confirmation.name} out?`;
			default:
				return "";
		}
	});

	const confirmationBody = $derived.by(() => {
		switch (confirmation?.kind) {
			case "delete-skill":
			case "delete-server":
				return confirmation.shared
					? "It is removed from the library and from every agent that uses it. Runs already started keep their copy."
					: "The agent stops getting it on its next run. Runs already started keep their copy.";
			case "detach-skill":
			case "detach-server":
				return "It stays in the library for other agents. This agent stops getting it on its next run.";
			case "disconnect":
				return "Norn forgets the saved tokens. Runs leave the server out until someone signs in again.";
			default:
				return "";
		}
	});

	const confirmationAction = $derived(
		confirmation?.kind === "disconnect"
			? "Sign out"
			: confirmation?.kind === "detach-skill" || confirmation?.kind === "detach-server"
				? "Stop using"
				: "Delete"
	);
</script>

<div class="flex flex-col gap-4">
	<McpConnectForm bind:this={connector} data={connectForm} outcome={shownOutcome} bind:submitting={connecting} />

	<AgentCapabilitiesPanel
		{rows}
		scope={agentId ? "agent" : "library"}
		{canManage}
		{canManageLibrary}
		pulling={(id) => pulling.busy(id)}
		failureOf={(id) => pullFailures[id] || null}
		{connecting}
		{connectingId}
		source={agentId
			? keys.agentCapabilities(workspace.id, agentId)
			: keys.agentLibrary(workspace.id)}
		connectForm={mcpConnectFormId}
		onaddskill={addSkill}
		onaddserver={addServer}
		onattach={agentId && library ? attach : undefined}
		{onskill}
		{onserver}
		onconnect={connect}
	/>
</div>

<SkillDialog bind:open={skillOpen} workspaceId={workspace.id} {agentId} mode={skillMode} onsaved={skillSaved} />

<McpServerDialog
	bind:open={serverOpen}
	workspaceId={workspace.id}
	{agentId}
	mode={serverMode}
	{selfHosted}
	onsaved={serverSaved}
/>

{#if agentId}
	<LibraryPickerDialog
		bind:open={pickerOpen}
		kind={pickerKind}
		listing={library?.kind ?? "loading"}
		workspaceId={workspace.id}
		workspaceSlug={workspace.slug}
		{agentId}
		skills={librarySkills}
		servers={libraryServers}
		onskill={skillAttached}
		onserver={serverAttached}
	/>
{/if}

<ConfirmDialog
	bind:open={confirming}
	title={confirmationTitle}
	description={confirmationBody}
	action={confirmationAction}
	destructive={confirmation?.kind === "delete-skill" || confirmation?.kind === "delete-server"}
	onconfirm={confirm}
/>
