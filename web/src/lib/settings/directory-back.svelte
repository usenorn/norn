<script lang="ts">
	import ArrowLeft from "@lucide/svelte/icons/arrow-left";
	import { Button } from "#lib/components/ui/button/index.js";

	let { label, href, onclick }: { label: string; href?: string; onclick?: () => void } = $props();
</script>

<Button {href} {onclick} data-directory-back variant="ghost" size="sm" class="-ml-2 self-start">
	<ArrowLeft aria-hidden="true" />{label}
</Button>
