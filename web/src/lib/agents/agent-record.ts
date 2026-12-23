import { failureMessage, type APIScope, type WorkspaceAgent } from "./agents";

export type AgentRecord =
	| { kind: "loading" }
	| { kind: "ready"; value: WorkspaceAgent }
	| { kind: "missing" }
	| { kind: "forbidden" }
	| { kind: "authority_missing" }
	| { kind: "unavailable" };

export const agentActivityPage = 50;

export type AgentSaveRefusal = { line: string; onField?: boolean };

export type AgentLifecycleAction = "rotate" | "disable" | "enable";

export type AgentLifecycleFailure =
	| { kind: "forbidden" }
	| { kind: "owner_invalid" }
	| { kind: "disabled" }
	| { kind: "active" }
	| { kind: "authority_missing" }
	| { kind: "unavailable" };

export function agentLifecycleFailure(problem: unknown, status: number): AgentLifecycleFailure {
	if (status === 403) return { kind: "forbidden" };

	const { code } = (problem ?? {}) as { code?: string };

	switch (code) {
		case "agent_owner_invalid":
			return { kind: "owner_invalid" };
		case "agent_disabled":
			return { kind: "disabled" };
		case "agent_active":
			return { kind: "active" };
		case "agent_authority_missing":
			return { kind: "authority_missing" };
		default:
			return { kind: "unavailable" };
	}
}

export function agentLifecycleFailureMessage(failure: AgentLifecycleFailure): string {
	switch (failure.kind) {
		case "forbidden":
			return "You may not manage this agent.";
		case "owner_invalid":
			return "This agent's owner is no longer an active person in this workspace. Register a replacement agent.";
		case "disabled":
			return "This agent is disabled. Enable it before issuing another credential.";
		case "active":
			return "This agent is already active.";
		case "authority_missing":
			return "The agent's previous authority could not be restored. Register a new agent instead.";
		case "unavailable":
			return "The agent could not be changed. Try again in a moment.";
	}
}

export type AgentAuthorityFailure =
	| AgentLifecycleFailure
	| { kind: "scope_exceeds"; scopes: APIScope[] }
	| { kind: "scope_invalid" }
	| { kind: "grant_invalid" };

export function agentAuthorityFailure(
	problem: unknown,
	status: number,
	beyond: APIScope[]
): AgentAuthorityFailure {
	const { code } = (problem ?? {}) as { code?: string };

	switch (code) {
		case "token_scope_exceeds":
			return { kind: "scope_exceeds", scopes: beyond };
		case "token_scope_invalid":
			return { kind: "scope_invalid" };
		case "token_grant_invalid":
		case "token_grant_missing":
			return { kind: "grant_invalid" };
		default:
			return agentLifecycleFailure(problem, status);
	}
}

export function agentAuthorityFailureMessage(failure: AgentAuthorityFailure): string {
	switch (failure.kind) {
		case "scope_exceeds":
		case "scope_invalid":
		case "grant_invalid":
			return failureMessage(failure);
		default:
			return agentLifecycleFailureMessage(failure);
	}
}
