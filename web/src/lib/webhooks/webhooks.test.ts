import { describe, expect, it } from "vitest";
import { chosenEvents, settlingEvery, withQueued, type WebhookDelivery } from "./webhooks";

const delivery = (change: Partial<WebhookDelivery> = {}): WebhookDelivery => ({
	id: "d1",
	event: "webhook.test",
	state: "pending",
	attempt: 0,
	createdAt: "2026-08-05T09:00:00Z",
	...change,
});

describe("following deliveries", () => {
	it("looks often for one not sent yet, seldom for a retry, never once all have settled", () => {
		const settled = delivery({ state: "succeeded", attempt: 1 });
		const retrying = delivery({ attempt: 2 });

		expect(settlingEvery([settled, retrying, delivery()])).toBe(3_000);
		expect(settlingEvery([settled, retrying])).toBe(30_000);
		expect(settlingEvery([settled])).toBeNull();
	});

	it("does not list a queued delivery twice once the server lists it", () => {
		const view = {
			kind: "detail" as const,
			webhook: {
				id: "w1",
				name: "Relay",
				url: "https://example.com",
				events: [],
				secretHint: "",
				enabled: true,
				failureStreak: 0,
				createdAt: "",
				updatedAt: "",
			},
			deliveries: [delivery({ state: "succeeded" })],
		};

		expect(withQueued(delivery())(view)).toBe(view);
		expect(withQueued(delivery({ id: "d2" }))(view)).toMatchObject({
			deliveries: [{ id: "d2" }, { id: "d1" }],
		});
	});

	it("keeps only events that exist, in the catalogue's order", () => {
		expect(chosenEvents(["issue.updated", "nothing.real", "issue.created"])).toEqual([
			"issue.created",
			"issue.updated",
		]);
	});
});
