<script lang="ts">
	import type { Snippet } from "svelte";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import ChevronUp from "@lucide/svelte/icons/chevron-up";
	import { Button } from "#lib/components/ui/button/index.js";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import Chisel from "./chisel.svelte";

	let { name, index, total, disabled, onmove, edit, remove }: {
		name: string;
		index: number;
		total: number;
		disabled: boolean;
		onmove: (delta: -1 | 1) => void;
		edit?: Snippet;
		remove?: Snippet;
	} = $props();
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger {disabled}>
		{#snippet child({ props })}
			<Button {...props} variant="ghost" size="icon-sm" aria-label="Actions for {name}">
				<Chisel name="more" />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="end">
		{@render edit?.()}
		<DropdownMenu.Item disabled={index === 0} onSelect={() => onmove(-1)}>
			<ChevronUp aria-hidden="true" />Move up
		</DropdownMenu.Item>
		<DropdownMenu.Item disabled={index === total - 1} onSelect={() => onmove(1)}>
			<ChevronDown aria-hidden="true" />Move down
		</DropdownMenu.Item>
		{#if remove}
			<DropdownMenu.Separator />
			{@render remove()}
		{/if}
	</DropdownMenu.Content>
</DropdownMenu.Root>
