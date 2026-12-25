import type { RequestEvent } from "@sveltejs/kit";
import { actingOf, type SignedInAccount } from "#lib/account/accounts.js";
import { apiForEvent, hasSession } from "./server";

export function signedInAccounts(event: RequestEvent): Promise<SignedInAccount[]> {
	if (!hasSession(event.cookies)) return Promise.resolve([]);

	return apiForEvent(event)
		.GET("/accounts/signed-in")
		.then(({ data }) => data ?? [])
		.catch(() => []);
}

export function actingSlot(event: RequestEvent): Promise<string | null> {
	if (!hasSession(event.cookies)) return Promise.resolve(null);

	const from = askedFrom(event);

	return event.locals.signedIn.then(
		(accounts) => actingOf(accounts, from.url, from.workspace)?.slot ?? null
	);
}

type AskedFrom = { url: URL; workspace?: string };

// A remote query reaches the server under the address of the function, not of the page that called
// it. The page is what decides which signed-in account acts, and only the referrer still names it.
export function askedFrom(
	event: Pick<RequestEvent, "isRemoteRequest" | "params" | "request" | "url">
): AskedFrom {
	const page = event.isRemoteRequest ? event.request.headers.get("referer") : null;

	if (page && URL.canParse(page)) {
		const url = new URL(page);

		if (url.origin === event.url.origin) return { url, workspace: url.pathname.split("/")[1] };
	}

	return { url: event.url, workspace: event.params.workspace };
}
