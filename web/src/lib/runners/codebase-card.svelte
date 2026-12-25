<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import CommandSnippet from "#lib/components/norn/command-snippet.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { onDateAndTime } from "#lib/time.js";
	import FolderState from "./folder-state.svelte";
	import {
		gatewayLabels,
		reconfirmCommand,
		remoteLabel,
		repositoryPath,
		runtimeLabels,
		toolLabel,
		type Codebase,
		type Runner,
	} from "./runners";

	let {
		codebase,
		machine,
		timezone,
		ondisconnect,
	}: {
		codebase: Codebase;
		machine: Runner | undefined;
		timezone: string;
		ondisconnect: (codebase: Codebase) => Promise<string | null>;
	} = $props();

	let confirming = $state(false);

	const on = $derived(machine?.name ?? "a machine that is no longer listed");
</script>

<article class="flex min-w-0 flex-col gap-3 py-2">
	<div class="flex min-w-0 flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
		<div class="flex min-w-0 flex-col gap-0.5">
			<Heading as="h3" size="small" class="min-w-0 truncate">{codebase.name}</Heading>
		</div>
		<FolderState state={codebase.state} class="flex-none" />
	</div>

	<SupportingText size="caption">
		On {on} · connected {onDateAndTime(codebase.connectedAt, timezone)}
	</SupportingText>

	{#if codebase.state === "drift"}
		<Alert.Root variant="warning">
			<TriangleAlert aria-hidden="true" />
			<Alert.Title>The repositories in this folder have changed</Alert.Title>
			<Alert.Description>
				Norn holds what the machine last reported, and nothing is blocked by this — runs carry on
				against the repositories they already know. Only the machine itself can agree the new set,
				so re-confirm it there:
			</Alert.Description>
			<Alert.Action class="min-w-0">
				<CommandSnippet
					command={reconfirmCommand}
					label="Copy command"
					variant="ghost"
				/>
			</Alert.Action>
		</Alert.Root>
	{/if}

	<SectionDisclosure title="Folder and repositories" expanded={codebase.state === "drift"}>
		<p class="min-w-0 wrap-anywhere font-mono text-xs text-muted-foreground" title={codebase.rootPath}>
			{codebase.rootPath}
		</p>
		{#if codebase.repositories.length > 0}
			<div class="flex min-w-0 flex-col gap-1.5">
				<Eyebrow rule>Repositories</Eyebrow>
				<ul class="flex min-w-0 flex-col gap-1.5">
					{#each codebase.repositories as repository (repository.relPath)}
						<li class="flex min-w-0 flex-col gap-0.5">
							<div class="flex min-w-0 items-baseline gap-2">
								<span class="min-w-0 truncate text-xs text-ink-900">{repository.name}</span>
								{#if repository.defaultBranch}
									<span
										class="inline-flex flex-none items-center gap-1 font-mono text-2xs text-muted-foreground"
									>
										<Chisel name="branch" class="size-3" aria-hidden="true" />
										{repository.defaultBranch}
									</span>
								{/if}
							</div>
							<span class="min-w-0 truncate font-mono text-2xs text-muted-foreground">
								{repositoryPath(repository)}{remoteLabel(repository.remote)
									? ` · ${remoteLabel(repository.remote)}`
									: ""}
							</span>
						</li>
					{/each}
				</ul>
			</div>
		{:else}
			<SupportingText size="caption">
				This folder holds no repositories the machine could read.
			</SupportingText>
		{/if}

		<div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
			<div class="flex min-w-0 flex-col gap-0.5">
				<Eyebrow>Shared files</Eyebrow>
				<span class="min-w-0 text-xs break-words text-ink-900">
					{codebase.sharedFiles.length > 0 ? codebase.sharedFiles.join(", ") : "None found"}
				</span>
			</div>
			<div class="flex min-w-0 flex-col gap-0.5">
				<Eyebrow>Runtimes</Eyebrow>
				<span class="min-w-0 text-xs break-words text-ink-900">
					{codebase.runtimes.length > 0
						? codebase.runtimes.map((runtime) => runtimeLabels[runtime]).join(", ")
						: "None detected"}
				</span>
			</div>
			<div class="flex min-w-0 flex-col gap-0.5">
				<Eyebrow>Coding agents</Eyebrow>
				<span class="min-w-0 text-xs break-words text-ink-900">
					{codebase.tools.length > 0 ? codebase.tools.map(toolLabel).join(", ") : "None detected"}
				</span>
			</div>
		</div>

		{#if codebase.previewGateway}
			<SupportingText size="caption">
				{gatewayLabels[codebase.previewGateway]}
			</SupportingText>
		{/if}
	</SectionDisclosure>

	{#if codebase.state !== "disconnected"}
		<div>
			<Button variant="ghost" size="sm" onclick={() => (confirming = true)}>
				Disconnect this folder
			</Button>
		</div>
	{/if}
</article>

<ConfirmDialog
	bind:open={confirming}
	title="Disconnect {codebase.name}?"
	description="{machine?.agentName ?? 'The agent'} stops working in this folder. Nothing in it is deleted, and runs that already used it stay readable. To use it again, connect it from {on}."
	action="Disconnect folder"
	onconfirm={() => ondisconnect(codebase)}
/>
