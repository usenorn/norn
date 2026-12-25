<script lang="ts">
	import { afterNavigate, beforeNavigate, type BeforeNavigate } from "$app/navigation";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { resumeNavigation } from "#lib/resume-navigation.js";
	import { saveBarLabel, type SaveBar } from "#lib/workspace/settings.js";

	let {
		bar,
		formId,
		onsave,
		ondiscard,
		failure = null,
	}: { bar: SaveBar; failure?: string | null; ondiscard: () => void } & (
		| { formId: string; onsave?: never }
		| { formId?: never; onsave: () => void }
	) = $props();

	const saving = $derived(bar.kind === "saving");
	const conflict = $derived(bar.kind === "conflict");
	const failed = $derived(failure !== null && !saving);

	let destination = $state.raw<BeforeNavigate | null>(null);
	let resuming = false;

	beforeNavigate((navigation) => {
		if (resuming || bar.kind === "hidden") return;
		if (saving && navigation.type === "goto") return;
		if (navigation.to?.url.pathname === navigation.from?.url.pathname) return;

		navigation.cancel();
		if (navigation.type !== "leave") destination = navigation;
	});

	afterNavigate(() => {
		resuming = false;
	});

	$effect(() => {
		if (bar.kind === "hidden" && !failed && destination) void abandon();
	});

	async function abandon(): Promise<null> {
		const heading = destination;

		destination = null;
		resuming = true;
		if (heading) resumeNavigation(heading);

		return null;
	}
</script>

<ConfirmDialog
	bind:open={
		() => destination !== null && !saving,
		(open) => {
			if (!open) destination = null;
		}
	}
	title="Leave without saving?"
	description="Your changes to these settings are not saved. Leaving now throws them away."
	action="Leave without saving"
	onconfirm={abandon}
/>

{#if bar.kind !== "hidden" || failed}
	<div
		class="settings-column animate-lift absolute inset-x-0 bottom-[calc(--spacing(3)+env(safe-area-inset-bottom))] z-10 flex flex-col gap-2 rounded-lg border border-line-default bg-popover p-3 shadow-lg sm:flex-row sm:items-center"
		role="status"
	>
		<span
			class={[
				"flex min-w-0 flex-1 items-center gap-2 text-sm leading-5",
				conflict || failed ? "text-destructive" : saving ? "text-muted-foreground" : "text-ink-700",
			]}
		>
			{#if conflict || failed}
				<CircleAlert class="size-icon-row shrink-0" aria-hidden="true" />
			{/if}
			{#if failed}
				<span role="alert">Couldn’t save. {failure}</span>
			{:else}
				{saveBarLabel(bar)}
			{/if}
		</span>
		<div class="flex items-center justify-end gap-2">
			<Button variant="ghost" disabled={saving} onclick={ondiscard}>Discard</Button>
			<Button
				type={onsave ? "button" : "submit"}
				onclick={onsave}
				form={formId}
				class="min-w-30"
				loading={saving}
				disabled={conflict}
				data-settings-save
				aria-keyshortcuts="Meta+s Control+s"
			>
				{saving ? "Saving" : "Save changes"}
			</Button>
		</div>
	</div>
{/if}
