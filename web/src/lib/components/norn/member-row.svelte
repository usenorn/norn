<script lang="ts">
	import type { Snippet } from "svelte";
	import ControlFailure from "./control-failure.svelte";
	import PersonAvatar from "./person-avatar.svelte";

	let { accountId, name, email, failure = null, children }: {
		accountId: string;
		name: string;
		email?: string;
		failure?: string | null;
		children: Snippet;
	} = $props();
</script>

<li class="flex min-w-0 flex-wrap items-center gap-2.5 border-b border-line-subtle px-3 py-2 last:border-b-0">
	<PersonAvatar {accountId} {name} size="sm" />
	<span class="flex min-w-0 flex-1 flex-col gap-0.5 sm:flex-row sm:items-center sm:justify-between sm:gap-3">
		<span class="truncate text-md font-medium text-foreground">{name}</span>
		{#if email}
			<span class="truncate text-sm text-muted-foreground">{email}</span>
		{/if}
	</span>
	{@render children()}
	{#if failure}
		<div class="basis-full"><ControlFailure line={failure} /></div>
	{/if}
</li>
