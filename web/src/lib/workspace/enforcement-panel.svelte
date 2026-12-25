<script lang="ts">
	import { arrive } from "#lib/components/norn/arrive.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { refreshAll } from "$app/navigation";
	import ShieldCheck from "@lucide/svelte/icons/shield-check";
	import { Button } from "#lib/components/ui/button/index.js";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import CopyButton from "#lib/components/norn/copy-button.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { attempt, unknownLine } from "#lib/api/attempt.js";
	import { api } from "#lib/api/index.js";
	import {
		blockerCopy,
		enforcementProblem,
		type Enforcement,
		type PolicyProblem,
		type RecoveryCodes,
	} from "#lib/workspace/sso.js";

	let {
		workspace,
		enforcement,
		codes,
		holding = $bindable(false),
	}: {
		workspace: { id: string; name: string };
		enforcement: Enforcement;
		codes: RecoveryCodes;
		holding?: boolean;
	} = $props();

	const id = $props.id();

	let saved = $state.raw<{ over: Enforcement; value: Enforcement } | null>(null);
	let issued = $state.raw<RecoveryCodes | null>(null);
	let failure = $state<string | null>(null);
	let working = $state(false);
	let confirming = $state(false);
	let codesPanel = $state<HTMLElement | null>(null);

	const policy = $derived<Enforcement>(saved?.over === enforcement ? saved.value : enforcement);
	const shown = $derived<RecoveryCodes>(issued ?? codes);
	const enforcing = $derived(policy.kind === "available" && policy.enforcing);

	async function set(next: "any" | "sso"): Promise<string | null> {
		working = true;
		failure = null;

		const answer = await attempt({
			run: () =>
				api.PUT("/workspaces/{workspaceId}/auth-policy", {
					params: { path: { workspaceId: workspace.id } },
					body: { enforcement: next },
				}),
		});

		working = false;

		if (answer.kind === "refused") {
			const blocker = enforcementProblem(answer.problem as PolicyProblem);

			if (!blocker) return "The sign-in policy was not changed. Try again in a moment.";

			saved = { over: enforcement, value: { kind: "blocked", blocker } };

			return null;
		}

		if (answer.kind === "unknown") return unknownLine;

		const { policy: settled, recoveryCodes } = answer.value;

		saved = {
			over: enforcement,
			value: { kind: "available", enforcing: settled.enforcement === "sso" },
		};
		issued = recoveryCodes?.length ? { kind: "issued", codes: recoveryCodes } : { kind: "none" };

		holding = issued.kind === "issued";
		if (!holding) void refreshAll();

		return null;
	}

	async function allowPasswords() {
		failure = await set("any");
	}

	function keepCodes() {
		issued = { kind: "none" };
		holding = false;
		void refreshAll();
	}
</script>

<section class="flex flex-col gap-4">
	<div class="flex flex-col gap-1">
		<Heading>Require single sign-on</Heading>
		<SupportingText>
			With this on, a Norn password no longer opens {workspace.name}. People stay signed in to
			any other workspace they belong to, and automation keeps working through API tokens.
		</SupportingText>
	</div>

	{#if policy.kind === "blocked"}
		<Notice variant="warning" title="Not yet">
			{blockerCopy[policy.blocker]}
		</Notice>
	{/if}

	{#if shown.kind === "issued"}
		<section
			class="flex flex-col gap-2 rounded-lg border border-line-strong bg-paper-1 p-3"
			tabindex="-1"
			aria-labelledby="{id}-codes"
			aria-describedby="{id}-codes-note"
			bind:this={codesPanel}
			{@attach arrive}
		>
			<div class="flex items-baseline justify-between gap-2">
				<Eyebrow id="{id}-codes" class="text-ink-600">Recovery codes — shown once</Eyebrow>
				<CopyButton text={shown.codes.join("\n")} label="Copy all" />
			</div>
			<ul class="grid grid-cols-1 gap-1 sm:grid-cols-2">
				{#each shown.codes as code (code)}
					<li class="font-mono text-sm break-all text-ink-900">{code}</li>
				{/each}
			</ul>
			<SupportingText id="{id}-codes-note">
				Keep these somewhere that does not depend on signing in. If your provider becomes
				permanently unavailable, one of these lifts the requirement so passwords work again.
				Each one can be used once.
			</SupportingText>
			<div>
				<Button size="sm" onclick={keepCodes}>I have copied them</Button>
			</div>
		</section>
	{/if}

	{#if policy.kind === "unavailable"}
		<LoadFailure resource="the sign-in policy" retry />
	{:else}
		<div class="flex flex-col gap-1 rounded-lg border border-line-subtle p-3">
			<Eyebrow class="text-ink-600">Status</Eyebrow>
			{#if policy.kind === "loading"}
				<p class="text-md text-muted-foreground" aria-live="polite">Loading…</p>
			{:else if enforcing}
				<p class="flex items-center gap-1.5 text-md text-ink-900">
					<ShieldCheck class="size-icon-toolbar shrink-0" aria-hidden="true" />
					Everyone signs in through your provider.
				</p>
			{:else}
				<p class="flex items-center gap-1.5 text-md text-ink-900">
					<Chisel name="api-key" class="size-icon-toolbar shrink-0 text-muted-foreground" aria-hidden="true" />
					A Norn password still works here.
				</p>
			{/if}
		</div>

		<div>
			{#if enforcing}
				<Button variant="secondary" loading={working} onclick={allowPasswords}>
					Allow passwords again
				</Button>
			{:else}
				<Button disabled={policy.kind === "loading"} onclick={() => (confirming = true)}>
					Require single sign-on
				</Button>
			{/if}
		</div>

		<ControlFailure line={failure} />
	{/if}
</section>

<ConfirmDialog
	bind:open={confirming}
	title="Require single sign-on?"
	description="A Norn password stops opening {workspace.name} for everyone, including you. You get recovery codes to keep in case your provider is ever unavailable."
	action="Require single sign-on"
	destructive={false}
	onconfirm={() => set("sso")}
	landing={() => codesPanel}
/>
