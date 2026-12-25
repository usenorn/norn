import { redirect, type RequestEvent } from "@sveltejs/kit";
import { arrivalOf } from "#lib/account/landing.server.js";

export function addingAccount(url: URL): boolean {
	return url.searchParams.get("add") === "1";
}

// Reaching a sign-in form while already signed in is how a second account is added, so the bounce
// only applies when nothing asked for it — and it honours where the caller was going.
export async function leaveIfSignedIn({
	cookies,
	locals,
	url,
}: Pick<RequestEvent, "cookies" | "locals" | "url">): Promise<void> {
	if (addingAccount(url)) return;

	const slot = await locals.acting;

	if (!slot) return;

	redirect(
		307,
		await arrivalOf(() => locals.signedIn, slot, cookies, url.searchParams.get("return"))
	);
}
