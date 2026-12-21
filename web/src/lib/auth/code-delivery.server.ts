import type { Cookies } from "@sveltejs/kit";
import type { components } from "#lib/api/dashboard.gen.js";

const name = "norn_code_delivery";
const path = "/sign-in/code";

export function rememberDelivery(cookies: Cookies, challenge: components["schemas"]["SignInChallenge"]) {
	const { challengeId, email, expiresAt } = challenge;
	cookies.set(name, new URLSearchParams({ challengeId, email, expiresAt }).toString(), {
		path,
		httpOnly: true,
		sameSite: "lax",
		expires: new Date(expiresAt),
	});
}

export function codeDelivery(cookies: Cookies, challengeId: string) {
	const fields = new URLSearchParams(cookies.get(name));
	if (fields.get("challengeId") !== challengeId) return null;

	const email = fields.get("email");
	const expires = Date.parse(fields.get("expiresAt") ?? "");
	if (!email || !Number.isFinite(expires)) return null;

	return { email, remaining: Math.max(0, expires - Date.now()) };
}

export function forgetDelivery(cookies: Cookies, challengeId: string) {
	if (codeDelivery(cookies, challengeId)) cookies.delete(name, { path });
}
