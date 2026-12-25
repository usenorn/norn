import { error, redirect } from "@sveltejs/kit";
import { sessionParam } from "#lib/account/accounts.js";
import { landing } from "#lib/account/landing.server.js";
import type { Actions, PageServerLoad } from "./$types";

export const load: PageServerLoad = () => {
	redirect(307, "/");
};

const stillSignedIn = "You are still signed in. Norn could not finish signing you out, so try again.";

function confirm(response: Response) {
	if (!response.ok && response.status !== 401) error(503, stillSignedIn);
}

export const actions: Actions = {
	default: async ({ cookies, locals, url }) => {
		const all = url.searchParams.get("scope") === "all";
		const slot = url.searchParams.get(sessionParam);

		// Resolved before the call, because the logout response rewrites the cookie jar the
		// directory would otherwise be read through.
		const before = await locals.signedIn;

		if (all) {
			confirm((await locals.api.DELETE("/accounts/signed-in")).response);
			redirect(303, "/sign-in");
		}

		const client = slot ? locals.apiAs(slot) : locals.api;

		confirm((await client.POST("/auth/logout")).response);

		const next = before.find((account) => account.defaultSlot !== slot);

		redirect(303, next ? landing(next, next.defaultSlot, cookies) : "/sign-in");
	},
};
