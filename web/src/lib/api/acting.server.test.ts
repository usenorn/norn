import { describe, expect, it, vi } from "vitest";

vi.mock("./server", () => ({ apiForEvent: vi.fn(), hasSession: vi.fn() }));

import { askedFrom } from "./acting.server";

const called = new URL("https://norn.test/_app/remote/1x2y3z/matchingMembers");

function remote(referer?: string) {
	return {
		isRemoteRequest: true,
		params: {},
		url: called,
		request: new Request(called, { headers: referer ? { referer } : {} }),
	};
}

describe("the page a request was asked from", () => {
	it("is the calling page for a remote query, with its account and its workspace", () => {
		const from = askedFrom(remote("https://norn.test/northwind/issues?s=second"));

		expect(from.workspace).toBe("northwind");
		expect(from.url.searchParams.get("s")).toBe("second");
	});

	it("is never taken from another site", () => {
		expect(askedFrom(remote("https://elsewhere.test/northwind?s=second")).url).toBe(called);
	});

	it("falls back to the request itself when no page is named", () => {
		expect(askedFrom(remote()).url).toBe(called);
	});

	it("is the request itself for a page, whatever linked to it", () => {
		const url = new URL("https://norn.test/labs/issues");
		const from = askedFrom({
			isRemoteRequest: false,
			params: { workspace: "labs" },
			url,
			request: new Request(url, { headers: { referer: "https://norn.test/northwind?s=second" } }),
		});

		expect(from).toEqual({ url, workspace: "labs" });
	});
});
