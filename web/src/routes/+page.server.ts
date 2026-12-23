import { redirect } from "@sveltejs/kit";
import { landing } from "#lib/account/landing.server.js";
import type { PageServerLoad } from "./$types";

export const load: PageServerLoad = async ({ cookies, parent }) => {
	const { accounts, acting } = await parent();
	const signedIn =
		accounts.find((candidate) => candidate.account.id === acting?.accountId) ?? accounts[0];

	if (!acting || !signedIn) redirect(307, "/sign-in");

	redirect(307, landing(signedIn, acting.slot, cookies));
};
