<script lang="ts">
	import SidebarItem from "#lib/components/norn/sidebar-item.svelte";
	import SidebarSection from "#lib/components/norn/sidebar-section.svelte";
	import { settingsEntryFor, type SettingsNavigationSection } from "#lib/settings/navigation.js";

	let {
		sections,
		pathname,
		touch = false,
		onnavigate,
	}: {
		sections: SettingsNavigationSection[];
		pathname: string;
		touch?: boolean;
		onnavigate?: () => void;
	} = $props();

	let navigation: HTMLElement;
	let height = $state(0);
	const current = $derived(settingsEntryFor(pathname, sections));

	$effect(() => {
		if (height && current) {
			navigation.querySelector('[aria-current="page"]')?.scrollIntoView({ block: "nearest" });
		}
	});
</script>

<nav
	bind:this={navigation}
	bind:clientHeight={height}
	aria-label="Settings"
	class={[
		"min-h-0 flex-1 overflow-y-auto overscroll-contain",
		touch
			? "px-2 pb-[env(safe-area-inset-bottom)]"
			: "scrollbar-none mt-1 border-t border-line-default pt-1",
	]}
>
	<div class="flex flex-col gap-0.5">
		{#each sections as section (section.label)}
			<SidebarSection label={section.label} />
			{#each section.entries as entry (entry.href)}
				<SidebarItem
					href={entry.href}
					label={entry.label}
					icon={entry.icon}
					thread={entry.thread}
					size={touch ? "touch" : "row"}
					active={current?.href === entry.href}
					onclick={onnavigate}
				/>
			{/each}
		{/each}
	</div>
</nav>
