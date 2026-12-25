<script lang="ts">
	import type { IconComponent } from "#lib/utils.js";

	let { id, icon: Icon }: { id: string; icon: IconComponent } = $props();
</script>

<svg width="0" height="0" class="absolute" aria-hidden="true">
	<symbol {id} viewBox="0 0 24 24">
		<Icon />
	</symbol>
</svg>
