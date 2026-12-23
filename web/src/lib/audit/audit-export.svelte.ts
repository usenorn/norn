export type AuditExportState =
	| { kind: "idle" }
	| { kind: "running"; received: number }
	| { kind: "failed"; line: string };

const fileName = "norn-audit.ndjson";
const releaseAfterMs = 60_000;

export class AuditExport {
	state = $state.raw<AuditExportState>({ kind: "idle" });

	#asked: AbortController | null = null;

	async start(path: string, headers: Record<string, string>) {
		if (this.state.kind === "running") return;

		const asked = new AbortController();

		this.#asked = asked;
		this.state = { kind: "running", received: 0 };

		try {
			const response = await fetch(path, {
				credentials: "same-origin",
				headers,
				signal: asked.signal,
			});

			if (!response.ok || !response.body) {
				this.state = { kind: "failed", line: refusedLine(response.status) };

				return;
			}

			save(await this.#collect(response.body));
			this.state = { kind: "idle" };
		} catch {
			this.state = asked.signal.aborted
				? { kind: "idle" }
				: {
						kind: "failed",
						line: "The connection dropped before the whole record arrived, so nothing was saved. Try again.",
					};
		}
	}

	stop() {
		this.#asked?.abort();
	}

	async #collect(body: ReadableStream<Uint8Array<ArrayBuffer>>): Promise<Blob> {
		const reader = body.getReader();
		const parts: Uint8Array<ArrayBuffer>[] = [];
		let received = 0;

		for (;;) {
			const { done, value } = await reader.read();

			if (done) return new Blob(parts, { type: "application/x-ndjson" });

			parts.push(value);
			received += value.byteLength;
			this.state = { kind: "running", received };
		}
	}
}

function refusedLine(status: number): string {
	switch (status) {
		case 403:
			return "You may not export the audit log. Ask an administrator to grant you audit access.";
		case 422:
			return "Those filters cannot be exported. Check the dates and try again.";
		case 503:
			return "This instance's licence does not cover the audit log.";
		default:
			return "The export could not start. Try again in a moment.";
	}
}

function save(record: Blob) {
	const url = URL.createObjectURL(record);
	const link = document.createElement("a");

	link.href = url;
	link.download = fileName;
	link.click();
	setTimeout(() => URL.revokeObjectURL(url), releaseAfterMs);
}
