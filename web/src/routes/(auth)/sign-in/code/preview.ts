import type { CodeResend, SignInCodeFailure } from "#lib/auth/types.js";

export type SignInCodePreview = {
	failure?: SignInCodeFailure;
	email?: string;
	resend?: CodeResend["kind"];
};

export const signInCodePreviewStates: Record<string, SignInCodePreview> = import.meta.env.DEV
	? {
			default: {},
			sent: { email: "rae@northwind.co" },
			incorrect: { email: "rae@northwind.co", failure: { kind: "incorrect", attemptsLeft: 4 } },
			last_attempt: {
				email: "rae@northwind.co",
				failure: { kind: "incorrect", attemptsLeft: 1 },
			},
			spent: { email: "rae@northwind.co", failure: { kind: "spent" } },
			limited: { email: "rae@northwind.co", failure: { kind: "rate_limited" } },
			unavailable: { email: "rae@northwind.co", failure: { kind: "unavailable" } },
			resent: { email: "rae@northwind.co", resend: "sent" },
			resend_too_soon: { email: "rae@northwind.co", resend: "too_soon" },
			resend_ended: { email: "rae@northwind.co", resend: "ended" },
			resend_unavailable: { email: "rae@northwind.co", resend: "unavailable" },
		}
	: {};
