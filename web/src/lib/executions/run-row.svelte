<script lang="ts">
	import RunState from "./run-state.svelte";
	import { onDateAndTime } from "#lib/time.js";
	import { cn } from "#lib/utils.js";
	import { diffStatLine, type Execution, type ExecutionChangeSummary } from "./executions";

	let {
		execution,
		href,
		timezone,
		change,
		class: className,
	}: {
		execution: Execution;
		href: string;
		timezone: string;
		change?: ExecutionChangeSummary;
		class?: string;
	} = $props();
</script>

<a
	{href}
	class={cn(
		"grid min-w-0 grid-cols-[auto_1fr] items-center gap-x-3 gap-y-1 rounded-md px-2.5 py-2.5 md:flex motion-row last:border-b-0 hover:bg-accent",
		className
	)}
>
	<span class="w-20 flex-none tabular-nums text-sm text-muted-foreground sm:w-24">
		{execution.reference}
	</span>
	<RunState state={execution.state} class="w-24 flex-none justify-self-end sm:w-32" />
	<span class="col-span-full flex min-w-0 flex-1 flex-col gap-0.5">
		<span class="truncate text-md font-medium text-ink-900">
			{execution.issueTitle || execution.agentName || "A run"}
		</span>
		<span class="truncate text-xs text-muted-foreground">
			{execution.agentName ?? "An agent"}{execution.runnerName
				? ` on ${execution.runnerName}`
				: ""}{change && change.repositories > 0 ? ` · ${diffStatLine(change)}` : ""}
		</span>
	</span>
	<span class="col-span-full flex-none tabular-nums text-xs whitespace-nowrap text-muted-foreground">
		{onDateAndTime(execution.finishedAt ?? execution.queuedAt, timezone)}
	</span>
</a>
