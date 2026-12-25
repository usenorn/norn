<script lang="ts" module>
	export type PickerOption = {
		value: string;
		label: string;
		keywords?: string[];
		href?: string;
		checked?: boolean;
		hint?: string;
		trailing?: boolean;
		disabled?: boolean;
	};
</script>

<script lang="ts">
	import Metadata from "#lib/components/norn/metadata.svelte";
	import type { Snippet } from "svelte";
	import { computeCommandScore } from "bits-ui";
	import Check from "@lucide/svelte/icons/check";
	import ChevronRight from "@lucide/svelte/icons/chevron-right";
	import * as Command from "#lib/components/ui/command/index.js";
	import * as Popover from "#lib/components/ui/popover/index.js";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import { cn } from "#lib/utils.js";

	let {
		options,
		placeholder,
		open = $bindable(false),
		search = $bindable(""),
		align = "start",
		empty = "No matches",
		closeOnPick = true,
		filter = true,
		onpick,
		trigger,
		anchor,
		mark,
		shortcut,
		action,
		footer,
		class: className,
	}: {
		options: PickerOption[];
		placeholder: string;
		open?: boolean;
		search?: string;
		align?: "start" | "center" | "end";
		empty?: string;
		closeOnPick?: boolean;
		filter?: boolean;
		onpick?: (value: string) => void;
		trigger?: Snippet<[Record<string, unknown>]>;
		anchor?: HTMLElement;
		mark?: Snippet<[PickerOption]>;
		shortcut?: Snippet;
		action?: Snippet<[string]>;
		footer?: Snippet;
		class?: string;
	} = $props();

	const identity = (option: PickerOption) => `option:${option.value}`;

	function byLabel(value: string, sought: string, keywords: string[] = []): number {
		return computeCommandScore(keywords.join(" ") || value, sought);
	}

	$effect(() => {
		if (!open) search = "";
	});

	function returnFocus(event: Event) {
		if (!anchor) return;

		event.preventDefault();

		if (!open) anchor.focus({ preventScroll: true });
	}
</script>

<Popover.Root bind:open>
	{#if trigger}
		<Popover.Trigger>
			{#snippet child({ props })}
				{@render trigger(props)}
			{/snippet}
		</Popover.Trigger>
	{/if}
	<Popover.Content
		{align}
		customAnchor={anchor}
		onCloseAutoFocus={returnFocus}
		sideOffset={4}
		collisionPadding={8}
		class={cn("w-max max-w-[min(20rem,calc(100vw-1rem))] min-w-51.5", className)}
	>
		<Command.Root shouldFilter={filter} filter={byLabel}>
			<Command.Input {placeholder} bind:value={search}>
				{#if shortcut}
					{@render shortcut()}
				{:else}
					<Kbd keys="Esc" />
				{/if}
			</Command.Input>
			<Command.List>
				{#if !action}
					<Command.Empty>{empty}</Command.Empty>
				{/if}
				{#if action}
					<Command.Group>
						{@render action(search)}
					</Command.Group>
				{/if}
				<Command.Group>
					{#each options as option (option.value)}
						{#snippet body()}
							{#if mark}
								<span class="inline-flex w-3.75 flex-none justify-center">
									{@render mark(option)}
								</span>
							{/if}
							<span class="min-w-0 flex-1 truncate">{option.label}</span>
							{#if option.hint}
								<Metadata size="micro" format="code">{option.hint}</Metadata>
							{/if}
							{#if option.trailing}
								<ChevronRight class="text-muted-foreground" aria-hidden="true" />
							{:else if option.checked}
								<Check class="text-ink-900" aria-hidden="true" />
							{/if}
						{/snippet}

						{#if option.href}
							<Command.LinkItem
								href={option.href}
								value={identity(option)}
								keywords={[option.label, ...(option.keywords ?? [])]}
								disabled={option.disabled}
								onSelect={() => (open = false)}
							>
								{@render body()}
							</Command.LinkItem>
						{:else}
							<Command.Item
								value={identity(option)}
								keywords={[option.label, ...(option.keywords ?? [])]}
								disabled={option.disabled}
								onSelect={() => {
									if (closeOnPick) open = false;
									search = "";
									onpick?.(option.value);
								}}
							>
								{@render body()}
							</Command.Item>
						{/if}
					{/each}
				</Command.Group>
			</Command.List>
			{#if footer}
				{@render footer()}
			{/if}
		</Command.Root>
	</Popover.Content>
</Popover.Root>
