import { afterEach, describe, expect, it, vi } from "vitest";
import { AuditExport } from "./audit-export.svelte.js";

const line = new TextEncoder().encode("{}\n");

function answering(body: ReadableStream<Uint8Array> | null, status = 200) {
	vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(body, { status })));
}

afterEach(() => vi.unstubAllGlobals());

describe("exporting the audit log", () => {
	it("says nothing was saved when the record is cut short", async () => {
		let sent = false;

		answering(
			new ReadableStream({
				pull(controller) {
					if (sent) controller.error(new Error("dropped"));
					else controller.enqueue(line);
					sent = true;
				},
			})
		);

		const exporting = new AuditExport();

		await exporting.start("/export", {});
		expect(exporting.state).toMatchObject({
			kind: "failed",
			line: expect.stringContaining("nothing was saved"),
		});
	});

	it("tells a refusal apart from a failure", async () => {
		const exporting = new AuditExport();

		answering(null, 403);
		await exporting.start("/export", {});
		expect(exporting.state).toMatchObject({ line: expect.stringContaining("may not export") });

		answering(null, 500);
		await exporting.start("/export", {});
		expect(exporting.state).toMatchObject({ line: expect.stringContaining("could not start") });
	});
});
