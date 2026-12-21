import { fail, redirect } from "@sveltejs/kit";
import { message, superValidate, type Infer } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { signInCodeSchema } from "#lib/auth/sign-in-code-schema.js";
import { codeDelivery, forgetDelivery } from "#lib/auth/code-delivery.server.js";
import { signInCodeFailure } from "#lib/auth/sign-in-code.js";
import { safeReturn } from "#lib/auth/return-to.js";
import { withSlot } from "#lib/account/accounts.js";
import { leaveIfSignedIn } from "#lib/auth/signed-in.js";
import type { SignInCodeFailure } from "#lib/auth/types.js";
import type { Actions, PageServerLoad } from "./$types";

type CodeForm = Infer<typeof signInCodeSchema>;

export const load: PageServerLoad = async ({ cookies, locals, url }) => {
	await leaveIfSignedIn(locals, url);

	const challengeId = url.searchParams.get("challenge") ?? "";

	if (!challengeId) redirect(303, "/sign-in");

	const form = await superValidate<CodeForm, SignInCodeFailure>(zod4(signInCodeSchema));

	form.data.challengeId = challengeId;

	return { form, delivery: codeDelivery(cookies, challengeId) };
};

export const actions: Actions = {
	default: async ({ cookies, locals, request, url }) => {
		const form = await superValidate<CodeForm, SignInCodeFailure>(request, zod4(signInCodeSchema));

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
		redirect(303, withSlot(safeReturn(url.searchParams.get("return")), data.slot));
	},
};
