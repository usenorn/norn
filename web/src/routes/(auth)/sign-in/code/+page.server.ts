import { fail, redirect } from "@sveltejs/kit";
import { message, superValidate, type Infer } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { arrivalAfterSignIn } from "#lib/account/landing.server.js";
import {
	codeDelivery,
	deliveryOf,
	forgetDelivery,
	rememberDelivery,
} from "#lib/auth/code-delivery.server.js";
import { resendCodeSchema, signInCodeSchema } from "#lib/auth/sign-in-code-schema.js";
import { codeResendFailure, signInCodeFailure } from "#lib/auth/sign-in-code.js";
import { authPath } from "#lib/auth/return-to.js";
import { leaveIfSignedIn } from "#lib/auth/signed-in.server.js";
import type { CodeResend, SignInCodeFailure } from "#lib/auth/types.js";
import type { Actions, PageServerLoad } from "./$types";

type CodeForm = Infer<typeof signInCodeSchema>;
type ResendForm = Infer<typeof resendCodeSchema>;

const codeFormId = "sign-in-code";
const resendFormId = "resend-code";

export const load: PageServerLoad = async ({ cookies, locals, url }) => {
	await leaveIfSignedIn({ cookies, locals, url });

	const challengeId = url.searchParams.get("challenge") ?? "";

	if (!challengeId) redirect(303, authPath(url, "/sign-in"));

	return {
		form: await superValidate<CodeForm, SignInCodeFailure>(
			{ challengeId },
			zod4(signInCodeSchema),
			{ id: codeFormId, errors: false }
		),
		resendForm: await superValidate<ResendForm, CodeResend>(
			{ challengeId },
			zod4(resendCodeSchema),
			{ id: resendFormId }
		),
		delivery: codeDelivery(cookies, challengeId),
	};
};

export const actions: Actions = {
	verify: async ({ cookies, locals, request, url }) => {
		const form = await superValidate<CodeForm, SignInCodeFailure>(request, zod4(signInCodeSchema), {
			id: codeFormId,
		});

		const { challengeId, code } = form.data;
		form.data.code = "";

		if (!form.valid) return fail(400, { form });

		const { data, error } = await locals.api.POST("/auth/login/verify", {
			body: { challengeId, code },
		});

		if (error || !data) {
			return message(form, error ? signInCodeFailure(error) : { kind: "unavailable" }, {
				status: 401,
			});
		}

		forgetDelivery(cookies, challengeId);
		redirect(
			303,
			await arrivalAfterSignIn({ cookies, locals }, data.slot, url.searchParams.get("return"))
		);
	},

	resend: async ({ cookies, locals, request }) => {
		const form = await superValidate<ResendForm, CodeResend>(request, zod4(resendCodeSchema), {
			id: resendFormId,
		});

		if (!form.valid) return fail(400, { form });

		const { data, response } = await locals.api.POST("/auth/login/resend", { body: form.data });

		if (!data) return message(form, codeResendFailure(response.status), { status: 400 });

		rememberDelivery(cookies, data);

		return message(form, { kind: "sent", delivery: deliveryOf(data) });
	},
};
