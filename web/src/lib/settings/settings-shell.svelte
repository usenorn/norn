<script lang="ts">
	import { page } from "$app/state";
	import ArrowLeft from "@lucide/svelte/icons/arrow-left";
	import Menu from "@lucide/svelte/icons/menu";
	import type { Snippet } from "svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import * as Command from "#lib/components/ui/command/index.js";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import { isTypingTarget } from "#lib/shortcuts/shortcuts.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Separator } from "#lib/components/ui/separator/index.js";
	import * as Sheet from "#lib/components/ui/sheet/index.js";
	import { generalSections, type SettingsNavigationSection } from "#lib/settings/navigation.js";
	import SettingsNavigation from "#lib/settings/settings-navigation.svelte";
	import { provideShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { bindRoam, provideRoam } from "#lib/shortcuts/roam/roam.svelte.js";

	let {
		kindLabel,
		scopeName,
		backHref,
		backLabel,
		sections,
		scope,
		account,
		children,
	}: {
		kindLabel: string;
		scopeName: string;
		backHref: string;
		backLabel: string;
		sections: SettingsNavigationSection[];
		scope: Snippet;
		account?: Snippet;
		children: Snippet;
	} = $props();

	let navigationOpen = $state(false);
	let finding = $state(false);
	const shortcuts = provideShortcuts();
	shortcuts.register("search", () => (finding = true));
	bindRoam(provideRoam());

	const pathname = $derived(page.url.pathname);
	const general = $derived(sections.flatMap((section) => section.entries).find((entry) => entry.exact));

	function handleKeys(event: KeyboardEvent) {
		if (event.defaultPrevented || event.isComposing || finding || navigationOpen) return;
		if (event.target instanceof Element && event.target.closest('[role="dialog"], [role="alertdialog"], [role="listbox"], [role="menu"]')) return;
		if ((event.metaKey || event.ctrlKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === "s") {
			const save = document.querySelector<HTMLButtonElement>("main [data-settings-save]");
			if (save) {
				event.preventDefault();
				save.click();
				return;
			}
		}
		if (!event.altKey && !event.ctrlKey && !event.metaKey && !isTypingTarget(event.target)) {
			if (event.key === "/") {
				event.preventDefault();
				finding = true;
				return;
			}
			if (event.key === "Escape") {
				const back = document.querySelector<HTMLElement>("[data-directory-back]");
				if (back) {
					event.preventDefault();
					back.click();
					return;
				}
			}
			if (event.key === "ArrowUp" || event.key === "ArrowDown") {
				const links = Array.from(document.querySelectorAll<HTMLAnchorElement>("aside nav a"));
				const index = links.findIndex((link) => link === event.target);
				if (index !== -1) {
					event.preventDefault();
					links[(index + (event.key === "ArrowUp" ? -1 : 1) + links.length) % links.length].focus();
					return;
				}
			}
		}
		shortcuts.handle(event);
	}
</script>

<div class="thread-frame flex h-dvh overflow-clip bg-background">
	<aside class="thread-rail hidden min-h-0 flex-none flex-col min-[60rem]:flex">
		<div class="flex shrink-0 items-center gap-1 py-2">
			<div class="min-w-0 flex-1">{@render scope()}</div>
			<Button variant="ghost" size="icon-sm" href={backHref} aria-label={backLabel} title={backLabel}>
				<ArrowLeft aria-hidden="true" />
			</Button>
		</div>
		<Button variant="ghost" class="thread-search justify-start" onclick={() => (finding = true)} aria-keyshortcuts="/">
			<Chisel name="search" aria-hidden="true" />Find settings
			<Kbd keys="/" tone="inverse" class="ml-auto" />
		</Button>
		<SettingsNavigation {sections} {pathname} />
		{#if account}
			<div class="shrink-0 border-t border-line-default pt-2">{@render account()}</div>
		{/if}
	</aside>

	<div class="thread-body flex min-w-0 flex-1 flex-col bg-card">
		<header
			class="flex h-12 flex-none items-center gap-1 bg-paper-3 px-2 scheme-dark min-[60rem]:hidden"
		>
			<Sheet.Root bind:open={navigationOpen}>
				<Sheet.Trigger>
					{#snippet child({ props })}
						<Button {...props} variant="ghost" size="icon" aria-label="Open settings navigation">
							<Menu aria-hidden="true" />
						</Button>
					{/snippet}
				</Sheet.Trigger>
				<Sheet.Content side="left" class="w-72 max-w-[calc(100vw-2rem)]">
					<Sheet.Header class="shrink-0 px-2 pt-4 pb-2">
						<Sheet.Title class="pr-12 pl-2">{kindLabel}</Sheet.Title>
						<Sheet.Description class="sr-only">{scopeName}</Sheet.Description>
						{@render scope()}
						<Button variant="ghost" href={backHref} class="w-full justify-start">
							<ArrowLeft data-icon="inline-start" aria-hidden="true" />
							<span class="min-w-0 truncate">{backLabel}</span>
						</Button>
					</Sheet.Header>
					<Separator />
					<SettingsNavigation
						{sections}
						{pathname}
						touch
						onnavigate={() => (navigationOpen = false)}
					/>
				</Sheet.Content>
			</Sheet.Root>

			<span class="min-w-0 flex-1 truncate text-sm font-medium text-foreground">
				{scopeName} / Settings
			</span>
			<Button variant="ghost" size="icon" aria-label="Find settings" onclick={() => (finding = true)}>
				<Chisel name="search" />
			</Button>

			<Button variant="ghost" size="icon" href={backHref} aria-label={backLabel}>
				<ArrowLeft aria-hidden="true" />
			</Button>
		</header>

		<main class="@container/settings flex min-h-0 flex-1 flex-col">
			{@render children()}
		</main>
	</div>
</div>

<Dialog.Root bind:open={finding}>
	<Dialog.Content variant="palette" showCloseButton={false}>
		<Dialog.Title class="sr-only">Find settings</Dialog.Title>
		<Dialog.Description class="sr-only">Open a settings page or a group of fields.</Dialog.Description>
		<Command.Root>
			<Command.Input variant="palette" placeholder="Find settings…" aria-label="Find settings" />
			<Command.List variant="palette">
				<Command.Empty>No matching settings</Command.Empty>
				{#each sections as section (section.label)}
					{#each section.entries as entry (entry.href)}
						{@const Icon = entry.icon}
						<Command.LinkItem
							href={entry.href}
							variant="palette"
							value={entry.label + " " + section.label}
							onSelect={() => (finding = false)}
						>
							<Icon aria-hidden="true" />{entry.label}
							<Command.Shortcut>{section.label}</Command.Shortcut>
						</Command.LinkItem>
					{/each}
				{/each}
				{#if general}
					{#each generalSections as group (group.id)}
						<Command.LinkItem
							href={general.href + "?section=" + group.id}
							value={group.title + " " + group.keywords}
							variant="palette"
							onSelect={() => (finding = false)}
						>
							<Chisel name="settings" aria-hidden="true" />{group.title}
							<Command.Shortcut>General</Command.Shortcut>
						</Command.LinkItem>
					{/each}
				{/if}
			</Command.List>
		</Command.Root>
	</Dialog.Content>
</Dialog.Root>

<svelte:window onkeydown={handleKeys} />
