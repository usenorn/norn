import { invalidate as rerun } from "$app/navigation";
import { navigating, page } from "$app/state";
import { reachable } from "./reachable.js";

export const owedRetryMs = 5_000;

const owed = new Set<string>();

let retrying = false;

// SvelteKit replaces the whole page with an error when a load cannot be fetched, along with
// everything typed on it, so a refresh waits for a connection. It also throws away what an
// invalidation loaded when a navigation finishes first, so that one is asked for again.
export async function invalidate(key: string): Promise<void> {
	for (;;) {
		await navigating.complete?.catch(() => {});

		if (!(await reachable())) return owe(key);

		const shown = page.url.href;

		await rerun(key);

		if (navigating.to === null && page.url.href === shown) return;
	}
}

function owe(key: string) {
	owed.add(key);

	if (retrying) return;

	retrying = true;
	setTimeout(settle, owedRetryMs);
}

function settle() {
	const keys = [...owed];

	retrying = false;
	owed.clear();

	for (const key of keys) void invalidate(key);
}
