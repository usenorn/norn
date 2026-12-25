<script lang="ts">
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { failureMessage, failureTitle, type ImportFailure } from "./imports";

	let { failure }: { failure: ImportFailure | null | undefined } = $props();
</script>

{#if failure}
	<Alert.Root variant={failure.kind === "would_triage" ? "warning" : "destructive"}>
		<TriangleAlert aria-hidden="true" />
		<Alert.Title>{failureTitle(failure)}</Alert.Title>
		<Alert.Description>{failureMessage(failure)}</Alert.Description>
	</Alert.Root>
{/if}
