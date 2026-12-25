<script lang="ts">
	import { afterNavigate, beforeNavigate, type BeforeNavigate } from "$app/navigation";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import { resumeNavigation } from "#lib/resume-navigation.js";

	let { unsaved, description }: { unsaved: boolean; description: string } = $props();

	let destination = $state.raw<BeforeNavigate | null>(null);
	let resuming = false;

	beforeNavigate((navigation) => {
		if (resuming || !unsaved) return;
		if (navigation.to?.url.pathname === navigation.from?.url.pathname) return;

		navigation.cancel();
		if (navigation.type !== "leave") destination = navigation;
	});

	afterNavigate(() => {
		resuming = false;
	});

	async function leave(): Promise<null> {
		const heading = destination;

		destination = null;
		resuming = true;
		if (heading) resumeNavigation(heading);

		return null;
	}
</script>

<ConfirmDialog
	bind:open={
		() => destination !== null,
		(open) => {
			if (!open) destination = null;
		}
	}
	title="Leave without saving?"
	{description}
	action="Leave without saving"
	onconfirm={leave}
/>
