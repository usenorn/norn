import { randomUUID } from "node:crypto";
import { readFileSync } from "node:fs";
import { expect, test, type Page } from "@playwright/test";
import { at, fixture, statePath } from "./fixture";
import { writeAs } from "./queues";

const accessLog = process.env.NORN_E2E_API_LOG;
const correlationHeader = "x-correlation-id";
const settledAfterMs = 700;

const ordinaryCalls = 6;
const issueCalls = 19;
const projectCalls = 11;
const cycleCalls = 7;
const agentsCalls = 7;

type Handled = { correlation_id: string; method: string; path: string };

const made = { cycles: "", cycle: "", doc: "" };

const screens: Record<string, { path: () => string; calls?: number }> = {
	inbox: { path: () => "/inbox" },
	"my tasks": { path: () => "/my-tasks" },
	issues: { path: () => "/issues" },
	"issues as a board": { path: () => "/issues?layout=board" },
	"an issue": { path: () => `/issues/${fixture().issues[0].reference}`, calls: issueCalls },
	reviews: { path: () => "/reviews" },
	triage: { path: () => "/triage" },
	projects: { path: () => "/projects" },
	"a project": { path: () => "/projects/billing", calls: projectCalls },
	cycles: { path: () => made.cycles },
	"a cycle": { path: () => made.cycle, calls: cycleCalls },
	docs: { path: () => "/docs" },
	"a doc": { path: () => made.doc },
	memories: { path: () => "/memories" },
	"a team's issues": { path: () => `/teams/${fixture().teamKey}/issues` },
	"a team's projects": { path: () => `/teams/${fixture().teamKey}/projects` },
	settings: { path: () => "/settings" },
	members: { path: () => "/settings/members" },
	teams: { path: () => "/settings/teams" },
	labels: { path: () => "/settings/labels" },
	agents: { path: () => "/settings/agents", calls: agentsCalls },
	runners: { path: () => "/settings/runners" },
	"source control": { path: () => "/settings/source-control" },
	roadmap: { path: () => "/settings/roadmap" },
	imports: { path: () => "/settings/imports" },
	webhooks: { path: () => "/settings/webhooks" },
	notifications: { path: () => "/settings/notifications" },
};

function handled(correlationId: string): Handled[] {
	return readFileSync(accessLog ?? "", "utf8")
		.split("\n")
		.filter((line) => line.includes(correlationId) && line.includes('"request handled"'))
		.map((line) => JSON.parse(line) as Handled)
		.filter(({ path }) => !path.endsWith("/events"));
}

async function callsMadeOpening(page: Page, path: string): Promise<Handled[]> {
	const correlationId = randomUUID();

	await page.setExtraHTTPHeaders({ [correlationHeader]: correlationId });
	await page.evaluate((href) => {
		const link = document.createElement("a");
		link.href = href;
		link.dataset.sveltekitPreloadData = "off";
		document.body.append(link);
		link.click();
		link.remove();
	}, at(path));

	await page.waitForURL((url) => url.pathname + url.search === at(path));
	await expect(page.getByRole("progressbar", { name: "Loading page" })).toHaveCount(0);

	let calls = handled(correlationId);

	for (let seen = -1; seen !== calls.length; ) {
		seen = calls.length;
		await page.waitForTimeout(settledAfterMs);
		calls = handled(correlationId);
	}

	return calls;
}

test.describe("opening a screen", () => {
	test.skip(!accessLog && !process.env.CI, "set NORN_E2E_API_LOG to the API's log file");

	test.beforeAll(async ({ browser }) => {
		const owner = await browser.newPage({ storageState: statePath });
		const key = `A${Math.random().toString(36).replace(/[^a-z]/g, "").slice(0, 3).toUpperCase()}`;
		const team = await writeAs<{ id: string }>(owner, "post", "/teams", { key, name: `Team ${key}` });

		await writeAs(owner, "put", `/teams/${team.id}/cycle-cadence`, { lengthWeeks: 2, startsOn: 1 });

		const cycles = await owner.request.get(
			`/v1/workspaces/${fixture().workspaceId}/cycles?teamId=${team.id}`
		);
		const [cycle] = (await cycles.json()) as { number: number }[];

		const doc = await writeAs<{ id: string }>(owner, "post", "/docs", {
			title: "Handbook",
			markdown: "# Handbook",
			audience: { visibility: "workspace" },
		});

		made.cycles = `/cycles/${key}`;
		made.cycle = `/cycles/${key}/${cycle.number}`;
		made.doc = `/docs/${doc.id}`;

		await owner.close();
	});

	for (const [name, { path, calls: allowed = ordinaryCalls }] of Object.entries(screens)) {
		test(`${name} stays within ${allowed} API calls`, async ({ page }) => {
			await page.goto(at("/views"));
			await expect(page.getByRole("complementary").first()).toBeVisible();
			await page.waitForTimeout(settledAfterMs);

			const calls = await callsMadeOpening(page, path());
			const listed = calls.map((call) => `${call.method} ${call.path}`).join("\n");

			test.info().annotations.push({ type: "api calls", description: String(calls.length) });
			expect(calls.length, "no call was seen, so the API's log is not being read").toBeGreaterThan(0);
			expect(calls.length, listed).toBeLessThanOrEqual(allowed);
		});
	}
});
