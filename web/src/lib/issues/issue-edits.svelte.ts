import { attempt, type ApiResult, type Outcome } from "#lib/api/attempt.js";
import type { components } from "#lib/api/dashboard.gen.js";
import type { DescribedIssue } from "./issues.js";
import { withdrawUndo } from "./undo.js";
import { expectedVersion, remember } from "./versions.js";

export type IssueChange = Omit<components["schemas"]["UpdateIssueRequest"], "expectedVersion">;

type Send = (
	issueId: string,
	body: components["schemas"]["UpdateIssueRequest"]
) => Promise<ApiResult<unknown>>;

type Versioned = Pick<DescribedIssue, "id" | "version">;

type Shown = { id: number; issueId: string; fields: Partial<DescribedIssue> };

export class IssueEdits {
	#send: Send;
	#shown = $state.raw<Shown[]>([]);
	#answered = $state.raw<DescribedIssue | null>(null);
	#sequence = 0;
	#last: Promise<unknown> = Promise.resolve();
	#onanswer: (issue: DescribedIssue) => void;

	constructor(send: Send, onanswer: (issue: DescribedIssue) => void = () => {}) {
		this.#send = send;
		this.#onanswer = onanswer;
	}

	get saving(): boolean {
		return this.#shown.length > 0;
	}

	latest(read: DescribedIssue): DescribedIssue {
		const answered = this.#answered;

		return answered?.id === read.id && answered.version > read.version ? answered : read;
	}

	over(read: DescribedIssue): DescribedIssue {
		return this.#shown
			.filter((shown) => shown.issueId === read.id)
			.reduce((issue, shown) => ({ ...issue, ...shown.fields }), this.latest(read));
	}

	show(issueId: string, fields: Partial<DescribedIssue>): () => void {
		const id = ++this.#sequence;

		this.#shown = [...this.#shown, { id, issueId, fields }];

		return () => (this.#shown = this.#shown.filter((shown) => shown.id !== id));
	}

	async idle(): Promise<void> {
		await this.#last;
	}

	accept(value: unknown): DescribedIssue | null {
		const issue = asIssue(value);

		if (!issue) return null;

		remember(issue);
		this.#answered = issue;
		this.#onanswer(issue);

		return issue;
	}

	change(
		issue: Versioned,
		body: IssueChange,
		fields: Partial<DescribedIssue>,
		expected?: () => number
	): Promise<Outcome<DescribedIssue | null>> {
		return this.perform(issue, fields, () =>
			this.#send(issue.id, { ...body, expectedVersion: expected?.() ?? expectedVersion(issue) })
		);
	}

	perform(
		issue: Versioned,
		fields: Partial<DescribedIssue>,
		run: (version: number) => Promise<ApiResult<unknown>>
	): Promise<Outcome<DescribedIssue | null>> {
		const id = ++this.#sequence;

		withdrawUndo([issue.id], Object.keys(fields));
		this.#shown = [...this.#shown, { id, issueId: issue.id, fields }];

		const settled = this.#last.then(async () => {
			const outcome = await attempt<unknown>({ run: () => run(expectedVersion(issue)) });

			const accepted = outcome.kind === "done" ? this.accept(outcome.value) : null;

			this.#shown = this.#shown.filter((shown) => shown.id !== id);

			return outcome.kind === "done" ? { kind: "done" as const, value: accepted } : outcome;
		});

		this.#last = settled;

		return settled;
	}
}

function asIssue(value: unknown): DescribedIssue | null {
	return value && typeof value === "object" && "reference" in value && "version" in value
		? (value as DescribedIssue)
		: null;
}
