<script lang="ts">
	import { arrive } from "#lib/components/norn/arrive.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import CopyButton from "#lib/components/norn/copy-button.svelte";
	import CommandSnippet from "#lib/components/norn/command-snippet.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { mcpAddCommand, mcpServerUrl, type Agent } from "./agents";

	let {
		open,
		agent,
		value,
		origin,
		workspaceName,
		rotated = false,
		inline = false,
		doneHref,
		onclose,
	}: {
		open: boolean;
		agent: Agent | null;
		value: string;
		origin: string;
		workspaceName: string;
		rotated?: boolean;
		inline?: boolean;
		doneHref?: string;
		onclose: () => void;
	} = $props();

	const command = $derived(agent ? mcpAddCommand(agent.name, origin, value) : "");
	const serverUrl = $derived(mcpServerUrl(origin));
	const title = $derived(
		rotated ? `${agent?.name}'s new credential` : `Copy ${agent?.name}'s credential now`
	);
	const description = $derived(
		`Norn keeps only a hash of this, so it cannot be shown again. Copy it before you close this${rotated ? ". The credential it replaces has stopped working" : ""}.`
	);
</script>

{#snippet credential()}
		<div class="flex min-w-0 flex-col gap-2">
			<Eyebrow class="text-ink-600">Credential</Eyebrow>
			<Input
				data-testid="agent-credential"
				value={value}
				readonly
				aria-label="Agent credential"
				autocomplete="off"
				spellcheck="false"
			/>
			<CopyButton text={value} label="Copy credential" />
		</div>

		<div class="flex min-w-0 flex-col gap-2 border-t border-line-subtle pt-4">
			<Eyebrow class="text-ink-600">Connect an AI client to {workspaceName}</Eyebrow>
			<SupportingText>
				This is the whole setup. Everything the client does arrives as {agent?.name}, bounded by
				the permissions you chose, and stops the moment you disable it.
			</SupportingText>
			<CommandSnippet {command} label="Copy command" />
			<CopyButton text={serverUrl} label="Copy server URL" variant="ghost" />
		</div>

		<div class="flex justify-end">
			<Button href={doneHref} onclick={onclose}>I have copied it</Button>
		</div>
	{/snippet}

{#if inline}
	<section
		class="floating-panel flex flex-col gap-6 p-6"
		tabindex="-1"
		{@attach arrive}
		aria-labelledby="agent-credential-title"
		aria-describedby="agent-credential-description"
	>
		<header class="flex flex-col gap-1.5">
			<Heading id="agent-credential-title">
				{title}
			</Heading>
			<p id="agent-credential-description" class="text-sm leading-normal text-muted-foreground">
				{description}
			</p>
		</header>
		{@render credential()}
	</section>
{:else}
	<Dialog.Root {open}>
		<Dialog.Content
			class="sm:max-w-140"
			showCloseButton={false}
			onEscapeKeydown={(event) => event.preventDefault()}
			onInteractOutside={(event) => event.preventDefault()}
		>
			<Dialog.Header>
				<Dialog.Title>{title}</Dialog.Title>
				<Dialog.Description>{description}</Dialog.Description>
			</Dialog.Header>
			{@render credential()}
	</Dialog.Content>
	</Dialog.Root>
{/if}
