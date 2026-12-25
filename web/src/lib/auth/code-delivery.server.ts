import type { Cookies } from "@sveltejs/kit";
import type { components } from "#lib/api/dashboard.gen.js";
import type { CodeDelivery } from "./types";

type Challenge = components["schemas"]["SignInChallenge"];

const name = "norn_code_delivery";
const path = "/sign-in/code";

export function rememberDelivery(cookies: Cookies, challenge: Challenge) {
	const { challengeId, email, expiresAt, resendableAt } = challenge;

	cookies.set(name, new URLSearchParams({ challengeId, email, expiresAt, resendableAt }).toString(), {
		path,
		httpOnly: true,
		sameSite: "lax",
		expires: new Date(expiresAt),
	});
}

export function deliveryOf({ email, expiresAt, resendableAt }: Omit<Challenge, "challengeId">): CodeDelivery {
	return { email, remaining: until(expiresAt), resendIn: until(resendableAt) };
}

export function codeDelivery(cookies: Cookies, challengeId: string): CodeDelivery | null {
	const fields = new URLSearchParams(cookies.get(name));
	const email = fields.get("email");
	const expiresAt = fields.get("expiresAt") ?? "";
	const resendableAt = fields.get("resendableAt") ?? "";

	if (fields.get("challengeId") !== challengeId || !email) return null;
	if (!Number.isFinite(Date.parse(expiresAt)) || !Number.isFinite(Date.parse(resendableAt))) return null;

	return deliveryOf({ email, expiresAt, resendableAt });
}

export function forgetDelivery(cookies: Cookies, challengeId: string) {
	if (codeDelivery(cookies, challengeId)) cookies.delete(name, { path });
}

function until(moment: string): number {
	return Math.max(0, Date.parse(moment) - Date.now());
}
