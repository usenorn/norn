import { fail } from "@sveltejs/kit";
import { message, setError, superValidate, type Infer } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { createWebhookSchema } from "#lib/webhooks/webhook-schema.js";
import {
	chosenEvents,
	failureMessage,
	webhookFailure,
	type CreateWebhookOutcome,
	type WebhooksView,
} from "#lib/webhooks/webhooks.js";
import type { Client } from "openapi-fetch";
import type { paths } from "#lib/api/dashboard.gen.js";
import { keys } from "#lib/api/keys.js";
import type { Actions, PageServerLoad } from "./$types";

type CreateForm = Infer<typeof createWebhookSchema>;

const createFormId = "create-webhook-form";

export const load: PageServerLoad = async ({ depends, route, locals, params, url }) => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();
	const [view, form] = await Promise.all([
		readWebhooks(locals.api, workspace.id),
		superValidate<CreateForm, CreateWebhookOutcome>(zod4(createWebhookSchema), {
			id: createFormId,
		}),
	]);

	return { view, form };
};

async function readWebhooks(api: Client<paths>, workspaceId: string): Promise<WebhooksView> {
	const { data, response } = await api.GET("/workspaces/{workspaceId}/webhooks", {
		params: { path: { workspaceId } },
	});

	if (response.status === 403) return { kind: "forbidden" };
	if (response.status === 503) return { kind: "signing_unavailable" };
	if (!data) return { kind: "unavailable" };

	return data.length === 0 ? { kind: "empty" } : { kind: "list", webhooks: data };
}

export const actions: Actions = {
	create: async ({ locals, request, params, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<CreateForm, CreateWebhookOutcome>(
			request,
			zod4(createWebhookSchema),
			{ id: createFormId }
		);

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();
		const { data, error, response } = await locals.api.POST("/workspaces/{workspaceId}/webhooks", {
			params: { path: { workspaceId: workspace.id } },
			body: {
				name: form.data.name,
				url: form.data.url,
				events: chosenEvents(form.data.events),
			},
		});

		if (data) {
			return message(form, { kind: "created", webhook: data.webhook, secret: data.secret });
		}

		const failure = error ? webhookFailure(error) : { kind: "unavailable" as const };

		if (failure.kind === "destination_refused") {
			return setError(form, "url", failureMessage(failure));
		}

		return message(form, { kind: "failed", failure }, { status: response.status >= 500 ? 500 : 400 });
	},
};
