<script lang="ts">
	import * as NativeSelect from "#lib/components/ui/native-select/index.js";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";

	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { api } from "#lib/api/index.js";
	import { keys } from "#lib/api/keys.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import BranchTemplateForm from "./branch-template-form.svelte";
	import { Label } from "#lib/components/ui/label/index.js";
	import {
		changeStateLabel,
		changeStateOrder,
		failureMessage,
		sourceControlFailure,
		type CodeChangeState,
		type SourceControlTransitionRule,
		type TeamSourceControlSettings,
	} from "./source-control";

	let {
		workspace,
		team,
		rules,
		settings,
		states,
		statesUnavailable = false,
		locked = false,
	}: {
		workspace: { id: string };
		team: { id: string };
		rules: SourceControlTransitionRule[] | null;
		settings: TeamSourceControlSettings | null;
		states: { id: string; name: string }[];
		statesUnavailable?: boolean;
		locked?: boolean;
	} = $props();

	const ruleEdits = new SettingEdits<SourceControlTransitionRule[]>(refresh);
	const settingEdits = new SettingEdits<TeamSourceControlSettings>(refresh);

	const current = $derived(rules && ruleEdits.over(rules));
	const template = $derived(settings && settingEdits.over(settings).branchTemplate);
	const path = $derived({ workspaceId: workspace.id, teamId: team.id });

	const refused = (problem: unknown) => failureMessage(sourceControlFailure(problem));

	function refresh() {
		return invalidate(keys.page(page.route.id));
	}

	function ruleFor(trigger: CodeChangeState): SourceControlTransitionRule | undefined {
		return current?.find((rule) => rule.trigger === trigger);
	}

	function saveTemplate(branchTemplate: string): Promise<string | null> {
		return settingEdits.perform({
			control: "branchTemplate",
			loaded: () => settings ?? { teamId: team.id, branchTemplate },
			run: () =>
				api.PUT("/workspaces/{workspaceId}/teams/{teamId}/source-control/settings", {
					params: { path },
					body: { branchTemplate },
				}),
			confirmed: (answer) => () => answer,
			refused,
		});
	}

	function choose(trigger: CodeChangeState, stateId: string) {
		const stateName = states.find((state) => state.id === stateId)?.name;

		void ruleEdits.perform({
			control: trigger,
			loaded: () => rules ?? [],
			change: (held) => {
				const others = held.filter((rule) => rule.trigger !== trigger);

				return stateId
					? [...others, { id: trigger, teamId: team.id, trigger, stateId, stateName }]
					: others;
			},
			run: () =>
				stateId
					? api.PUT("/workspaces/{workspaceId}/teams/{teamId}/source-control/rules", {
							params: { path },
							body: { trigger, stateId },
						})
					: api.DELETE("/workspaces/{workspaceId}/teams/{teamId}/source-control/rules/{trigger}", {
							params: { path: { ...path, trigger } },
						}),
			confirmed: (answer) => () => answer,
			refused,
		});
	}
</script>

<div class="flex flex-col gap-3">
	<SupportingText>
		When a change linked to one of this team's issues reaches a state on the platform, the issue
		moves to the state you name here. An issue somebody is editing at that moment, or one that
		still has open sub-issues, is left where it is and the link is recorded either way.
	</SupportingText>

	{#if !current || statesUnavailable}
		<LoadFailure resource="this team’s rules" retry />
	{:else}
		<div class="flex flex-col divide-y divide-line-subtle">
			{#each changeStateOrder as trigger (trigger)}
				{@const rule = ruleFor(trigger)}
				<div class="grid gap-1 py-2.5 @min-[32rem]/settings:grid-cols-2 @min-[32rem]/settings:items-center @min-[32rem]/settings:gap-x-5">
					<Label for="scm-rule-{trigger}">{changeStateLabel(trigger)}</Label>
					<NativeSelect.Root
						id="scm-rule-{trigger}"
						disabled={locked}
						value={rule?.stateId ?? ""}
						onchange={(event) => choose(trigger, event.currentTarget.value)}
						class="w-full"
					>
						<NativeSelect.Option value="">Leave the issue alone</NativeSelect.Option>
						{#each states as state (state.id)}
							<NativeSelect.Option value={state.id}>{state.name}</NativeSelect.Option>
						{/each}
					</NativeSelect.Root>

					{#if ruleEdits.failure(trigger)}
						<div class="col-span-full">
							<ControlFailure line={ruleEdits.failure(trigger)} />
						</div>
					{/if}

					{#if rule && !rule.stateName}
						<p class="col-span-full flex items-start gap-1.5 pt-1 text-sm text-destructive">
							<TriangleAlert class="mt-0.5 size-icon-row shrink-0" aria-hidden="true" />
							The state this pointed at no longer exists, so nothing is being moved. Choose another.
						</p>
					{/if}
				</div>
			{/each}
		</div>
	{/if}

	<div class="border-t border-line-subtle pt-3">
		{#if template === null}
			<LoadFailure resource="the branch name template" retry />
		{:else}
			<BranchTemplateForm stored={template} {locked} onsave={saveTemplate} />
		{/if}
	</div>
</div>
