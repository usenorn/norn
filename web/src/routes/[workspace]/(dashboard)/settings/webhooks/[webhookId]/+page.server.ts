import { fail } from "@sveltejs/kit";
import type { Client } from "openapi-fetch";
import { message, setError, superValidate, type Infer } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import type { paths } from "#lib/api/dashboard.gen.js";
import { keys } from "#lib/api/keys.js";
import { editWebhookSchema } from "#lib/webhooks/webhook-schema.js";
import {
	chosenEvents,
	deliveriesPage,
	failureMessage,
	webhookFailure,
	type SaveWebhookOutcome,
	type WebhookDetailView,
} from "#lib/webhooks/webhooks.js";
import type { Actions, PageServerLoad } from "./$types";

type EditForm = Infer<typeof editWebhookSchema>;

const editFormId = "edit-webhook-form";

export const load: PageServerLoad = async ({ depends, route, locals, params, url }) => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();
	const view = await readWebhook(locals.api, workspace.id, params.webhookId);
	const form = await superValidate<EditForm, SaveWebhookOutcome>(
		view.kind === "detail" ? { url: view.webhook.url, events: view.webhook.events } : undefined,
		zod4(editWebhookSchema),
		{ id: editFormId, errors: false }
	);

	return { view, form };
};

async function readWebhook(
	api: Client<paths>,
	workspaceId: string,
	webhookId: string
): Promise<WebhookDetailView> {
	const path = { workspaceId, webhookId };
	const [webhook, log] = await Promise.all([
		api.GET("/workspaces/{workspaceId}/webhooks/{webhookId}", { params: { path } }),
		api.GET("/workspaces/{workspaceId}/webhooks/{webhookId}/deliveries", {
			params: { path, query: { limit: deliveriesPage } },
		}),
	]);

	if (webhook.data) {
		return {
			kind: "detail",
			webhook: webhook.data,
			deliveries: log.data?.deliveries ?? null,
			nextCursor: log.data?.nextCursor,
		};
	}

	if (webhook.response.status === 403) return { kind: "forbidden" };

	return { kind: webhook.response.status === 404 ? "not_found" : "unavailable" };
}

export const actions: Actions = {
	save: async ({ locals, params, request, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<EditForm, SaveWebhookOutcome>(
			request,
			zod4(editWebhookSchema),
			{ id: editFormId }
		);

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();
		const { data, error, response } = await locals.api.PATCH(
			"/workspaces/{workspaceId}/webhooks/{webhookId}",
			{
				params: { path: { workspaceId: workspace.id, webhookId: params.webhookId } },
				body: { url: form.data.url, events: chosenEvents(form.data.events) },
			}
		);

		if (data) return message(form, { kind: "saved" });

		const failure = error ? webhookFailure(error) : { kind: "unavailable" as const };

		if (failure.kind === "destination_refused") {
			return setError(form, "url", failureMessage(failure));
		}

		return message(form, { kind: "failed", failure }, { status: response.status >= 500 ? 500 : 400 });
	},
};
