<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import { holdShortcuts, useShortcuts } from "./registry.svelte";
	import {
		isApplePlatform,
		keycap,
		shortcutGroupLabels,
		shortcutGroupOrder,
		type ShortcutGroup,
	} from "./shortcuts";

	let { open = $bindable(false) }: { open?: boolean } = $props();

	const registry = useShortcuts();
	const apple = isApplePlatform();

	holdShortcuts(() => open);

	const screenFirst: ShortcutGroup[] = [
		...shortcutGroupOrder.filter((group) => group !== "global" && group !== "navigation"),
		"global",
		"navigation",
	];

	const groups = $derived(
		screenFirst
			.map((group: ShortcutGroup) => ({
				group,
				label: shortcutGroupLabels[group],
				entries: registry.active.filter((shortcut) => shortcut.group === group),
			}))
			.filter((section) => section.entries.length > 0)
	);
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-2xl">
		<Dialog.Header>
			<Dialog.Title>Keyboard shortcuts</Dialog.Title>
			<Dialog.Description>
				Shortcuts that work on this screen, starting with the ones only it has.
			</Dialog.Description>
		</Dialog.Header>

		<div class="flex max-h-[60dvh] flex-col gap-5 overflow-y-auto">
			{#each groups as section (section.group)}
				<section class="flex flex-col gap-1.5">
					<Heading as="h3" size="caption">{section.label}</Heading>
					<ul class="flex flex-col">
						{#each section.entries as shortcut (shortcut.id)}
							<li class="flex items-center justify-between gap-4 py-1.5">
								<span class="min-w-0 text-sm text-ink-900">{shortcut.label}</span>
								<span class="flex shrink-0 items-center gap-1">
									<Kbd keys={keycap(shortcut, apple)} />
								</span>
							</li>
						{/each}
					</ul>
				</section>
			{:else}
				<SupportingText>
					Nothing on this screen answers to the keyboard yet.
				</SupportingText>
			{/each}
		</div>
	</Dialog.Content>
</Dialog.Root>
