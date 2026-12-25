<script lang="ts">
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import { sectionPanel } from "#lib/components/norn/section-panel.svelte";
	import { defaults, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import { Button } from "#lib/components/ui/button/index.js";
	import type { Team } from "#lib/team/teams.js";
	import AgentPermissionPicker from "./agent-permission-picker.svelte";
	import AgentTeamReach from "./agent-team-reach.svelte";
	import {
		agentAuthoritySchema,
		type AgentAuthority,
		type AgentAuthorityInput,
	} from "./agent-authority-schema";
	import { agentPermissions, type AgentPermission, type APIScope } from "./agents";
	import type { AgentSaveRefusal } from "./agent-record";

	let {
		scopes,
		allTeams,
		teamIds,
		teams,
		grantable,
		locked = false,
		refusal = null,
		onsave,
	}: {
		scopes: APIScope[];
		allTeams: boolean;
		teamIds: string[];
		teams: Team[];
		grantable: APIScope[] | null;
		locked?: boolean;
		refusal?: string | null;
		onsave: (input: AgentAuthority) => Promise<AgentSaveRefusal | null>;
	} = $props();

	function offered(scope: APIScope): scope is AgentPermission {
		return (agentPermissions as readonly APIScope[]).includes(scope);
	}

	// svelte-ignore state_referenced_locally
	const opened: AgentAuthorityInput = {
		scopes: scopes.filter(offered),
		allTeams,
		teamIds: allTeams ? [] : teamIds,
	};

	// svelte-ignore state_referenced_locally
	const kept = scopes.filter((scope) => !offered(scope));

	let held = $state(opened);

	let failure = $state<string | null>(null);

	const form = superForm(defaults(opened, zod4(agentAuthoritySchema)), {
		id: "agent-authority-form",
		SPA: true,
		validators: zod4Client(agentAuthoritySchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid) return;

			failure = null;

			const refused = await onsave({
				...pending.data,
				scopes: [...pending.data.scopes, ...kept],
			});

			if (refused) failure = refused.line;
			else held = { ...pending.data };
		},
	});

	const { form: formData, enhance, submitting } = form;

	const busy = $derived(locked || $submitting);

	const dirty = $derived(
		!sameMembers($formData.scopes, held.scopes) ||
			$formData.allTeams !== held.allTeams ||
			!sameMembers($formData.teamIds, held.teamIds)
	);

	function sameMembers(left: readonly string[], right: readonly string[]): boolean {
		return left.length === right.length && left.every((entry) => right.includes(entry));
	}
</script>

<form
	id="agent-authority-form"
	method="POST"
	use:enhance
	class={sectionPanel({ tone: "emphasis" })}
>
	<AgentPermissionPicker {form} {grantable} {busy} />

	<AgentTeamReach {form} {teams} {busy} />

	<ControlFailure line={failure ?? refusal} />

	<div class="flex justify-end">
		<Button type="submit" size="sm" loading={$submitting} disabled={locked || !dirty}>
			Save permissions
		</Button>
	</div>
</form>
