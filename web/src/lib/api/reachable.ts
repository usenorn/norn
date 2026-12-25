const trustedForMs = 3_000;
const patienceMs = 10_000;
const probe = "/_app/version.json";

let heardAt = Number.NEGATIVE_INFINITY;

export function heard() {
	heardAt = Date.now();
}

export function unheard() {
	heardAt = Number.NEGATIVE_INFINITY;
}

export async function reachable(): Promise<boolean> {
	if (Date.now() - heardAt < trustedForMs) return true;

	try {
		const answer = await fetch(probe, {
			cache: "no-store",
			signal: AbortSignal.timeout(patienceMs),
		});

		if (answer.status >= 500) return false;
	} catch {
		return false;
	}

	heard();

	return true;
}
