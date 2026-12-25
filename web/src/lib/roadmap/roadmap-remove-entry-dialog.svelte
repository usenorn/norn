<script lang="ts">
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import * as AlertDialog from "#lib/components/ui/alert-dialog/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import type { RoadmapEntry } from "./admin";

	let {
		entry,
		entries,
		removing: shown = false,
		onconfirm,
		oncancel,
	}: {
		entry: RoadmapEntry | undefined;
		entries: RoadmapEntry[];
		removing?: boolean;
		onconfirm: (entry: RoadmapEntry) => Promise<string | null>;
		oncancel: () => void;
	} = $props();

	const nested = $derived(
		entry?.kind === "project"
			? entries.filter((candidate) => candidate.kind === "issue" && candidate.parentEntryId === entry.id).length
			: 0
	);
	const named = $derived(entry?.publicTitle || entry?.source?.label || "this entry");

	let asking = $state(false);
	let refused = $state.raw<{ entryId: string; line: string } | null>(null);

	const removing = $derived(shown || asking);
	const failure = $derived(refused && refused.entryId === entry?.id ? refused.line : null);

	async function confirm() {
		if (asking || !entry) return;

		const { id: entryId } = entry;

		asking = true;
		refused = null;

		try {
			const line = await onconfirm(entry);

			if (line === null) oncancel();
			else refused = { entryId, line };
		} finally {
			asking = false;
		}
	}

	function leave() {
		refused = null;
		oncancel();
	}
</script>

<AlertDialog.Root
	open={entry !== undefined}
	onOpenChange={(next) => {
		if (!next && !removing) leave();
	}}
>
	<AlertDialog.Content size="sm">
		<AlertDialog.Header>
			<Eyebrow tone={entry?.published ? "danger" : "muted"}>{entry?.published ? "Leaves the public page now" : "Not public yet"}</Eyebrow>
			<AlertDialog.Title>Remove {named}</AlertDialog.Title>
			<AlertDialog.Description>
				{#if entry?.published}
					It disappears from the draft and from the public roadmap at once. You do not need to publish.
				{:else}
					It disappears from the draft. Nothing public changes.
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>

		{#if nested > 0}
			<SupportingText>
				{nested === 1 ? "The issue" : `The ${nested} issues`} selected under it stay on the roadmap, listed under Other
				planned work.
			</SupportingText>
		{/if}

		{#if failure}
			<Notice variant="destructive" title="That did not go through">{failure}</Notice>
		{/if}

		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={removing}>Cancel</AlertDialog.Cancel>
			<Button variant="destructive" loading={removing} onclick={confirm}>
				{removing ? "Removing" : "Remove"}
			</Button>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
