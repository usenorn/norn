import type { ApiResult } from "#lib/api/attempt.js";
import type { components } from "#lib/api/dashboard.gen.js";
import { UploadQueue } from "#lib/attachments/upload-queue.svelte.js";
import type { UploadTask } from "#lib/attachments/upload.js";
import type { DelegateIssueInput } from "#lib/agents/delegate-schema.js";
import { CommentDrafts } from "#lib/comments/comment-drafts.svelte.js";
import { Autosave, type SaveOutcome } from "#lib/editor/autosave.svelte.js";
import { asDocument, emptyDocument, sameDocument, type Document } from "#lib/editor/document.js";
import { outlivesPage } from "#lib/editor/keepalive.js";
import { showFailure } from "#lib/toast/toasts.js";
import { IssueEdits } from "./issue-edits.svelte.js";
import { readIssueFailure, type DescribedIssue } from "./issues.js";

export type WritingTarget = { accountId: string; workspaceId: string; issueId: string };

export type WritingPlace = { reference: string; href: string; refresh: () => Promise<void> };

export type SendIssue = (
	target: WritingTarget,
	body: components["schemas"]["UpdateIssueRequest"],
	keepalive: boolean
) => Promise<ApiResult<unknown>>;

const noBrief: DelegateIssueInput = { agentAccountId: "", brief: "" };

export class IssueWriting {
	readonly target: WritingTarget;
	readonly edits: IssueEdits;
	readonly saver = new Autosave(() => this.#save());
	readonly talk = new CommentDrafts();
	readonly bodyUploads: UploadQueue;
	readonly commentUploads: UploadQueue;

	editing = $state<"title" | "description" | null>(null);
	title = $state("");
	conflicted = $state(false);
	brief = $state.raw<DelegateIssueInput>(noBrief);

	#described = $state.raw<Document>(emptyDocument);
	#base = $state.raw<Document>(emptyDocument);
	#titled = $state("");
	#version = 0;
	#place: WritingPlace | null = null;
	#attended = false;
	#hiding = false;

	constructor(target: WritingTarget, send: SendIssue) {
		this.target = target;
		this.edits = new IssueEdits(
			(_, body) => send(target, body, this.#hiding && outlivesPage(body)),
			(answered) => {
				if (answered.id === target.issueId && answered.version === this.#version + 1) {
					this.#version = answered.version;
				}
			}
		);

		const lost = (task: UploadTask) => this.#lose(task);

		this.bodyUploads = new UploadQueue(target, lost);
		this.commentUploads = new UploadQueue(target, lost);
	}

	get described(): Document {
		return this.#described;
	}

	get version(): number {
		return this.#version;
	}

	get rewritten(): boolean {
		return !sameDocument(this.#described, this.#base);
	}

	get retitled(): boolean {
		return this.editing === "title" && this.title !== this.#titled;
	}

	get attended(): boolean {
		return this.#attended;
	}

	get unsent(): boolean {
		return (
			this.rewritten ||
			this.retitled ||
			this.talk.unsent ||
			this.bodyUploads.active ||
			this.commentUploads.active
		);
	}

	get atRisk(): boolean {
		return (
			this.retitled ||
			this.talk.unsent ||
			this.bodyUploads.active ||
			this.commentUploads.active ||
			(this.rewritten && !this.#savesOnLeaving)
		);
	}

	get lasting(): boolean {
		return (
			this.unsent ||
			this.edits.saving ||
			this.brief.brief.trim() !== "" ||
			this.bodyUploads.tasks.length > 0 ||
			this.commentUploads.tasks.length > 0
		);
	}

	attend(place: WritingPlace) {
		this.#place = place;
		this.#attended = true;
	}

	open(field: "title" | "description", issue: DescribedIssue) {
		this.title = issue.title;
		this.#titled = issue.title;
		if (!this.rewritten) this.#rebase(issue);
		this.editing = field;
	}

	describe(written: Document) {
		this.#described = written;
		if (this.rewritten && !this.conflicted) this.saver.schedule();
	}

	close() {
		this.editing = null;

		if (this.rewritten && !this.conflicted) void this.saver.flush();
		else this.saver.stop();
	}

	saved(written: Document) {
		this.#base = written;
		this.conflicted = false;
		this.editing = null;
		this.saver.rest();
	}

	takeTheirs(issue: DescribedIssue) {
		this.#rebase(issue);
		this.saver.rest();
	}

	discard(issue: DescribedIssue) {
		if (this.editing !== "title") this.takeTheirs(issue);
		this.editing = null;
	}

	keepMine(issue: DescribedIssue) {
		this.#base = asDocument(issue.descriptionDoc);
		this.#version = issue.version;
		this.conflicted = false;
		this.saver.rest();
	}

	forgetBrief() {
		this.brief = noBrief;
	}

	flush(): void {
		if (this.rewritten && !this.conflicted) void this.saver.flush();
	}

	flushWhileHiding() {
		if (!this.rewritten || this.conflicted) return;

		this.#hiding = true;
		void this.saver.flush().finally(() => (this.#hiding = false));
	}

	async leave(): Promise<void> {
		this.#attended = false;
		if (!this.retitled) this.editing = null;
		this.bodyUploads.clearLanded();
		this.saver.stop();

		if (!this.rewritten || this.conflicted) return;

		const outcome = await this.saver.flush();

		if (outcome === "saved" || this.#attended || !this.#place) return;

		const { reference, href } = this.#place;

		showFailure(`The description of ${reference} was not saved.`, {
			detail: "What you wrote is kept. Open the issue to finish.",
			href,
		});
	}

	get #savesOnLeaving(): boolean {
		const { kind } = this.saver.state;

		return (
			!this.conflicted &&
			kind !== "failed" &&
			kind !== "unknown" &&
			outlivesPage({ descriptionDoc: this.#described, expectedVersion: this.#version })
		);
	}

	#rebase(issue: DescribedIssue) {
		this.#described = asDocument(issue.descriptionDoc);
		this.#base = this.#described;
		this.#version = issue.version;
		this.conflicted = false;
	}

	#lose(task: UploadTask) {
		if (this.#attended || !this.#place) return;

		const { reference, href } = this.#place;

		showFailure(`${task.name} did not upload to ${reference}.`, {
			detail: "Open the issue to try again.",
			href,
		});
	}

	async #save(): Promise<SaveOutcome> {
		if (this.conflicted) return "conflict";
		if (!this.rewritten) return "saved";

		const written = this.#described;
		const outcome = await this.edits.change(
			{ id: this.target.issueId, version: this.#version },
			{ descriptionDoc: written },
			{ descriptionDoc: written },
			() => this.#version
		);

		if (outcome.kind === "unknown") return "unknown";

		if (outcome.kind === "refused") {
			if (readIssueFailure(outcome.problem).kind !== "stale") return "failed";

			if (this.#attended) await this.#place?.refresh();

			this.conflicted = true;

			return "conflict";
		}

		if (!outcome.value) return "unknown";

		this.#base = written;

		return "saved";
	}
}
