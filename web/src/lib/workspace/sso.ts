import type { components, operations } from "#lib/api/dashboard.gen.js";
import type { SamlConnectionInput } from "./saml-schema";
import type { SsoConnectionInput } from "./sso-schema";

export type OidcConnection = components["schemas"]["WorkspaceOidcConnection"];
export type OidcEndpoints = components["schemas"]["OidcEndpoints"];
export type SsoStage = components["schemas"]["SsoStage"];
export type SsoProtocol = components["schemas"]["SsoProtocol"];

type SaveResponses = operations["setWorkspaceOidcConnection"]["responses"];
type PolicyResponses = operations["setWorkspaceAuthPolicy"]["responses"];

type SsoProblem = components["schemas"]["SsoProblem"];

export type SaveProblem = SaveResponses[403 | 422 | 500]["content"]["application/problem+json"];
export type PolicyProblem = PolicyResponses[403 | 422 | 500]["content"]["application/problem+json"];

export type SsoConfiguration =
	| { kind: "loading" }
	| { kind: "unconfigured" }
	| { kind: "configured"; connection: OidcConnection }
	| { kind: "forbidden" }
	| { kind: "unavailable" };

export type SsoFailure =
	| { kind: "stage"; stage: SsoStage; message: string; providerMessage?: string }
	| { kind: "forbidden" }
	| { kind: "unavailable"; detail?: string };

export type SsoOutcome =
	| { kind: "idle" }
	| { kind: "saved" }
	| { kind: "verified" }
	| { kind: "removed" }
	| { kind: "failed"; failure: SsoFailure };

export const stageLabels: Record<SsoStage, string> = {
	discovery: "Reading the discovery document",
	endpoints: "Checking the endpoints",
	jwks: "Fetching the signing keys",
	authorization: "At your provider's sign-in page",
	token_exchange: "Exchanging the sign-in code",
	id_token: "Verifying the ID token",
	claims: "Reading the claims",
	matching: "Matching the identity to a member",
	provisioning: "Creating the account",
	metadata: "Reading the provider metadata",
	certificate: "Reading the signing certificate",
	request: "Building the sign-in request",
	response: "Reading the provider's response",
	signature: "Verifying the signature",
	conditions: "Checking the assertion's validity window",
	replay: "Checking the assertion has not been used",
	attributes: "Reading the attributes",
};

export const stageAdvice: Record<SsoStage, string> = {
	discovery:
		"Norn could not read /.well-known/openid-configuration at that issuer. Check the URL, and that this instance can reach it.",
	endpoints: "One of the endpoints is missing or is not an https address.",
	jwks: "The signing keys could not be fetched, so no ID token can be verified.",
	authorization: "Your provider refused before Norn was involved. Check that the app is assigned to you.",
	token_exchange:
		"The provider would not swap the code for a token. This is almost always the client secret or the redirect URI.",
	id_token: "The token came back but did not verify. Check the client ID and that the issuer matches.",
	claims: "The token verified but did not carry what Norn needs. Check the scopes and claim mappings.",
	matching: "The identity is genuine but is not a member of this workspace.",
	provisioning: "There is no account for that address and just-in-time provisioning is off.",
	metadata:
		"Norn could not read the provider metadata. Check the URL, and that this instance can reach it.",
	certificate:
		"The signing certificate could not be read, or it has expired. Copy the current one from your provider.",
	request: "Norn could not build a sign-in request. Check the sign-in URL.",
	response: "The provider's response could not be parsed as SAML.",
	signature:
		"The response was unsigned, or was not signed by the certificate configured here. Norn will not accept either.",
	conditions:
		"The assertion arrived outside the window it is valid for. This is almost always clock skew between this instance and the provider.",
	replay: "That assertion has already been used. Each one is accepted exactly once.",
	attributes:
		"The assertion did not carry an email address. Check the attribute mapping and what the provider releases.",
};

function isSsoProblem(problem: SaveProblem): problem is SsoProblem {
	return "code" in problem && problem.code === "sso_failed";
}

export function saveFailure(problem: SaveProblem): SsoFailure {
	if (problem.status === 403) return { kind: "forbidden" };

	if (isSsoProblem(problem)) {
		return {
			kind: "stage",
			stage: problem.stage,
			message: problem.detail ?? stageAdvice[problem.stage],
			providerMessage: problem.providerMessage,
		};
	}

	return { kind: "unavailable", detail: problem.detail };
}

export function failureMessage(failure: SsoFailure): string {
	switch (failure.kind) {
		case "stage":
			return failure.message;
		case "forbidden":
			return "You may not change how this workspace signs people in.";
		case "unavailable":
			return failure.detail ?? "We could not reach the server. Nothing changed.";
	}
}

export function failureTitle(failure: SsoFailure): string {
	if (failure.kind !== "stage") return "Couldn’t complete single sign-on";

	return stageLabels[failure.stage];
}

export function endpointsFrom(connection: OidcConnection | null): OidcEndpoints {
	return (
		connection?.endpoints ?? {
			issuer: "",
			authorizationEndpoint: "",
			tokenEndpoint: "",
			jwksUri: "",
		}
	);
}

export function scopeText(scopes: string[]): string {
	return scopes.join(" ");
}

export function parseScopes(text: string): string[] {
	return text.split(/[\s,]+/).filter(Boolean);
}

export type SamlConnection = components["schemas"]["WorkspaceSamlConnection"];
export type SamlDescriptor = components["schemas"]["SamlDescriptor"];

export type SsoProviderConfiguration =
	| { kind: "loading" }
	| { kind: "unconfigured" }
	| { kind: "oidc"; connection: OidcConnection }
	| { kind: "saml"; connection: SamlConnection }
	| { kind: "forbidden" }
	| { kind: "unavailable" };

export const expiryWarningDays = 30;

export function certificateUrgent(daysLeft: number | undefined): boolean {
	return daysLeft !== undefined && daysLeft <= expiryWarningDays;
}

export function certificateLine(daysLeft: number | undefined): string {
	if (daysLeft === undefined) return "";
	if (daysLeft < 0) return `Expired ${Math.abs(daysLeft)} days ago`;
	if (daysLeft === 0) return "Expires today";
	if (daysLeft === 1) return "Expires tomorrow";

	return `Expires in ${daysLeft} days`;
}

export function certificateAdvice(daysLeft: number | undefined): string {
	if (daysLeft === undefined) return "";
	if (daysLeft < 0) {
		return "Nobody can sign in through this provider until the certificate is replaced.";
	}

	return "When it expires nobody will be able to sign in through this provider.";
}

export type AuthEnforcement = components["schemas"]["AuthEnforcement"];
export type EnforcementBlocker = components["schemas"]["EnforcementBlocker"];

export type Enforcement =
	| { kind: "loading" }
	| { kind: "available"; enforcing: boolean }
	| { kind: "blocked"; blocker: EnforcementBlocker }
	| { kind: "unavailable" };

export type RecoveryCodes =
	| { kind: "none" }
	| { kind: "issued"; codes: string[] };

export const blockerCopy: Record<EnforcementBlocker, string> = {
	no_connection: "Configure a provider above before requiring it.",
	not_verified:
		"Test the connection first. Requiring a provider nobody has proved works would lock everyone out at once.",
	no_linked_admin:
		"No administrator has signed in through this provider yet. At least one has to, so somebody can still administer this workspace afterwards.",
};

export function enforcementProblem(problem: PolicyProblem): EnforcementBlocker | null {
	if ("blocker" in problem && problem.blocker) return problem.blocker;

	return null;
}

export function oidcValues(connection: OidcConnection): SsoConnectionInput {
	return {
		issuer: connection.endpoints.issuer,
		manual: !connection.discovered,
		authorizationEndpoint: connection.endpoints.authorizationEndpoint,
		tokenEndpoint: connection.endpoints.tokenEndpoint,
		jwksUri: connection.endpoints.jwksUri,
		userinfoEndpoint: connection.endpoints.userinfoEndpoint ?? "",
		clientId: connection.clientId,
		clientSecret: "",
		scopes: scopeText(connection.scopes),
		groupsClaim: connection.groupsClaim ?? "",
		adminGroup: connection.adminGroup ?? "",
		provisioning: connection.provisioning,
	};
}

export function samlValues(connection: SamlConnection): SamlConnectionInput {
	return {
		source: connection.providerMetadataUrl ? "url" : "manual",
		metadataUrl: connection.providerMetadataUrl ?? "",
		metadata: "",
		entityId: connection.descriptor.entityId,
		ssoUrl: connection.descriptor.ssoUrl,
		certificate: connection.descriptor.certificates[0] ?? "",
		emailAttribute: connection.mapping.email ?? "",
		nameAttribute: connection.mapping.name ?? "",
		groupsAttribute: connection.mapping.groups ?? "",
		allowIdpInitiated: connection.allowIdpInitiated,
		adminGroup: connection.adminGroup ?? "",
		provisioning: connection.provisioning,
	};
}

export function oidcField(
	failure: SsoFailure,
	manual: boolean
): "issuer" | "authorizationEndpoint" | "jwksUri" | null {
	if (failure.kind !== "stage") return null;

	switch (failure.stage) {
		case "discovery":
			return "issuer";
		case "endpoints":
			return manual ? "authorizationEndpoint" : "issuer";
		case "jwks":
			return manual ? "jwksUri" : "issuer";
		default:
			return null;
	}
}

const samlSourceFields = { url: "metadataUrl", paste: "metadata", manual: null } as const;

export function samlField(
	failure: SsoFailure,
	source: SamlConnectionInput["source"]
): "metadataUrl" | "metadata" | "certificate" | "ssoUrl" | null {
	if (failure.kind !== "stage") return null;

	switch (failure.stage) {
		case "metadata":
			return samlSourceFields[source];
		case "certificate":
			return samlSourceFields[source] ?? "certificate";
		case "request":
			return samlSourceFields[source] ?? "ssoUrl";
		default:
			return null;
	}
}
