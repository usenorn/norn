import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { reportingFetch } from "./reporting-fetch";

class Sending {
	static last: Sending;

	upload: { onprogress?: (event: object) => void } = {};
	headers: Record<string, string> = {};
	status = 0;
	responseText = "";
	onload?: () => void;
	onerror?: () => void;
	onabort?: () => void;
	onloadend?: () => void;

	constructor() {
		Sending.last = this;
	}

	open() {}
	send() {}
	setRequestHeader(name: string, value: string) {
		this.headers[name] = value;
	}
	getResponseHeader() {
		return "application/json";
	}
	abort() {
		this.onabort?.();
		this.onloadend?.();
	}
	answer(status: number, body: string) {
		this.status = status;
		this.responseText = body;
		this.onload?.();
		this.onloadend?.();
	}
}

const request = (signal?: AbortSignal) =>
	new Request("http://localhost/v1/file", { method: "POST", body: "rows", signal });

beforeEach(() => vi.stubGlobal("XMLHttpRequest", Sending));
afterEach(() => vi.unstubAllGlobals());

it("reports how much has been sent and hands back the answer", async () => {
	const shares: number[] = [];
	const answered = reportingFetch((share) => shares.push(share))(request());

	await vi.waitFor(() => expect(Sending.last?.upload.onprogress).toBeDefined());
	Sending.last.upload.onprogress?.({ lengthComputable: true, loaded: 1, total: 4 });
	Sending.last.answer(201, '{"fileName":"rows.csv"}');

	const response = await answered;

	expect(shares).toEqual([0.25]);
	expect(response.status).toBe(201);
	expect(await response.json()).toEqual({ fileName: "rows.csv" });
});

it("stops sending when the caller does", async () => {
	const stop = new AbortController();
	const before = Sending.last;
	const answered = reportingFetch(() => {})(request(stop.signal));
	const refused = expect(answered).rejects.toMatchObject({ name: "AbortError" });

	await vi.waitFor(() => expect(Sending.last).not.toBe(before));
	stop.abort();
	await refused;
});
