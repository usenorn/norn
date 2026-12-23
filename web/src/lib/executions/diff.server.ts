import type { Client } from "openapi-fetch";
import type { paths } from "#lib/api/dashboard.gen.js";
import { internalOrigin } from "#lib/api/server.js";
import { diffFileMax, reviewBudget, type FileDiff } from "./diff";
import { highlighted } from "./highlight.server";
import { readPatch } from "./patch.server";
import { Recent } from "./recent.server";
import type { RepositoryDiff } from "./review";

type ReadyDiff = Extract<RepositoryDiff, { kind: "ready" }>;
type Artifact = { workspaceId: string; executionId: string; artifactId: string };

const patchBytesKept = 64 * 1024 * 1024;
const patchBytesMax = 16 * 1024 * 1024;
const overviewsKept = 16;
const filesKept = 256;

const patches = new Recent<ArrayBuffer>(patchBytesKept, (bytes) => bytes.byteLength);
const overviews = new Recent<ReadyDiff>(overviewsKept, () => 1);
const files = new Recent<FileDiff>(filesKept, () => 1);

async function addressOf(api: Client<paths>, path: Artifact): Promise<URL | null> {
	const answered = await api.GET(
		"/workspaces/{workspaceId}/executions/{executionId}/artifacts/{artifactId}/content",
		{ params: { path }, redirect: "manual" }
	);
	const target = answered.response.headers.get("location");

	return target ? new URL(target, internalOrigin()) : null;
}

async function storedPatch(address: URL, artifactId: string): Promise<Response | null> {
	let passed: Response | null = null;

	const bytes = await patches.take(artifactId, async () => {
		const stored = await fetch(address);

		if (!stored.ok) return null;

		const size = Number(stored.headers.get("content-length") ?? Infinity);

		if (size > patchBytesMax) {
			passed = stored;

			return null;
		}

		return stored.arrayBuffer();
	});

	if (bytes) return new Response(bytes);
	if (passed) return passed;

	const stored = await fetch(address);

	return stored.ok ? stored : null;
}

export async function readDiff(
	api: Client<paths>,
	workspaceId: string,
	executionId: string,
	artifactId: string | undefined
): Promise<RepositoryDiff> {
	if (!artifactId) return { kind: "absent" };

	try {
		const address = await addressOf(api, { workspaceId, executionId, artifactId });

		if (!address) return { kind: "failed" };

		const read = await overviews.take(artifactId, async () => {
			const stored = await storedPatch(address, artifactId);

			if (!stored) return null;

			const patch = await readPatch(stored, reviewBudget);

			return { kind: "ready", files: await highlighted(patch.files), truncated: patch.truncated };
		});

		return read ?? { kind: "failed" };
	} catch {
		return { kind: "failed" };
	}
}

export async function readFileDiff(
	api: Client<paths>,
	{ path, ...artifact }: Artifact & { path: string }
): Promise<FileDiff> {
	try {
		const address = await addressOf(api, artifact);

		if (!address) return { kind: "failed" };

		const read = await files.take(`${artifact.artifactId}:${path}`, async () => {
			const stored = await storedPatch(address, artifact.artifactId);

			if (!stored) return null;

			const patch = await readPatch(stored, {
				inline: Infinity,
				perFile: diffFileMax,
				files: Infinity,
				only: path,
			});
			const [file] = patch.files;

			if (!file) return null;
			if (patch.oversized) return { kind: "too_large", lines: file.additions + file.deletions };

			const [shown] = await highlighted([file]);

			return { kind: "ready", file: shown };
		});

		return read ?? { kind: "failed" };
	} catch {
		return { kind: "failed" };
	}
}
