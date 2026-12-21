<script lang="ts">
	let { subject }: { subject: "complete" | "review" | "inbox" | "spool" | "waiting" | "offline" } = $props();
</script>

<picture class="block w-36 max-w-full shrink-0" aria-hidden="true">
	<source srcset={`/illustration/dark/${subject}.svg`} media="(prefers-color-scheme: dark)" />
	<img src={`/illustration/light/${subject}.svg`} width="400" height="280" alt="" />
</picture>
