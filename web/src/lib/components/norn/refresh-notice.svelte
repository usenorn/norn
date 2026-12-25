<script lang="ts">
	import type { Snippet } from "svelte";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import { reachable } from "#lib/api/reachable.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";

	let {
		title,
		children,
		onrefresh,
	}: { title: string; children: Snippet; onrefresh: () => Promise<unknown> } = $props();

	let refreshing = $state(false);
	let unreachable = $state(false);

	async function refresh() {
		refreshing = true;

		try {
			unreachable = !(await reachable());

			if (!unreachable) await onrefresh();
		} finally {
			refreshing = false;
		}
	}
</script>

<div class="px-4 pt-3">
	<Alert.Root variant="warning">
		<TriangleAlert aria-hidden="true" />
		<Alert.Title>{title}</Alert.Title>
		<Alert.Description>
			{@render children()}
			{#if unreachable}
				<p>There is still no connection. Nothing on this page was lost.</p>
			{/if}
		</Alert.Description>
		<Alert.Action>
			<Button variant="secondary" size="sm" loading={refreshing} onclick={refresh}>
				{refreshing ? "Refreshing…" : "Refresh"}
			</Button>
		</Alert.Action>
	</Alert.Root>
</div>
