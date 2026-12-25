import { invalidate as rerun } from "$app/navigation";
import { navigating, page } from "$app/state";

// SvelteKit throws away what an invalidation loaded when a navigation finishes first, and forgets
// that it was asked for. Loads the navigation did not repeat would then keep showing the old answer.
export async function invalidate(key: string): Promise<void> {
	for (;;) {
		await navigating.complete?.catch(() => {});

		const shown = page.url.href;

		await rerun(key);

		if (navigating.to === null && page.url.href === shown) return;
	}
}
