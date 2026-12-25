<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import { keys } from "#lib/api/keys.js";
	import * as Select from "#lib/components/ui/select/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { api } from "#lib/api/index.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import {
		cycleFailureMessage,
		cycleLengths,
		lengthLabel,
		readCycleFailure,
		teamCyclesPath,
		weekdayLabel,
		weekdays,
		type CadenceSetting,
		type CycleCadence,
	} from "#lib/cycles/cycles.js";
	import { cycleWindow } from "#lib/time.js";
	import type { Team } from "#lib/team/teams.js";

	let {
		workspace,
		team,
		setting,
		locked = false,
	}: {
		workspace: { id: string; slug: string };
		team: Team;
		setting: CadenceSetting;
		locked?: boolean;
	} = $props();

	const edits = new SettingEdits<CadenceSetting>(refresh);
	const defaultCadence = { lengthWeeks: 2, startsOn: 1 };

	let stopping = $state(false);

	const current = $derived(edits.over(setting));
	const cadence = $derived(current.kind === "enabled" ? current.cadence : null);
	const path = $derived({ workspaceId: workspace.id, teamId: team.id });

	async function refresh() {
		await Promise.all([
			invalidate(keys.page(page.route.id)),
			invalidate(keys.cycles(workspace.id)),
		]);
	}

	function save(
		control: "start" | "length" | "weekday",
		next: Partial<Pick<CycleCadence, "lengthWeeks" | "startsOn">>
	) {
		void edits.perform({
			control,
			loaded: () => setting,
			change: (value) =>
				value.kind === "enabled" ? { ...value, cadence: { ...value.cadence, ...next } } : value,
			run: (value) => {
				const { lengthWeeks, startsOn } =
					value.kind === "enabled" ? value.cadence : { ...defaultCadence, ...next };

				return api.PUT("/workspaces/{workspaceId}/teams/{teamId}/cycle-cadence", {
					params: { path },
					body: { lengthWeeks, startsOn },
				});
			},
			confirmed: (answer) => () => ({ kind: "enabled", cadence: answer }),
			refused: (problem) => cycleFailureMessage(readCycleFailure(problem)),
		});
	}

	async function stop(): Promise<string | null> {
		const line = await edits.perform({
			control: "stop",
			loaded: () => setting,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/teams/{teamId}/cycle-cadence", { params: { path } }),
			confirmed: () => () => ({ kind: "disabled" }),
			refused: (problem) => cycleFailureMessage(readCycleFailure(problem)),
		});

		if (line === null) showSuccess(`${team.name} no longer uses cycles`);

		return line;
	}
</script>

<section class="flex flex-col gap-4">
	<div class="flex flex-col gap-1">
		<Heading>Cycles</Heading>
		<SupportingText>
			A repeating time box {team.name} plans against. Norn keeps the next three ready, so nobody has
			to remember to make them.
		</SupportingText>
	</div>

	{#if current.kind === "loading"}
		<Skeleton class="h-24" aria-busy="true" />
	{:else if current.kind === "unavailable"}
		<LoadFailure resource="cycle settings" retry />
	{:else if !cadence}
		<div class="flex flex-col gap-3 rounded-lg border border-line-subtle p-3">
			<SupportingText>
				{team.name} does not use cycles. Everything else about the team works exactly the same either
				way.
			</SupportingText>
			<div>
				<Button
					variant="secondary"
					disabled={locked}
					loading={edits.saving("start")}
					onclick={() => save("start", {})}
				>
					Use cycles for this team
				</Button>
			</div>
			<ControlFailure line={edits.failure("start")} />
		</div>
	{:else}
		<div class="grid gap-4 rounded-lg border border-line-subtle p-3 sm:grid-cols-[minmax(0,14rem)_minmax(0,14rem)] sm:[&>:nth-child(n+3)]:col-span-full">
			<div class="flex flex-col gap-1.5">
				<span class="text-sm text-ink-900" id="cycle-length-label">Length</span>
				<Select.Root
					type="single"
					value={String(cadence.lengthWeeks)}
					onValueChange={(value) => save("length", { lengthWeeks: Number(value) })}
					disabled={locked}
				>
					<Select.Trigger aria-labelledby="cycle-length-label">
						{lengthLabel(cadence.lengthWeeks)}
					</Select.Trigger>
					<Select.Content>
						{#each cycleLengths as weeks (weeks)}
							<Select.Item value={String(weeks)}>{lengthLabel(weeks)}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
				<ControlFailure line={edits.failure("length")} />
			</div>

			<div class="flex flex-col gap-1.5">
				<span class="text-sm text-ink-900" id="cycle-weekday-label">Starts on</span>
				<Select.Root
					type="single"
					value={String(cadence.startsOn)}
					onValueChange={(value) => save("weekday", { startsOn: Number(value) })}
					disabled={locked}
				>
					<Select.Trigger aria-labelledby="cycle-weekday-label">
						{weekdayLabel(cadence.startsOn)}
					</Select.Trigger>
					<Select.Content>
						{#each weekdays as day (day.value)}
							<Select.Item value={String(day.value)}>{day.label}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
				<ControlFailure line={edits.failure("weekday")} />
			</div>
			<SupportingText>
				Changing either of these leaves cycles that have already started alone.
			</SupportingText>

			{#if cadence.upcoming.length > 0}
				<div class="flex flex-col gap-1.5">
					<span class="text-sm text-ink-900">Queued</span>
					<ul class="flex flex-col gap-1">
						{#each cadence.upcoming as cycle (cycle.id)}
							<li class="flex items-baseline justify-between gap-2">
								<span class="text-sm text-ink-900">{cycle.name}</span>
								<Metadata format="number">
									{cycleWindow(cycle.startsOn, cycle.endsOn)}
								</Metadata>
							</li>
						{/each}
					</ul>
				</div>
			{/if}

			<div class="flex flex-wrap justify-between gap-2 border-t border-line-subtle pt-3">
				<Button variant="secondary" size="sm" href={teamCyclesPath(workspace.slug, team.key)}>
					All cycles
				</Button>
				<Button variant="ghost" size="sm" disabled={locked} onclick={() => (stopping = true)}>
					Stop using cycles
				</Button>
			</div>
		</div>
	{/if}
</section>

<ConfirmDialog
	bind:open={stopping}
	title="Stop using cycles in {team.name}?"
	description="Upcoming cycles with no issues in them are removed. Every other cycle keeps its issues, and you can turn cycles back on later."
	action="Stop using cycles"
	onconfirm={stop}
/>
