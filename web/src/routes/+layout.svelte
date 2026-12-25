<script lang="ts">
	import './layout.css';
	import { onMount } from 'svelte';
	import WorkspaceArrival from '#lib/auth/workspace-arrival.svelte';
	import { Toaster } from '#lib/components/ui/sonner/index.js';
	import NavigationProgress from '#lib/navigation/navigation-progress.svelte';
	import { markHydrated } from '#lib/layout/row-budget.svelte.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';

	let { children } = $props();

	onMount(markHydrated);
</script>

<NavigationProgress />

<Tooltip.Provider>
	<WorkspaceArrival>
		{@render children()}
	</WorkspaceArrival>
</Tooltip.Provider>

<Toaster />
