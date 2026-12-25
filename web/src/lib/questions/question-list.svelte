<script lang="ts">
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import CircleHelp from "@lucide/svelte/icons/circle-help";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import Tag from "#lib/components/norn/tag.svelte";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { Drafts } from "#lib/drafts.svelte.js";
	import { keepsFocus } from "#lib/keep-focus.js";
	import { onDateAndTime } from "#lib/time.js";
	import { standingLine, statusLine, type IssueQuestion } from "./questions";

	let {
		questions,
		timezone,
		canAnswer,
		refusal,
		onanswer,
		ondismiss,
		drafts = new Drafts(),
	}: {
		questions: IssueQuestion[];
		timezone: string;
		canAnswer: boolean;
		refusal?: string;
		onanswer: (question: IssueQuestion, answer: string) => Promise<string | null>;
		ondismiss: (question: IssueQuestion) => Promise<string | null>;
		drafts?: Drafts;
	} = $props();

	let sent = $state.raw<Record<string, string>>({});
	let failures = $state.raw<Record<string, string | null>>({});
	let dismissing = $state.raw<IssueQuestion | null>(null);
	let confirming = $state(false);

	const pending = new Pending();

	function open(question: IssueQuestion) {
		drafts.open(question.id, question.allowFreeText ? question.standing : "");
	}

	async function send(question: IssueQuestion, answer: string) {
		const line = await pending.once(question.id, async () => {
			sent = { ...sent, [question.id]: answer };
			failures = { ...failures, [question.id]: null };

			return onanswer(question, answer);
		});

		if (line === undefined) return;

		failures = { ...failures, [question.id]: line };

		if (line === null) drafts.close(question.id);
	}

	function askToDismiss(question: IssueQuestion) {
		dismissing = question;
		confirming = true;
	}
</script>

<ul {@attach keepsFocus} class="flex min-w-0 flex-col divide-y divide-line-subtle">
	{#each questions as question (question.id)}
		{@const waiting = pending.busy(question.id)}
		{@const open_ = question.state === "asked" && !question.expired}
		<li class="flex min-w-0 flex-col gap-1.5 py-2">
			<div class="flex min-w-0 items-start gap-2">
				<span class="mt-0.5 text-muted-foreground">
					<CircleHelp aria-hidden="true" class="size-3.5" />
				</span>

				<div class="flex min-w-0 flex-1 flex-col gap-1">
					<div class="flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-1">
						<span class="min-w-0 basis-full text-sm leading-normal font-medium text-ink-900 text-pretty sm:flex-1">
							{question.question}
						</span>
						<span
							class="text-xs {open_ && question.blocking
								? 'text-warning'
								: 'text-muted-foreground'}"
						>
							{statusLine(question, canAnswer)}
						</span>
					</div>

					<SupportingText>
						{standingLine(question)}
					</SupportingText>

					<div class="flex flex-wrap items-center gap-1.5">
						{#if question.askedByName}
							<Tag name="{question.askedByName} asked" />
						{/if}
						{#if question.executionId}
							<Tag name="while running" />
						{/if}
						<Metadata format="number">
							{question.answered && question.answeredAt
								? onDateAndTime(question.answeredAt, timezone)
								: onDateAndTime(question.deadline, timezone)}
						</Metadata>
					</div>

					{#if !canAnswer && open_ && refusal}
						<SupportingText size="caption">{refusal}</SupportingText>
					{/if}

					{#if failures[question.id]}
						<p role="alert" class="text-xs text-destructive">
							Couldn’t save your answer. {failures[question.id]}
						</p>
					{/if}

					{#if canAnswer && open_}
						{#if question.options && question.options.length > 0}
							<div class="flex flex-wrap gap-1.5">
								{#each question.options as option (option)}
									<Button
										variant="secondary"
										size="sm"
										loading={waiting && sent[question.id] === option}
										disabled={waiting}
										onclick={() => send(question, option)}
									>
										{option}
									</Button>
								{/each}
							</div>
						{/if}

						{#if drafts.has(question.id)}
							<div class="flex min-w-0 flex-col gap-1.5">
								<Textarea
									bind:value={
										() => drafts.of(question.id),
										(text) => drafts.write(question.id, text)
									}
									{@attach drafts.focusOnce(question.id)}
									rows={2}
									aria-label="Your answer"
									disabled={waiting}
								/>
								<div class="flex flex-wrap gap-1.5">
									<Button
										size="sm"
										disabled={drafts.of(question.id).trim() === ""}
										loading={waiting}
										onclick={() => send(question, drafts.of(question.id))}
									>
										Answer
									</Button>
									<Button variant="ghost" size="sm" disabled={waiting} onclick={() => drafts.close(question.id)}>
										Cancel
									</Button>
								</div>
							</div>
						{:else}
							<div class="flex flex-wrap gap-1.5">
								{#if question.allowFreeText}
									<Button
										variant={question.options?.length ? "ghost" : "secondary"}
										size="sm"
										class="w-max"
										disabled={waiting}
										onclick={() => open(question)}
									>
										{question.options?.length ? "Say something else" : "Answer this"}
									</Button>
								{/if}
								<Button
									variant="ghost"
									size="sm"
									class="w-max"
									disabled={waiting}
									onclick={() => askToDismiss(question)}
								>
									Dismiss
								</Button>
							</div>
						{/if}
					{/if}
				</div>
			</div>
		</li>
	{/each}
</ul>

<ConfirmDialog
	bind:open={confirming}
	title="Dismiss this question?"
	description={dismissing?.blocking
		? "Nobody will be able to answer it, and the run waiting on it stops."
		: "Nobody will be able to answer it, and the agent keeps working on its default."}
	action="Dismiss question"
	onconfirm={async () => (dismissing ? ondismiss(dismissing) : null)}
/>
