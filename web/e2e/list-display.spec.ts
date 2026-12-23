import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";

function reads(page: Page): string[] {
	const seen: string[] = [];

	page.on("request", (request) => {
		const url = new URL(request.url());

		if (/\/(issues|my-tasks)\/__data\.json$/.test(url.pathname)) seen.push(url.pathname + url.search);
	});

	return seen;
}

test("switching layout and row properties never waits on the server, and is remembered", async ({
	page,
}) => {
	const list = at(`/teams/${fixture().teamKey}/issues`);

	await page.goto(`${list}?layout=list&group=state`);
	await page.waitForLoadState("networkidle");

	const asked = reads(page);

	await page.getByRole("link", { name: "Board view" }).click();
	await expect(page.getByRole("link", { name: "Board view" })).toHaveAttribute(
		"aria-current",
		"true"
	);
	await expect(page).toHaveURL(/layout=board/);

	await page.getByRole("button", { name: /Grouped by status/ }).click();

	const empty = page.getByRole("switch", { name: "Show empty groups" });
	const before = await page.locator("[data-drop-key]").count();

	await empty.click();
	await expect(empty).toBeChecked();
	await expect.poll(() => page.locator("[data-drop-key]").count()).toBeGreaterThan(before);
	expect(asked).toEqual([]);

	await page.goto(list);
	await expect(page.getByRole("link", { name: "Board view" })).toHaveAttribute(
		"aria-current",
		"true"
	);
	await expect.poll(() => page.locator("[data-drop-key]").count()).toBeGreaterThan(before);
});

test("a tab reads as chosen while its issues are still on the way", async ({ page }) => {
	await page.goto(at(`/teams/${fixture().teamKey}/issues?tab=active`));
	await page.waitForLoadState("networkidle");
	await page.route("**/__data.json*", async (route) => {
		await new Promise((settle) => setTimeout(settle, 1500));
		await route.continue();
	});

	const all = page.getByRole("tab", { name: /All issues/ });

	await all.click();
	await expect(all).toHaveAttribute("aria-selected", "true", { timeout: 900 });
	await expect(page.locator('[aria-busy="true"].motion-stale')).toBeVisible({ timeout: 900 });
	await expect(page.locator('[aria-busy="true"].motion-stale')).toHaveCount(0);
});

test("my tasks regroups in place, moves a task by key and puts it back", async ({ page }) => {
	await page.goto(at("/my-tasks?group=due"));
	await page.waitForLoadState("networkidle");

	const asked = reads(page);

	await page.getByRole("button", { name: /Grouped by due date/ }).click();
	await page.getByRole("link", { name: "Priority", exact: true }).first().click();
	await expect(page.getByRole("button", { name: /Grouped by priority/ })).toBeVisible();
	expect(asked).toEqual([]);
	await page.keyboard.press("Escape");

	const row = page.locator('[data-row-anchor][data-cursor="true"]');
	const reference = (await row.innerText()).match(/[A-Z]+-\d+/)?.[0] ?? "";
	const mine = page.locator("[data-row-anchor]").filter({ hasText: reference });
	const status = mine.getByRole("img").first();
	const before = await status.getAttribute("aria-label");
	const sent: string[] = [];

	page.on("request", (request) => {
		if (request.method() === "PATCH") sent.push(request.postDataJSON().stateId);
	});

	await expect(async () => {
		await page.keyboard.press(before === "In progress" ? "2" : "3");
		await expect(page.getByRole("button", { name: "Undo" })).toBeVisible({ timeout: 1_000 });
	}).toPass();

	await page.getByRole("button", { name: "Undo" }).click();
	await expect(page.getByText(`Put ${reference} back`)).toBeVisible();
	expect(sent).toHaveLength(2);
	expect(sent[0]).not.toBe(sent[1]);
	await expect(status).toHaveAttribute("aria-label", before ?? "");
});
