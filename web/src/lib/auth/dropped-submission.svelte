<script module lang="ts">
	export class Dropped {
		current = $state(false);

		readonly events = {
			onSubmit: () => {
				this.current = false;
			},
			onError: () => {
				this.current = true;
			},
		};
	}
</script>

<script lang="ts">
	import Notice from "#lib/components/norn/notice.svelte";

	let { dropped }: { dropped: Dropped } = $props();
</script>

<div role="status" class="empty:hidden">
	{#if dropped.current}
		<Notice variant="destructive" title="Couldn’t reach the server">
			Check your connection and try again. What you entered is still here.
		</Notice>
	{/if}
</div>
