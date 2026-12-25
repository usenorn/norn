<script lang="ts">
	import * as Avatar from "#lib/components/ui/avatar/index.js";
	import type { AvatarSize } from "#lib/components/ui/avatar/avatar.svelte";
	import { initialsOf } from "#lib/account/accounts.js";
	import { avatarToneOf } from "#lib/account/avatar-tone.js";

	let {
		accountId,
		name,
		avatarUrl,
		size = "default",
		title,
		class: className,
	}: {
		accountId: string;
		name: string;
		avatarUrl?: string;
		size?: AvatarSize;
		title?: string;
		class?: string;
	} = $props();

	const tone = $derived(avatarToneOf(accountId));
</script>

{#if avatarUrl}
	<Avatar.Root {size} {tone} {title} data-tone={tone} class={className}>
		<Avatar.Image src={avatarUrl} alt="" />
		<Avatar.Fallback>{initialsOf(name)}</Avatar.Fallback>
	</Avatar.Root>
{:else}
	<Avatar.Initials {size} {tone} {title} data-tone={tone} class={className}>
		{initialsOf(name)}
	</Avatar.Initials>
{/if}
