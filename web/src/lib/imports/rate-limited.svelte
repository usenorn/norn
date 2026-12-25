<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { onDateAndTime } from "#lib/time.js";
	import { waitLine } from "./imports";

	let {
		resumesAt,
		timezone,
		failure = null,
		onretry,
	}: {
		resumesAt?: string;
		timezone: string;
		failure?: string | null;
		onretry: () => Promise<void>;
	} = $props();

	let retrying = $state(false);
	let left = $state<number | null>(null);

	const waiting = $derived(left !== null && left > 0);

	async function retry() {
		if (retrying) return;

		retrying = true;

		try {
			await onretry();
		} finally {
			retrying = false;
		}
	}

	$effect(() => {
		if (!resumesAt) return;

		const until = Date.parse(resumesAt);
		const count = () => {
			left = Math.max(0, Math.ceil((until - Date.now()) / 1000));

			if (left > 0) return;

			clearInterval(timer);
			void retry();
		};
		const timer = setInterval(count, 1000);

		left = Math.max(0, Math.ceil((until - Date.now()) / 1000));

		return () => clearInterval(timer);
	});
</script>

<section class="flex flex-col gap-4 rounded-lg border border-warning/40 p-4">
	<div class="flex flex-col gap-1">
		<Heading>The source is throttling this instance</Heading>
		<SupportingText>
			{#if resumesAt}
				It has asked to be left alone until {onDateAndTime(resumesAt, timezone)}. Nothing is lost —
				what was already read stays read, and the run picks up where it stopped.
			{:else}
				It has asked to be left alone for a while. Nothing is lost — what was already read stays
				read, and the run picks up where it stopped.
			{/if}
		</SupportingText>
	</div>

	<div class="flex flex-wrap items-center gap-3">
		<Button variant="secondary" size="sm" loading={retrying} disabled={waiting} onclick={retry}>
			Ask the source again
		</Button>
		{#if waiting && left !== null}
			<SupportingText size="caption">Norn asks again by itself in {waitLine(left)}.</SupportingText>
		{/if}
	</div>
	<ControlFailure line={failure} />
</section>
