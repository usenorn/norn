import { Tentative } from "#lib/api/tentative.svelte.js";
import { Turns } from "#lib/api/turns.js";
import { showFailure, showSuccess } from "#lib/toast/toasts.js";
import { sendStatus, statusMessage } from "./set-status.js";
import type { Issue } from "./issues.js";

export type StatusSurface = {
	workspaceId: string;
	loaded: unknown;
	hrefOf: (issue: Issue) => string;
	catchUp: () => void;
};

export class StatusMoves {
	#surface: () => StatusSurface;
	#changes = new Tentative<{ issueId: string; state: Issue["state"] }>();
	#turns = new Turns();

	constructor(surface: () => StatusSurface) {
		this.#surface = surface;
	}

	over(issues: Issue[]): Issue[] {
		const states = new Map(
			this.#changes.over(this.#surface().loaded).map(({ issueId, state }) => [issueId, state])
		);

		return issues.map((issue) => {
			const state = states.get(issue.id);

			return state ? { ...issue, state } : issue;
		});
	}

	async move(issue: Issue, state: Issue["state"]) {
		if (issue.state.id === state.id) return;

		const { workspaceId, hrefOf } = this.#surface();
		const id = this.#changes.begin({ issueId: issue.id, state });
		const outcome = await this.#turns.take(issue.id, () => sendStatus(workspaceId, issue, state));
		const said = statusMessage(outcome, issue.reference);

		if (outcome.kind === "changed") {
			this.#changes.settle(id, this.#surface().loaded);
			showSuccess(said, { href: hrefOf(issue) });
		} else {
			this.#changes.drop(id);
			showFailure(said, { href: hrefOf(issue) });
		}

		this.#surface().catchUp();
	}
}
