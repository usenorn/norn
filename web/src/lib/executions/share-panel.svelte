<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Copy from "@lucide/svelte/icons/copy";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { copyText } from "#lib/clipboard.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import { onDateAndTime } from "#lib/time.js";
	import {
		noShareLinksLine,
		shareLifetimes,
		shareOnceLine,
		shareStanding,
		shareStandingLabel,
		shareUseLine,
		type ExecutionPreview,
		type PreviewShareLink,
	} from "./executions";

	let {
		preview,
		links,
		minted,
		now,
		timezone,
		onshare,
		onrevoke,
	}: {
		preview: ExecutionPreview;
		links: PreviewShareLink[];
		minted?: string;
		now: string;
		timezone: string;
		onshare: (name: string, lifetimeSeconds: number, passcode: string) => Promise<string | null>;
		onrevoke: (name: string, linkId: string) => Promise<string | null>;
	} = $props();

	let minting = $state(false);
	let lifetime = $state(String(shareLifetimes[0].seconds));
	let passcode = $state("");
	let failure = $state<string | null>(null);
	let revoking = $state.raw<PreviewShareLink | null>(null);
	let confirming = $state(false);

	const pending = new Pending();

	const chosen = $derived(
		shareLifetimes.find((held) => String(held.seconds) === lifetime)?.label ?? "How long"
	);

	const tones: Record<string, string> = {
		live: "text-success",
		expired: "text-muted-foreground",
		revoked: "text-muted-foreground",
	};

	async function mint() {
		await pending.once("mint", async () => {
			failure = null;
			failure = await onshare(preview.name, Number(lifetime), passcode.trim());

			if (failure !== null) return;

			minting = false;
			passcode = "";
		});
	}
</script>

<div class="flex min-w-0 flex-col gap-1.5">
	{#if links.length === 0}
		<SupportingText size="micro">{noShareLinksLine}</SupportingText>
	{:else}
		<ul class="flex min-w-0 flex-col gap-1">
			{#each links as link (link.id)}
				{@const standing = shareStanding(link, now)}
				<li class="flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-0.5">
					<span class={`text-2xs ${tones[standing]}`}>{shareStandingLabel(standing)}</span>
					{#if standing === "live"}
						<Metadata size="micro">
							until {onDateAndTime(link.expiresAt, timezone)}
						</Metadata>
					{/if}
					<Metadata size="micro">{shareUseLine(link)}</Metadata>
					{#if link.needsPasscode}
						<Metadata size="micro">· passcode</Metadata>
					{/if}
					<span class="flex-1"></span>
					{#if standing === "live"}
						<Button
							variant="ghost"
							size="sm"
							onclick={() => {
								revoking = link;
								confirming = true;
							}}
						>
							Revoke
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}

	{#if minted}
		<div class="flex min-w-0 flex-col gap-1 rounded-sm border border-line-subtle p-2">
			<div class="flex items-baseline justify-between gap-2">
				<span class="min-w-0 font-mono text-2xs break-all text-ink-900">{minted}</span>
				<Button variant="ghost" size="sm" onclick={() => copyText(minted, "Preview link copied")}>
					<Copy aria-hidden="true" />
					Copy
				</Button>
			</div>
			<SupportingText size="micro">{shareOnceLine}</SupportingText>
		</div>
	{/if}

	{#if minting}
		<div class="flex min-w-0 flex-wrap items-end gap-2">
			<div class="flex flex-col gap-1">
				<Label for={`lifetime-${preview.id}`} class="text-2xs">Lasts</Label>
				<Select.Root type="single" bind:value={lifetime}>
					<Select.Trigger id={`lifetime-${preview.id}`} class="w-32">{chosen}</Select.Trigger>
					<Select.Content>
						{#each shareLifetimes as choice (choice.seconds)}
							<Select.Item value={String(choice.seconds)}>{choice.label}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			</div>

			<div class="flex flex-col gap-1">
				<Label for={`passcode-${preview.id}`} class="text-2xs">Passcode, if you want one</Label>
				<Input
					id={`passcode-${preview.id}`}
					bind:value={passcode}
					minlength={6}
					maxlength={128}
					autocomplete="off"
					class="w-48"
				/>
			</div>

			<Button
				size="sm"
				loading={pending.busy("mint")}
				disabled={passcode.trim() !== "" && passcode.trim().length < 6}
				onclick={mint}
			>
				Make the link
			</Button>
			<Button variant="ghost" size="sm" disabled={pending.busy("mint")} onclick={() => (minting = false)}>
				Cancel
			</Button>
		</div>
		<ControlFailure line={failure} />
	{:else}
		<div>
			<Button variant="ghost" size="sm" onclick={() => (minting = true)}>
				Share this preview
			</Button>
		</div>
	{/if}
</div>

<ConfirmDialog
	bind:open={confirming}
	title="Revoke this link?"
	description="Anybody holding it loses access straight away, and it cannot be brought back."
	action="Revoke link"
	onconfirm={async () => (revoking ? onrevoke(preview.name, revoking.id) : null)}
/>
