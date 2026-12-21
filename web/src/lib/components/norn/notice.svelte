<script lang="ts">
	import * as Alert from "#lib/components/ui/alert/index.js";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import Stitch from "./stitch.svelte";
	import CircleX from "@lucide/svelte/icons/circle-x";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import type { Snippet } from "svelte";

	let {
		variant,
		title,
		children,
		actions,
	}: {
		variant: NonNullable<Alert.AlertVariant>;
		title: string;
		children: Snippet;
		actions?: Snippet;
	} = $props();

	const icons = {
		default: CircleAlert,
		muted: CircleAlert,
		success: Stitch,
		warning: TriangleAlert,
		destructive: CircleX,
	};
	const Icon = $derived(icons[variant]);
</script>

<Alert.Root {variant}>
	<Icon aria-hidden="true" />
	<Alert.Title>{title}</Alert.Title>
	<Alert.Description>{@render children()}</Alert.Description>
	{#if actions}
		<Alert.Action placement="below">{@render actions()}</Alert.Action>
	{/if}
</Alert.Root>
