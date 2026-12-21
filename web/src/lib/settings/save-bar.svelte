<script lang="ts">
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import { Button } from "#lib/components/ui/button/index.js";
	import { saveBarLabel, type SaveBar } from "#lib/workspace/settings.js";

	let {
		bar,
		formId,
		onsave,
		ondiscard,
	}: { bar: SaveBar; ondiscard: () => void } & (
		| { formId: string; onsave?: never }
		| { formId?: never; onsave: () => void }
	) = $props();

	const saving = $derived(bar.kind === "saving");
	const conflict = $derived(bar.kind === "conflict");
</script>

{#if bar.kind !== "hidden"}
	<div
		class="settings-column animate-lift absolute inset-x-0 bottom-[calc(--spacing(3)+env(safe-area-inset-bottom))] z-10 flex flex-col gap-2 rounded-lg border border-line-default bg-popover p-3 shadow-lg sm:flex-row sm:items-center"
		role="status"
	>
		<span
			class={[
				"flex min-w-0 flex-1 items-center gap-2 text-sm leading-5",
				conflict ? "text-destructive" : saving ? "text-muted-foreground" : "text-ink-700",
			]}
		>
			{#if conflict}
				<CircleAlert class="size-icon-row shrink-0" aria-hidden="true" />
			{/if}
			{saveBarLabel(bar)}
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
