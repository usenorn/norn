<script lang="ts">
	import { untrack } from "svelte";
	import { prefersReducedMotion, Tween } from "svelte/motion";
	import { drawings, type ThreadIconName } from "./thread-icons.js";

	let {
		name,
		active = false,
		board = false,
		unread = false,
	}: {
		name: ThreadIconName;
		active?: boolean;
		board?: boolean;
		unread?: boolean;
	} = $props();

	const detail = $derived(name === "inbox" ? unread : name === "issues" && board);
	const pose = $derived([Number(active), Number(detail)]);
	const motion = new Tween(untrack(() => pose));
	const selectMs = 360;
	const releaseMs = 180;

	$effect(() => {
		const duration = prefersReducedMotion.current ? 0 : active ? selectMs : releaseMs;
		void motion.set(pose, { duration });
	});
</script>

<svg class="size-icon-row shrink-0" viewBox="0 0 16 16" aria-hidden="true">
	{@html drawings[name](motion.current[0], motion.current[1])}
</svg>
