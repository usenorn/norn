<script lang="ts">
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import Copy from "@lucide/svelte/icons/copy";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { copyText } from "#lib/clipboard.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import {
		intakeFailureMessage,
		readIntakeFailure,
		type IntakeSetting,
	} from "#lib/triage/intake.js";
	import type { Team } from "#lib/team/teams.js";

	let {
		workspace,
		team,
		setting,
		locked = false,
	}: {
		workspace: { id: string; slug: string };
		team: Team;
		setting: IntakeSetting;
		locked?: boolean;
	} = $props();

	const edits = new SettingEdits<IntakeSetting>(() => invalidate(keys.page(page.route.id)));

	let replacing = $state(false);
	let stopping = $state(false);

	const current = $derived(edits.over(setting));
	const address = $derived(current.kind === "on" ? current.address : null);
	const path = $derived({ workspaceId: workspace.id, teamId: team.id });

	const refused = (problem: unknown) => intakeFailureMessage(readIntakeFailure(problem));

	function enable() {
		void edits.perform({
			control: "start",
			loaded: () => setting,
			run: () =>
				api.POST("/workspaces/{workspaceId}/teams/{teamId}/intake-address", { params: { path } }),
			confirmed: (answer) => () => ({ kind: "on", address: answer }),
			refused,
		});
	}

	async function rotate(): Promise<string | null> {
		const line = await edits.perform({
			control: "rotate",
			loaded: () => setting,
			run: () =>
				api.POST("/workspaces/{workspaceId}/teams/{teamId}/intake-address/rotation", {
					params: { path },
				}),
			confirmed: (answer) => () => ({ kind: "on", address: answer }),
			refused,
		});

		if (line === null) showSuccess(`${team.name} has a new address`);

		return line;
	}

	async function stop(): Promise<string | null> {
		const line = await edits.perform({
			control: "stop",
			loaded: () => setting,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/teams/{teamId}/intake-address", { params: { path } }),
			confirmed: () => () => ({ kind: "off" }),
			refused,
		});

		if (line === null) showSuccess(`${team.name} no longer takes issues by email`);

		return line;
	}
</script>

<section class="flex flex-col gap-4">
	<div class="flex flex-col gap-1">
		<Heading>Issues by email</Heading>
		<SupportingText>
			Give {team.name} an address anyone can write to. Each message arrives as an issue, and it waits
			in triage when this team holds incoming work for review.
		</SupportingText>
	</div>

	{#if current.kind === "loading"}
		<Skeleton class="h-24" aria-busy="true" />
	{:else if current.kind === "unavailable"}
		<LoadFailure resource="this team’s address" retry />
	{:else if current.kind === "unconfigured"}
		<SupportingText>
			This instance takes no mail yet. An administrator sets the domain incoming mail arrives on.
		</SupportingText>
	{:else if !address}
		<div class="flex flex-col items-start gap-3 rounded-lg border border-line-default p-4">
			<SupportingText size="body">
				Nobody can write to {team.name} yet.
			</SupportingText>
			<Button variant="secondary" size="sm" disabled={locked} loading={edits.saving("start")} onclick={enable}>
				Take issues by email
			</Button>
			<ControlFailure line={edits.failure("start")} />
		</div>
	{:else}
		<div class="flex flex-col gap-3 rounded-lg border border-line-default p-4">
			<code
				class="min-w-0 wrap-anywhere rounded-xs bg-paper-2 px-2 py-1.5 font-mono text-sm text-ink-900"
			>
				{address.email}
			</code>
			<ActionGroup>
				<Button variant="secondary" size="sm" onclick={() => copyText(address.email, "Address copied")}>
					<Copy aria-hidden="true" />
					Copy
				</Button>
				<span class="flex-1"></span>
				<Button variant="ghost" size="sm" disabled={locked} onclick={() => (replacing = true)}>
					<Chisel name="retry" />
					New address
				</Button>
			</ActionGroup>
			<SupportingText>
				A new address retires this one at once, and mail sent to the old address is no longer filed.
			</SupportingText>
		</div>
		<div class="flex flex-wrap gap-2">
			<Button variant="ghost" size="sm" disabled={locked} onclick={() => (stopping = true)}>
				Stop taking email
			</Button>
		</div>
	{/if}
</section>

<ConfirmDialog
	bind:open={replacing}
	title="Replace this address?"
	description="The current address stops working at once, and mail sent to it is no longer filed. Anyone who uses it needs the new one."
	action="Replace the address"
	onconfirm={rotate}
/>

<ConfirmDialog
	bind:open={stopping}
	title="Stop taking issues by email?"
	description="The address stops working at once, and mail sent to it is no longer filed. Issues it already filed stay."
	action="Stop taking email"
	onconfirm={stop}
/>
