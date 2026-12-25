import { getContext, setContext } from "svelte";
import { refreshAll } from "$app/navigation";
import { invalidate } from "#lib/api/invalidate.js";
import { navigating } from "$app/state";
import { keys } from "#lib/api/keys.js";
import { sessionParam } from "#lib/account/accounts.js";
import type { components } from "#lib/api/dashboard.gen.js";

export type Issue = components["schemas"]["Issue"];
export type IssueComment = components["schemas"]["IssueComment"];

export type RealtimeState = "connecting" | "live" | "reconnecting" | "stale" | "off";

export type RealtimeEventKind =
	| "issue.created"
	| "issue.updated"
	| "issue.deleted"
	| "comment.posted"
	| "comment.edited"
	| "comment.deleted"
	| "notification.arrived"
	| "membership.changed"
	| "execution.updated"
	| "execution.event"
	| "execution.changeset"
	| "execution.plan"
	| "execution.review"
	| "question.asked"
	| "question.settled";

export type RealtimeEvent = {
	kind: RealtimeEventKind;
	issueId: string;
	teamId: string;
	actorId: string;
	subject: string;
	payload: unknown;
};

export type RealtimeHandler = (event: RealtimeEvent) => void;

export const staleAfterMs = 30_000;

export const connectTimeoutMs = 15_000;

export const refetchWindowMs = 400;

export const refetchCeilingMs = 5_000;

export const retryCeilingMs = 30_000;

const key = Symbol("norn.realtime");

export class RealtimeConnection {
	state = $state<RealtimeState>("connecting");

	#source: EventSource | null = null;
	#handlers = new Set<RealtimeHandler>();
	#staleTimer: ReturnType<typeof setTimeout> | undefined;
	#connectTimer: ReturnType<typeof setTimeout> | undefined;
	#refetchTimer: ReturnType<typeof setTimeout> | undefined;
	#pending = new Set<string>();
	#resync = false;
	#flushing = false;
	#window = refetchWindowMs;
	#retryTimer: ReturnType<typeof setTimeout> | undefined;
	#retries = 0;
	#opened = false;
	#cursor = "";
	#workspaceId = "";
	#slot = "";
	#topics = "workspace,inbox";

	get connected(): boolean {
		return this.state === "live";
	}

	get degraded(): boolean {
		return this.state === "stale" || this.state === "off";
	}

	open(workspaceId: string, slot: string, topics = "workspace,inbox") {
		if (typeof EventSource === "undefined") {
			this.state = "off";

			return;
		}

		if (
			this.#source &&
			this.#workspaceId === workspaceId &&
			this.#slot === slot &&
			this.#topics === topics
		) {
			return;
		}

		this.close();

		this.#workspaceId = workspaceId;
		this.#slot = slot;
		this.#topics = topics;
		this.#cursor = "";
		this.#opened = false;
		this.#retries = 0;
		this.state = "connecting";

		this.#connect();
	}

	#connect() {
		const query = new URLSearchParams({ topics: this.#topics });

		if (this.#slot) query.set(sessionParam, this.#slot);
		if (this.#cursor) query.set("after", this.#cursor);

		const source = new EventSource(`/v1/workspaces/${this.#workspaceId}/events?${query}`);

		this.#connectTimer = setTimeout(() => this.#reconnect(), connectTimeoutMs);

		source.onopen = () => {
			clearTimeout(this.#connectTimer);
			clearTimeout(this.#staleTimer);
			this.#staleTimer = undefined;
			this.#retries = 0;
			this.state = "live";

			if (this.#opened && !this.#cursor) this.resync();

			this.#opened = true;
		};

		source.onerror = () => {
			clearTimeout(this.#connectTimer);

			if (source.readyState === EventSource.CLOSED) {
				if (this.#opened) {
					this.#degrade();
				} else {
					this.state = "off";
					clearTimeout(this.#staleTimer);
					this.#staleTimer = undefined;
				}

				this.#retry();

				return;
			}

			this.#degrade();
		};

		source.addEventListener("resync", () => this.resync());

		for (const kind of eventKinds) {
			source.addEventListener(kind, (message) => this.#dispatch(kind, message as MessageEvent));
		}

		this.#source = source;
	}

	#retry() {
		const pause = Math.min(1000 * 2 ** this.#retries, retryCeilingMs);

		this.#retries += 1;
		this.#source?.close();
		this.#source = null;
		clearTimeout(this.#retryTimer);
		this.#retryTimer = setTimeout(() => this.#connect(), pause * (0.5 + Math.random() / 2));
	}

	#reconnect() {
		this.#degrade();
		this.#retry();
	}

	#degrade() {
		if (this.state !== "stale") this.state = "reconnecting";

		if (this.#staleTimer !== undefined) return;

		this.#staleTimer = setTimeout(() => {
			this.state = "stale";
			this.#staleTimer = undefined;
		}, staleAfterMs);
	}

	close() {
		clearTimeout(this.#staleTimer);
		clearTimeout(this.#connectTimer);
		clearTimeout(this.#refetchTimer);
		clearTimeout(this.#retryTimer);
		this.#staleTimer = undefined;
		this.#connectTimer = undefined;
		this.#refetchTimer = undefined;
		this.#pending.clear();
		this.#resync = false;
		this.#source?.close();
		this.#source = null;
	}

	on(handler: RealtimeHandler): () => void {
		this.#handlers.add(handler);

		return () => this.#handlers.delete(handler);
	}

	refetch(...invalidated: string[]) {
		for (const key of invalidated) this.#pending.add(key);

		this.#arm();
	}

	resync() {
		this.#resync = true;

		this.#arm();
	}

	#arm() {
		if (this.#refetchTimer || this.#flushing) return;

		this.#refetchTimer = setTimeout(() => {
			this.#refetchTimer = undefined;

			void this.flush();
		}, this.#window);
	}

	flush(): Promise<unknown> {
		if (this.#flushing) return Promise.resolve();

		if (!this.#resync && this.#pending.size === 0) return Promise.resolve();

		if (typeof document !== "undefined" && document.visibilityState === "hidden") {
			return Promise.resolve();
		}

		if (navigating.to !== null) {
			this.#arm();

			return Promise.resolve();
		}

		if (this.#resync) {
			this.#resync = false;
			this.#pending.clear();

			return this.#timed(() => refreshAll());
		}

		const invalidated = [...this.#pending];

		this.#pending.clear();

		return this.#timed(() => Promise.all(invalidated.map((key) => invalidate(key))));
	}

	async #timed(run: () => Promise<unknown>) {
		const started = Date.now();

		this.#flushing = true;

		try {
			await run();
		} finally {
			this.#flushing = false;
			this.#window = Math.min(
				Math.max(refetchWindowMs, (Date.now() - started) * 3),
				refetchCeilingMs
			);

			if (this.#resync || this.#pending.size > 0) this.#arm();
		}
	}

	#dispatch(kind: RealtimeEventKind, message: MessageEvent) {
		let event: RealtimeEvent;

		if (message.lastEventId) this.#cursor = message.lastEventId;

		try {
			event = { kind, ...JSON.parse(message.data) };
		} catch {
			return;
		}

		for (const handler of this.#handlers) handler(event);
	}
}

export const pollWhileDegradedMs = 30_000;

export function polledKeys(workspaceId: string): string[] {
	return [
		keys.issues(workspaceId),
		keys.triage(workspaceId),
		keys.inbox(workspaceId),
		keys.reviews(workspaceId),
	];
}

export function invalidatedBy(event: RealtimeEvent, workspaceId: string): string[] {
	switch (event.kind) {
		case "issue.created":
		case "issue.deleted":
			return [keys.issues(workspaceId), keys.triage(workspaceId)];
		case "issue.updated":
			return [keys.issues(workspaceId)];
		case "comment.posted":
		case "comment.edited":
		case "comment.deleted":
			return [];
		case "notification.arrived":
			return [keys.inbox(workspaceId)];
		case "membership.changed":
			return [keys.members(workspaceId), keys.teams(workspaceId), keys.workspaceScope(workspaceId)];
		case "execution.updated":
			return [keys.issue(event.issueId), keys.issues(workspaceId), keys.reviews(workspaceId)];
		case "execution.plan":
		case "execution.review":
			return [keys.reviews(workspaceId)];
		case "execution.event":
		case "execution.changeset":
			return [];
		case "question.asked":
		case "question.settled":
			return [keys.issue(event.issueId), keys.reviews(workspaceId)];
	}
}

const eventKinds: RealtimeEventKind[] = [
	"issue.created",
	"issue.updated",
	"issue.deleted",
	"comment.posted",
	"comment.edited",
	"comment.deleted",
	"notification.arrived",
	"membership.changed",
	"execution.updated",
	"execution.event",
	"execution.changeset",
	"execution.plan",
	"execution.review",
	"question.asked",
	"question.settled",
];

export function provideRealtime(): RealtimeConnection {
	const connection = new RealtimeConnection();

	setContext(key, connection);

	return connection;
}

export function useRealtime(): RealtimeConnection | undefined {
	return getContext<RealtimeConnection | undefined>(key);
}
