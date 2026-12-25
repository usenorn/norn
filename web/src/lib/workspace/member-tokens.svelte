<script lang="ts">
	import Plug from "@lucide/svelte/icons/plug";
	import { invalidate } from "#lib/api/invalidate.js";
	import type { WorkspaceAPIToken } from "#lib/account/tokens.js";
	import { api } from "#lib/api/index.js";
	import { attempt, outcomeLine, retryLine } from "#lib/api/attempt.js";
	import { keys } from "#lib/api/keys.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import Tag from "#lib/components/norn/tag.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { showSuccess } from "#lib/toast/toasts.js";

	let {
		workspace,
		tokens,
	}: { workspace: { id: string; name: string }; tokens: WorkspaceAPIToken[] } = $props();

	let revoked = $state.raw<string[]>([]);
	let asked = $state.raw<WorkspaceAPIToken | null>(null);
	let confirming = $state(false);

	const live = $derived(tokens.filter((owned) => !revoked.includes(owned.token.id)));

	function ask(owned: WorkspaceAPIToken) {
		asked = owned;
		confirming = true;
	}

	async function revoke(): Promise<string | null> {
		if (!asked) return null;

		const { token } = asked;
		const outcome = await attempt({
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/tokens/{tokenId}", {
					params: { path: { workspaceId: workspace.id, tokenId: token.id } },
				}),
		});

		if (outcome.kind !== "done" && !(outcome.kind === "refused" && outcome.status === 404)) {
			return outcomeLine(
				outcome,
				outcome.kind === "refused" && outcome.status === 403
					? "Only administrators can revoke someone’s token."
					: retryLine
			);
		}

		revoked = [...revoked, token.id];
		showSuccess(`${token.name} was revoked.`);
		void invalidate(keys.memberAccess(workspace.id));

		return null;
	}
</script>

<section class="flex flex-col gap-3">
	<div class="flex flex-col gap-1">
		<Heading>API tokens reaching {workspace.name}</Heading>
		<SupportingText>
			A token acts for the person who minted it and carries only what they may do. Revoking one here
			stops it everywhere at once.
		</SupportingText>
	</div>

	{#if live.length === 0}
		<SupportingText>No tokens reach this workspace.</SupportingText>
	{:else}
		<RowGroup as="ul">
			{#each live as owned (owned.token.id)}
				<li
					class="flex flex-col gap-2 border-b border-line-subtle p-3 last:border-b-0 sm:flex-row sm:items-start sm:justify-between"
				>
					<div class="flex min-w-0 flex-col gap-1.5">
						<div class="flex items-center gap-2">
							<Plug class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
							<span class="truncate text-sm text-ink-900">{owned.token.name}</span>
						</div>
						<SupportingText size="caption">
							Acts for {owned.ownerName} &lt;{owned.ownerEmail}&gt;
						</SupportingText>
						<div class="flex flex-wrap gap-1">
							{#each owned.token.scopes as scope (scope)}
								<Tag name={scope} />
							{/each}
						</div>
					</div>
					<div class="flex-none">
						<Button
							variant="secondary"
							size="sm"
							aria-label="Revoke {owned.token.name}"
							onclick={() => ask(owned)}
						>
							Revoke
						</Button>
					</div>
				</li>
			{/each}
		</RowGroup>
	{/if}
</section>

<ConfirmDialog
	bind:open={confirming}
	title="Revoke {asked?.token.name}?"
	description="Anything using this token stops working at once, in every workspace it reaches. It cannot be brought back."
	action="Revoke token"
	onconfirm={revoke}
/>
