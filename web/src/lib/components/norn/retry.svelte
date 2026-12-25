<script lang="ts">
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import { Button } from "#lib/components/ui/button/index.js";

	let {
		label = "Try again",
		variant = "secondary",
		source,
	}: { label?: string; variant?: "secondary" | "outline"; source?: string } = $props();

	let asking = $state(false);

	async function again() {
		asking = true;

		try {
			await invalidate(source ?? keys.page(page.route.id));
		} finally {
			asking = false;
		}
	}
</script>

<Button {variant} size="sm" onclick={again} loading={asking}>
	{label}
</Button>
