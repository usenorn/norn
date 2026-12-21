<script lang="ts">
	import './layout.css';
	import WorkspaceArrival from '#lib/auth/workspace-arrival.svelte';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';

	let { children } = $props();
</script>

<Tooltip.Provider>
	<WorkspaceArrival>
		{@render children()}
	</WorkspaceArrival>
</Tooltip.Provider>

<Toaster />
