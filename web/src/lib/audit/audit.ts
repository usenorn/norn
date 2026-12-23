import type { components } from "#lib/api/dashboard.gen.js";
import { instantAt, shiftDays } from "#lib/time.js";

export const auditPage = 50;

export type AuditEvent = components["schemas"]["AuditEvent"];
export type AuditAction = components["schemas"]["AuditAction"];
export type AuditActor = components["schemas"]["AuditActor"];
export type AuditAvailability = components["schemas"]["AuditAvailability"];

export type AuditRecord =
	| { kind: "loading" }
	| { kind: "empty"; retentionDays: number }
	| { kind: "ready"; events: AuditEvent[]; nextCursor?: string; retentionDays: number }
	| { kind: "unlicensed" }
	| { kind: "forbidden" }
	| { kind: "unavailable" };

export type AuditFilters = {
	action: AuditAction | "";
	actor: string;
	resourceKind: string;
	from: string;
	to: string;
};

export const noAuditFilters: AuditFilters = {
	action: "",
	actor: "",
	resourceKind: "",
	from: "",
	to: "",
};

type Sought = Pick<URLSearchParams, "get">;

const calendarDay = /^\d{4}-\d{2}-\d{2}$/;

function dayOf(search: Sought, name: "from" | "to"): string {
	const day = search.get(name) ?? "";

	return calendarDay.test(day) && !Number.isNaN(Date.parse(day)) ? day : "";
}

export function auditFilters(search: Sought): AuditFilters {
	return {
		action: auditActions.find((action) => action === search.get("action")) ?? "",
		actor: search.get("actor") ?? "",
		resourceKind: search.get("resource") ?? "",
		from: dayOf(search, "from"),
		to: dayOf(search, "to"),
	};
}

export function auditFilterSearch(filters: AuditFilters): string {
	const params = new URLSearchParams();

	if (filters.action) params.set("action", filters.action);
	if (filters.actor) params.set("actor", filters.actor);
	if (filters.resourceKind) params.set("resource", filters.resourceKind);
	if (filters.from) params.set("from", filters.from);
	if (filters.to) params.set("to", filters.to);

	return params.size ? `?${params}` : "";
}

export function auditQuery(filters: AuditFilters, timezone: string) {
	return {
		...(filters.action ? { action: [filters.action] } : {}),
		...(filters.actor ? { actor: filters.actor } : {}),
		...(filters.resourceKind ? { resourceKind: filters.resourceKind } : {}),
		...(filters.from ? { from: instantAt(filters.from, 0, timezone) } : {}),
		...(filters.to ? { to: instantAt(shiftDays(filters.to, 1), 0, timezone) } : {}),
	};
}

export function auditExportPath(
	workspaceId: string,
	filters: AuditFilters,
	timezone: string
): string {
	const params = new URLSearchParams();

	for (const [name, value] of Object.entries(auditQuery(filters, timezone))) {
		for (const each of [value].flat()) params.append(name, each);
	}

	return `/v1/workspaces/${workspaceId}/audit/export${params.size ? `?${params}` : ""}`;
}

export function filtersApplied(filters: AuditFilters): boolean {
	return Object.values(filters).some((value) => value !== "");
}

export const auditActions: AuditAction[] = [
	"session.signed_in",
	"session.sign_in_failed",
	"session.signed_out",
	"session.revoked",
	"account.password_changed",
	"account.password_reset",
	"account.email_changed",
	"account.deactivated",
	"account.deleted",
	"membership.added",
	"membership.role_changed",
	"membership.removed",
	"membership.audit_access_changed",
	"team_membership.added",
	"team_membership.removed",
	"invitation.created",
	"invitation.revoked",
	"invitation.accepted",
	"sso.connection_saved",
	"sso.connection_removed",
	"sso.enforcement_changed",
	"sso.recovery_codes_issued",
	"sso.recovery_code_redeemed",
	"sso.identity_unlinked",
	"sso.identity_linked",
	"sso.identity_refused",
	"sso.account_opened",
	"sso.domain_added",
	"sso.domain_verified",
	"sso.domain_removed",
	"token.minted",
	"token.revoked",
	"agent.registered",
	"agent.disabled",
	"agent.enabled",
	"agent.proposal_decided",
	"agent.instructions_changed",
	"agent.scope_changed",
	"agent.authority_changed",
	"agent.execution_changed",
	"agent.skill_added",
	"agent.skill_updated",
	"agent.skill_removed",
	"agent.mcp_server_added",
	"agent.mcp_server_updated",
	"agent.mcp_server_removed",
	"agent.mcp_connected",
	"agent.mcp_disconnected",
	"agent.capability_attached",
	"agent.capability_detached",
	"agent.telegram_connected",
	"agent.telegram_disconnected",
	"agent.telegram_group_bound",
	"agent.telegram_group_unbound",
	"runner.enrolled",
	"runner.revoked",
	"codebase.connected",
	"codebase.disconnected",
	"webhook.registered",
	"webhook.removed",
	"webhook.disabled",
	"roadmap.published",
	"roadmap.unpublished",
	"roadmap.entry_removed",
	"workspace.updated",
	"workspace.deletion_requested",
	"workspace.restored",
	"workspace.purged",
	"directory.connected",
	"directory.disconnected",
	"directory.token_rotated",
	"ai_provider.configured",
	"ai_provider.key_replaced",
	"ai_provider.model_changed",
	"ai_provider.embedding_model_changed",
	"ai_provider.endpoint_changed",
	"ai_provider.removed",
	"audit.exported",
	"access.denied",
];

const actionLabels: Record<AuditAction, string> = {
	"session.signed_in": "Signed in",
	"session.sign_in_failed": "Sign-in failed",
	"session.sign_in_code_sent": "Sign-in code sent",
	"session.signed_out": "Signed out",
	"session.revoked": "Session revoked",
	"account.password_changed": "Password changed",
	"account.password_reset": "Password reset",
	"account.email_changed": "Email changed",
	"account.deactivated": "Account deactivated",
	"account.deleted": "Account deleted",
	"membership.added": "Member added",
	"membership.role_changed": "Role changed",
	"membership.removed": "Member removed",
	"membership.audit_access_changed": "Audit access changed",
	"team_membership.added": "Added to team",
	"team_membership.removed": "Removed from team",
	"invitation.created": "Invitation sent",
	"invitation.revoked": "Invitation revoked",
	"invitation.accepted": "Invitation accepted",
	"sso.connection_saved": "Single sign-on saved",
	"sso.connection_removed": "Single sign-on removed",
	"sso.enforcement_changed": "Sign-in requirement changed",
	"sso.recovery_codes_issued": "Recovery codes issued",
	"sso.recovery_code_redeemed": "Recovery code redeemed",
	"sso.identity_unlinked": "Single sign-on unlinked",
	"sso.identity_linked": "Single sign-on connected",
	"sso.identity_refused": "Single sign-on refused",
	"sso.account_opened": "Account opened by single sign-on",
	"sso.domain_added": "Domain added",
	"sso.domain_verified": "Domain verified",
	"sso.domain_removed": "Domain removed",
	"token.minted": "Token created",
	"token.revoked": "Token revoked",
	"agent.registered": "Agent registered",
	"agent.disabled": "Agent disabled",
	"agent.enabled": "Agent enabled",
	"runner.enrolled": "Runner connected",
	"runner.revoked": "Runner revoked",
	"codebase.connected": "Codebase connected",
	"codebase.disconnected": "Codebase disconnected",
	"agent.proposal_decided": "Agent proposal decided",
	"agent.instructions_changed": "Agent instructions changed",
	"agent.scope_changed": "Agent scope changed",
	"agent.authority_changed": "Agent permissions changed",
	"agent.execution_changed": "Agent execution changed",
	"agent.skill_added": "Agent skill added",
	"agent.skill_updated": "Agent skill updated",
	"agent.skill_removed": "Agent skill removed",
	"agent.mcp_server_added": "Agent MCP server added",
	"agent.mcp_server_updated": "Agent MCP server updated",
	"agent.mcp_server_removed": "Agent MCP server removed",
	"agent.mcp_connected": "Agent MCP server signed in",
	"agent.mcp_disconnected": "Agent MCP server signed out",
	"agent.capability_attached": "Library item attached to agent",
	"agent.capability_detached": "Library item detached from agent",
	"agent.telegram_connected": "Agent Telegram bot connected",
	"agent.telegram_disconnected": "Agent Telegram bot disconnected",
	"agent.telegram_group_bound": "Telegram group connected to agent",
	"agent.telegram_group_unbound": "Telegram group disconnected from agent",
	"webhook.registered": "Webhook registered",
	"webhook.removed": "Webhook removed",
	"webhook.disabled": "Webhook disabled",
	"roadmap.published": "Roadmap published",
	"roadmap.unpublished": "Roadmap unpublished",
	"roadmap.entry_removed": "Roadmap entry removed",
	"workspace.updated": "Workspace updated",
	"workspace.deletion_requested": "Deletion requested",
	"workspace.restored": "Workspace restored",
	"workspace.purged": "Workspace purged",
	"directory.connected": "Directory connected",
	"directory.disconnected": "Directory disconnected",
	"directory.token_rotated": "Directory credential replaced",
	"ai_provider.configured": "AI provider configured",
	"ai_provider.key_replaced": "AI provider key replaced",
	"ai_provider.model_changed": "AI default model changed",
	"ai_provider.embedding_model_changed": "AI embedding model changed",
	"ai_provider.endpoint_changed": "AI provider endpoint changed",
	"ai_provider.removed": "AI provider removed",
	"audit.exported": "Audit log exported",
	"access.denied": "Access denied",
};

export function actionLabel(action: AuditAction): string {
	return actionLabels[action] ?? action;
}

const authLabels: Record<string, string> = {
	password: "Password",
	sso: "Single sign-on",
	api_token: "API token",
	agent: "Agent",
	system: "Norn",
};

export function actorLabel(actor: AuditActor): string {
	if (actor.kind === "agent") return actor.agentName || actor.name || "An agent";
	if (actor.kind === "token") return actor.tokenName ? `${actor.name ?? "A token"} · ${actor.tokenName}` : actor.name || "An API token";
	if (actor.kind === "system") return "Norn";

	return actor.name || "A deleted account";
}

export function authLabel(actor: AuditActor): string {
	return authLabels[actor.authMethod] ?? actor.authMethod;
}

export function resourceLabel(event: AuditEvent): string {
	if (event.resourceName) return event.resourceName;
	if (event.resourceKind) return event.resourceKind.replace(/_/g, " ");

	return "—";
}

export function detailPairs(event: AuditEvent): [string, string][] {
	return Object.entries(event.detail ?? {}).map(([key, value]) => [key.replace(/_/g, " "), value]);
}

export const resourceKinds = [
	"workspace",
	"membership",
	"team_membership",
	"invitation",
	"account",
	"session",
	"api_token",
	"agent",
	"sso_connection",
	"auth_policy",
	"audit_log",
];
