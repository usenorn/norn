<script lang="ts">
	import { Button, type ButtonProps } from "#lib/components/ui/button/index.js";
	import Chisel from "./chisel.svelte";

	let { children, ...restProps }: Omit<ButtonProps, "variant" | "size"> = $props();
</script>

<Button {...restProps} size="create">
	<span class="grid size-6 shrink-0 place-items-center rounded-sm bg-primary-foreground text-primary">
		<Chisel name="add" />
	</span>
	{@render children?.()}
</Button>
