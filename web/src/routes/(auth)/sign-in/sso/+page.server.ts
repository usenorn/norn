import { fail, redirect } from "@sveltejs/kit";
import { setError, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { authPath, safeReturn } from "#lib/auth/return-to.js";
import { beginSso, ssoWorkspace } from "#lib/auth/sign-in-step.js";
import { leaveIfSignedIn } from "#lib/auth/signed-in.server.js";
import { workspaceEntrySchema } from "#lib/auth/workspace-entry-schema.js";
import { reachWorkspaceSignIn, ssoEntryPoint, workspaceSlug } from "#lib/auth/workspace-sign-in.js";
import type { Actions, PageServerLoad } from "./$types";

const unknownWorkspace = "No workspace at that address. Check it with whoever invited you.";

export const load: PageServerLoad = async ({ cookies, locals, url }) => {
	await leaveIfSignedIn({ cookies, locals, url });

	return { form: await superValidate(zod4(workspaceEntrySchema)) };
};

export const actions: Actions = {
	default: async ({ locals, request, url }) => {
		const form = await superValidate(request, zod4(workspaceEntrySchema));

		if (!form.valid) return fail(400, { form });

		const slug = workspaceSlug(form.data.workspace);

		if (!slug) {
			return setError(form, "workspace", "Enter the workspace address you sign in at.");
		}

		const entry = await reachWorkspaceSignIn(locals.api, slug);

		if (entry.kind !== "ready") return setError(form, "workspace", unknownWorkspace);

		const { signIn } = entry;
		const provider = signIn.preferred === "sso" ? ssoWorkspace(signIn.options) : null;

		if (!provider) redirect(303, authPath(url, `/sign-in?workspace=${signIn.workspace}`));

		const returnTo = safeReturn(url.searchParams.get("return"));
		const { data } = await beginSso(locals.api, provider, returnTo);

		if (data) redirect(303, data.authorizationUrl, { external: true });

		redirect(303, ssoEntryPoint(provider.workspace, returnTo));
	},
};
