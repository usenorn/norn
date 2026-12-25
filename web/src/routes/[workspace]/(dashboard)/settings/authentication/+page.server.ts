import { fail } from "@sveltejs/kit";
import type { Client } from "openapi-fetch";
import { message, setError, superValidate, type Infer } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { keys } from "#lib/api/keys.js";
import type { paths } from "#lib/api/dashboard.gen.js";
import { readDomains } from "#lib/workspace/domains.js";
import { samlConnectionSchema } from "#lib/workspace/saml-schema.js";
import { ssoConnectionSchema } from "#lib/workspace/sso-schema.js";
import {
	failureMessage,
	oidcField,
	oidcValues,
	parseScopes,
	samlField,
	samlValues,
	saveFailure,
	type Enforcement,
	type SsoOutcome,
	type SsoProviderConfiguration,
} from "#lib/workspace/sso.js";
import type { Actions, PageServerLoad } from "./$types";

type OidcForm = Infer<typeof ssoConnectionSchema>;
type SamlForm = Infer<typeof samlConnectionSchema>;

const oidcFormId = "sso-connection-form";
const samlFormId = "saml-connection-form";

const unreachable: SsoOutcome = { kind: "failed", failure: { kind: "unavailable" } };

export const load: PageServerLoad = async ({ depends, route, locals, params, url }) => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	const [configuration, enforcement, domains] = await Promise.all([
		readConfiguration(locals.api, workspace.id),
		readEnforcement(locals.api, workspace.id),
		readDomains(locals.api, workspace.id),
	]);
	const [oidcForm, samlForm] = await Promise.all([
		superValidate<OidcForm, SsoOutcome>(
			configuration.kind === "oidc" ? oidcValues(configuration.connection) : undefined,
			zod4(ssoConnectionSchema),
			{ id: oidcFormId, errors: false }
		),
		superValidate<SamlForm, SsoOutcome>(
			configuration.kind === "saml" ? samlValues(configuration.connection) : undefined,
			zod4(samlConnectionSchema),
			{ id: samlFormId, errors: false }
		),
	]);

	return { configuration, enforcement, domains, oidcForm, samlForm };
};

async function readConfiguration(
	api: Client<paths>,
	workspaceId: string
): Promise<SsoProviderConfiguration> {
	const params = { path: { workspaceId } };

	const { data: chosen, error } = await api.GET("/workspaces/{workspaceId}/sso", { params });

	if (error) {
		if (error.status === 404) return { kind: "unconfigured" };

		return { kind: error.status === 403 ? "forbidden" : "unavailable" };
	}

	if (chosen?.protocol === "saml") {
		const { data } = await api.GET("/workspaces/{workspaceId}/sso/saml", { params });

		return data ? { kind: "saml", connection: data } : { kind: "unavailable" };
	}

	const { data } = await api.GET("/workspaces/{workspaceId}/sso/oidc", { params });

	return data ? { kind: "oidc", connection: data } : { kind: "unavailable" };
}

async function readEnforcement(api: Client<paths>, workspaceId: string): Promise<Enforcement> {
	const { data, error } = await api.GET("/workspaces/{workspaceId}/auth-policy", {
		params: { path: { workspaceId } },
	});

	if (error || !data) return { kind: "unavailable" };

	return { kind: "available", enforcing: data.enforcement === "sso" };
}

export const actions: Actions = {
	oidc: async ({ locals, request, params, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<OidcForm, SsoOutcome>(request, zod4(ssoConnectionSchema), {
			id: oidcFormId,
		});

		const clientSecret = form.data.clientSecret;

		form.data.clientSecret = "";

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();

		const { data, error } = await locals.api.PUT("/workspaces/{workspaceId}/sso/oidc", {
			params: { path: { workspaceId: workspace.id } },
			body: {
				issuer: form.data.issuer,
				endpoints: form.data.manual
					? {
							issuer: form.data.issuer,
							authorizationEndpoint: form.data.authorizationEndpoint,
							tokenEndpoint: form.data.tokenEndpoint,
							jwksUri: form.data.jwksUri,
							userinfoEndpoint: form.data.userinfoEndpoint || undefined,
						}
					: undefined,
				clientId: form.data.clientId,
				clientSecret: clientSecret || undefined,
				scopes: parseScopes(form.data.scopes),
				groupsClaim: form.data.groupsClaim || undefined,
				adminGroup: form.data.adminGroup || undefined,
				provisioning: form.data.provisioning,
			},
		});

		if (error) {
			const failure = saveFailure(error);

			const field = oidcField(failure, form.data.manual);

			if (field) setError(form, field, failureMessage(failure));

			return message(form, { kind: "failed", failure }, { status: 400 });
		}

		if (!data) return message(form, unreachable, { status: 500 });

		return message(form, { kind: "saved" });
	},

	saml: async ({ locals, request, params, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<SamlForm, SsoOutcome>(request, zod4(samlConnectionSchema), {
			id: samlFormId,
		});

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();

		const { data, error } = await locals.api.PUT("/workspaces/{workspaceId}/sso/saml", {
			params: { path: { workspaceId: workspace.id } },
			body: {
				metadataUrl: form.data.source === "url" ? form.data.metadataUrl : undefined,
				metadata: form.data.source === "paste" ? form.data.metadata : undefined,
				descriptor:
					form.data.source === "manual"
						? {
								entityId: form.data.entityId,
								ssoUrl: form.data.ssoUrl,
								certificates: [form.data.certificate],
								expiresAt: new Date().toISOString(),
							}
						: undefined,
				allowIdpInitiated: form.data.allowIdpInitiated,
				provisioning: form.data.provisioning,
				adminGroup: form.data.adminGroup || undefined,
				mapping: {
					email: form.data.emailAttribute || undefined,
					name: form.data.nameAttribute || undefined,
					groups: form.data.groupsAttribute || undefined,
				},
			},
		});

		if (error) {
			const failure = saveFailure(error);
			const field = samlField(failure, form.data.source);

			if (field) setError(form, field, failureMessage(failure));

			return message(form, { kind: "failed", failure }, { status: 400 });
		}

		if (!data) return message(form, unreachable, { status: 500 });

		return message(form, { kind: "saved" });
	},
};
