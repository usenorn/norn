import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { filedByAnother, hold, refuse, type Filed } from "./queues";

const stamp = Date.now().toString().slice(-6);
const titles = ["Alpha", "Bravo", "Charlie", "Delta", "Echo"].map((word) => `${word} arrival ${stamp}`);

let filed: Filed[] = [];

test.describe.configure({ mode: "serial" });

test.beforeAll(async ({ browser }) => {
	test.setTimeout(120_000);

	filed = (await filedByAnother(browser, "INB", titles, { triaged: false, assigned: true })).issues;
});

function row(page: Page, title: string) {
	return page.getByRole("main").getByRole("listitem").filter({ hasText: title });
}

function inboxCount(page: Page) {
	return page.getByRole("complementary").getByRole("link", { name: /^Inbox/ });
}

async function unreadOf(page: Page): Promise<number> {
	const answer = await page.request.get(
		`/v1/workspaces/${fixture().workspaceId}/notifications/unread-count`
	);

	return ((await answer.json()) as { unread: number }).unread;
}

async function act(page: Page, title: string, item: string | RegExp) {
	await row(page, title).getByRole("button", { name: `Actions for ${title}` }).click();
	await page.getByRole("menuitem", { name: item }).click();
}

test("marking one read removes it and lowers the sidebar count before the server answers", async ({
	page,
}) => {
	test.setTimeout(120_000);

	await page.goto(at("/inbox"));

	await expect(async () => {
		await page.reload();
		for (const title of titles) await expect(row(page, title)).toBeVisible({ timeout: 1000 });
	}).toPass({ timeout: 100_000, intervals: [3000] });

	const before = await unreadOf(page);
	const release = await hold(page, /\/read$/);

	await act(page, titles[0], "Mark read");

	await expect(row(page, titles[0])).toBeHidden();
	await expect(inboxCount(page)).toContainText(String(before - 1));
	await expect(row(page, titles[1]).getByRole("button", { name: /^Actions/ })).toBeEnabled();

	release();

	await expect.poll(() => unreadOf(page)).toBe(before - 1);
	await expect(row(page, titles[0])).toBeHidden();
});

test("a refused change returns the thread and says so on its row", async ({ page }) => {
	await page.goto(at("/inbox"));
	await refuse(page, /\/read$/);

	await act(page, titles[1], "Mark read");

	await expect(row(page, titles[1]).getByRole("alert")).toBeVisible();
	await expect(row(page, titles[2]).getByRole("alert")).toHaveCount(0);
});

test("a snoozed thread leaves at once and undo brings it back", async ({ page }) => {
	await page.goto(at("/inbox"));

	await act(page, titles[1], /^Until tomorrow/);
	await expect(row(page, titles[1])).toBeHidden();

	await page.getByRole("button", { name: "Undo" }).click();
	await expect(row(page, titles[1])).toBeVisible();

	await page.waitForLoadState("networkidle").catch(() => undefined);
	await page.reload();
	await expect(row(page, titles[1])).toBeVisible();
});

test("opening a thread reads it", async ({ page }) => {
	await page.goto(at("/inbox"));

	const before = await unreadOf(page);

	await row(page, titles[2]).getByRole("link").click();
	await expect(page).toHaveURL(new RegExp(`/issues/${filed[2].reference}$`));
	await expect.poll(() => unreadOf(page)).toBe(before - 1);
	await expect(inboxCount(page)).toContainText(String(before - 1));

	await page.goto(at("/inbox"));
	await expect(row(page, titles[1])).toBeVisible();
	await expect(row(page, titles[2])).toHaveCount(0);
});

test("clearing everything empties the list before the server answers", async ({ page }) => {
	await page.goto(at("/inbox"));
	await expect(row(page, titles[3])).toBeVisible();

	const release = await hold(page, /\/notifications\/read$/);

	await page.getByRole("button", { name: "Mark all read" }).click();
	await expect(page.getByText("You’re caught up")).toBeVisible();

	release();

	await expect.poll(() => unreadOf(page)).toBe(0);
	await expect(page.getByText("You’re caught up")).toBeVisible();
});
