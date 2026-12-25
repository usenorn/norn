import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const held = vi.hoisted(() => ({
	calls: [] as string[],
	settle: [] as (() => void)[],
	route: { to: null as unknown },
}));

vi.mock("#lib/api/invalidate.js", () => ({
	invalidate: (key: string) =>
		new Promise<void>((done) => {
			held.calls.push(key);
			held.settle.push(done);
		}),
}));

vi.mock("$app/navigation", () => ({
	refreshAll: () =>
		new Promise<void>((done) => {
			held.calls.push("*");
			held.settle.push(done);
		}),
}));

vi.mock("$app/state", () => ({ navigating: held.route }));

import { RealtimeConnection, refetchWindowMs } from "./connection.svelte";

function land() {
	for (const done of held.settle.splice(0)) done();
}

describe("refetching after a realtime event", () => {
	beforeEach(() => {
		vi.useFakeTimers();
		held.calls.length = 0;
		held.settle.length = 0;
		held.route.to = null;
	});

	afterEach(() => {
		vi.useRealTimers();
	});

	it("batches the keys and invalidates them once the window closes", async () => {
		const realtime = new RealtimeConnection();

		realtime.refetch("issues");
		realtime.refetch("issues", "triage");

		expect(held.calls).toEqual([]);

		await vi.advanceTimersByTimeAsync(refetchWindowMs);

		expect(held.calls).toEqual(["issues", "triage"]);
	});

	it("waits for a navigation that is under way instead of cancelling it, then applies the keys", async () => {
		const realtime = new RealtimeConnection();

		held.route.to = { url: new URL("https://norn.test/w/issues/BIL-6") };
		realtime.refetch("issues");

		await vi.advanceTimersByTimeAsync(refetchWindowMs);
		await vi.advanceTimersByTimeAsync(refetchWindowMs);

		expect(held.calls).toEqual([]);

		held.route.to = null;

		await vi.advanceTimersByTimeAsync(refetchWindowMs);

		expect(held.calls).toEqual(["issues"]);
	});

	it("keeps keys that arrive while an invalidate is still running and applies them next", async () => {
		const realtime = new RealtimeConnection();

		realtime.refetch("issues");
		await vi.advanceTimersByTimeAsync(refetchWindowMs);

		expect(held.calls).toEqual(["issues"]);

		realtime.refetch("inbox");
		land();
		await vi.advanceTimersByTimeAsync(refetchWindowMs);

		expect(held.calls).toEqual(["issues", "inbox"]);
	});

	it("turns a resync into one refreshAll that also waits for the navigation", async () => {
		const realtime = new RealtimeConnection();

		held.route.to = { url: new URL("https://norn.test/w/issues/BIL-6") };
		realtime.refetch("issues");
		realtime.resync();

		await vi.advanceTimersByTimeAsync(refetchWindowMs);

		expect(held.calls).toEqual([]);

		held.route.to = null;

		await vi.advanceTimersByTimeAsync(refetchWindowMs);

		expect(held.calls).toEqual(["*"]);

		land();
		await vi.advanceTimersByTimeAsync(refetchWindowMs);

		expect(held.calls).toEqual(["*"]);
	});

	it("drops what it was holding when the connection closes", async () => {
		const realtime = new RealtimeConnection();

		realtime.refetch("issues");
		realtime.resync();
		realtime.close();

		await vi.advanceTimersByTimeAsync(refetchWindowMs * 2);

		expect(held.calls).toEqual([]);
		expect(vi.getTimerCount()).toBe(0);
	});
});

describe("a stream that drops", () => {
	const streams: FakeStream[] = [];

	class FakeStream {
		static CLOSED = 2;
		readyState = 1;
		onopen: (() => void) | null = null;
		onerror: (() => void) | null = null;
		heard = new Map<string, (message: { data: string; lastEventId: string }) => void>();

		constructor(readonly url: string) {
			streams.push(this);
		}

		addEventListener(kind: string, hear: (message: { data: string; lastEventId: string }) => void) {
			this.heard.set(kind, hear);
		}

		close() {
			this.readyState = FakeStream.CLOSED;
		}

		refuse() {
			this.close();
			this.onerror?.();
		}
	}

	beforeEach(() => {
		vi.useFakeTimers();
		vi.stubGlobal("EventSource", FakeStream);
		streams.length = 0;
		held.calls.length = 0;
		held.route.to = null;
	});

	afterEach(() => {
		vi.unstubAllGlobals();
		vi.useRealTimers();
	});

	it("is opened again from the last event it carried, and waits longer each time it is refused", async () => {
		const realtime = new RealtimeConnection();

		realtime.open("w", "");
		streams[0].onopen?.();
		streams[0].heard.get("issue.updated")?.({ data: "{}", lastEventId: "17-0" });
		streams[0].refuse();

		expect(realtime.state).toBe("reconnecting");

		await vi.advanceTimersByTimeAsync(1000);
		expect(streams).toHaveLength(2);
		expect(streams[1].url).toContain("after=17-0");

		streams[1].refuse();
		await vi.advanceTimersByTimeAsync(999);
		expect(streams).toHaveLength(2);
		await vi.advanceTimersByTimeAsync(1001);
		expect(streams).toHaveLength(3);

		streams[2].onopen?.();
		expect(realtime.state).toBe("live");
		realtime.close();
		expect(vi.getTimerCount()).toBe(0);
	});

	it("reads everything again when it comes back without knowing where it stopped", async () => {
		const realtime = new RealtimeConnection();

		realtime.open("w", "");
		streams[0].onopen?.();
		streams[0].refuse();
		await vi.advanceTimersByTimeAsync(1000);
		streams[1].onopen?.();
		await vi.advanceTimersByTimeAsync(refetchWindowMs);

		expect(held.calls).toEqual(["*"]);
		realtime.close();
	});
});
