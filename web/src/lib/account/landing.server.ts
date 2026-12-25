import type { Cookies, RequestEvent } from "@sveltejs/kit";
import { safeReturn } from "#lib/auth/return-to.js";
import { workspacePath } from "#lib/workspace/navigation.js";
import { accountOfSlot, withSlot, type SignedInAccount } from "./accounts";
import { lastWorkspaceCookie, rememberedWorkspace } from "./last-workspace";

export function landing(signedIn: SignedInAccount, slot: string, cookies: Pick<Cookies, "get">): string {
	const reached = signedIn.workspaces;
	const chosen =
		rememberedWorkspace(reached, cookies.get(lastWorkspaceCookie(signedIn.account.id))) ?? reached[0];

	return chosen
		? withSlot(workspacePath(chosen.workspace.slug, "/my-tasks"), chosen.slot)
		: withSlot("/create-workspace", slot);
}

export async function arrivalOf(
	accounts: () => Promise<SignedInAccount[]>,
	slot: string,
	cookies: Pick<Cookies, "get">,
	requested: string | null
): Promise<string> {
	const wanted = safeReturn(requested);

	if (wanted !== "/") return withSlot(wanted, slot);

	const signedIn = accountOfSlot(await accounts(), slot);

	return signedIn ? landing(signedIn, slot, cookies) : withSlot("/", slot);
}

export function arrivalAfterSignIn(
	{ cookies, locals }: Pick<RequestEvent, "cookies" | "locals">,
	slot: string,
	requested: string | null
): Promise<string> {
	const accounts = async () => (await locals.apiAs(slot).GET("/accounts/signed-in")).data ?? [];

	return arrivalOf(accounts, slot, cookies, requested);
}
