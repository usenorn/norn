import { expect, test } from "@playwright/test";
import { at, fixture, ordinaryStatePath } from "./fixture";
import { writeAs, type Filed } from "./queues";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;

const unreadCountsOnly = "00100";

test("somebody else's edit and comment reach an open issue without reloading it", async ({
	page,
	browser,
}) => {
	const issue = await writeAs<Filed>(page, "post", "/issues", {
		teamId: fixture().teamId,
		title: `Watched ${Date.now()}`,
	});
	const context = await browser.newContext({ storageState: ordinaryStatePath, baseURL: origin });
	const other = await context.newPage();
	const live = page.waitForResponse((answer) => answer.url().includes("/events?") && answer.ok());

	await page.goto(at(`/issues/${issue.reference}`));
	await live;
	await page.waitForLoadState("load");

	const reloads: string[] = [];

	page.on("request", (request) => {
		const asked = new URL(request.url());
		const layers = asked.searchParams.get("x-sveltekit-invalidated");

		if (!asked.pathname.endsWith("__data.json")) return;
		if (layers !== unreadCountsOnly) reloads.push(request.url());
	});

	const answer = await other.request.patch(
		`/v1/workspaces/${fixture().workspaceId}/issues/${issue.id}`,
		{ headers: { origin }, data: { expectedVersion: 1, priority: "urgent" } }
	);

	expect(answer.ok(), await answer.text()).toBe(true);
	await expect(page.locator('button[data-property="Priority"]').first()).toHaveAccessibleName(
		"Priority: Urgent"
	);

	await writeAs(other, "post", `/issues/${issue.id}/comments`, { body: "Seen on staging too" });
	await expect(page.locator("li[id^='comment-']").filter({ hasText: "Seen on staging too" })).toBeVisible();
	await expect(page.getByText(/priority/i).filter({ hasText: /urgent/i }).last()).toBeVisible();
	await page.waitForTimeout(1500);
	expect(reloads).toEqual([]);

	await context.close();
});

test("a change made to many issues at once reaches one that is open", async ({ page, browser }) => {
	const issue = await writeAs<Filed>(page, "post", "/issues", {
		teamId: fixture().teamId,
		title: `Watched among many ${Date.now()}`,
	});
	const context = await browser.newContext({ storageState: ordinaryStatePath, baseURL: origin });
	const other = await context.newPage();
	const live = page.waitForResponse((answer) => answer.url().includes("/events?") && answer.ok());

	await page.goto(at(`/issues/${issue.reference}`));
	await live;
	await writeAs(other, "post", "/issues/bulk", {
		issueIds: [issue.id],
		change: { priority: "urgent" },
	});
	await expect(page.locator('button[data-property="Priority"]').first()).toHaveAccessibleName(
		"Priority: Urgent"
	);

	await context.close();
});
