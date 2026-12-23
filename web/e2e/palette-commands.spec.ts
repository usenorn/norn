import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold } from "./queues";

const bulk = /\/v1\/workspaces\/[^/]+\/issues\/bulk$/;
const search = /\/v1\/workspaces\/[^/]+\/search\?/;

function palette(page: Page) {
	return page.getByRole("dialog");
}

function input(page: Page) {
	return palette(page).getByRole("combobox");
}

async function openPalette(page: Page) {
	await expect(async () => {
		await page.keyboard.press("ControlOrMeta+k");
		await expect(input(page)).toBeVisible({ timeout: 1_000 });
	}).toPass();
}

async function pickStatus(page: Page) {
	await openPalette(page);
	await input(page).fill(">status");
	await palette(page).getByRole("option", { name: /^Change status of/ }).click();

	const option = palette(page).getByRole("option").last();
	const name = ((await option.textContent()) ?? "").trim();

	await option.click();

	return name;
}

test("a command closes the palette at once and says when it is done", async ({ page }) => {
	await page.goto(at(`/issues/${fixture().issues[1].reference}`));

	const release = await hold(page, bulk);
	await pickStatus(page);

	await expect(palette(page)).toBeHidden();

	release();

	await expect(page.getByText(`Moved ${fixture().issues[1].reference} to`)).toBeVisible();
});

test("a refused command says so, and trying again sends it once more", async ({ page }) => {
	const { reference } = fixture().issues[1];
	let sent = 0;

	await page.route(bulk, async (route) => {
		sent += 1;

		if (sent > 1) return route.fallback();

		await route.fulfill({
			status: 403,
			contentType: "application/problem+json",
			body: JSON.stringify({ status: 403, title: "Forbidden" }),
		});
	});

	await page.goto(at(`/issues/${reference}`));
	await pickStatus(page);

	const notices = page.getByRole("region", { name: /Notifications/ });

	await expect(notices.getByText(`Couldn’t change the status of ${reference}`)).toBeVisible();
	await notices.getByRole("button", { name: "Try again" }).click();
	await expect(page.getByText(`Moved ${reference} to`)).toBeVisible();
	expect(sent).toBe(2);
});

test("an answer to an older search never shows under what is typed now", async ({ page }) => {
	const { reference, title } = fixture().issues[0];

	await page.goto(at("/my-tasks"));
	await openPalette(page);

	const release = await hold(page, search, { reads: true });

	const asked = page.waitForRequest(search);

	await input(page).fill(reference);
	await asked;
	await input(page).fill("zzzz-nothing-here");
	release();

	await expect(palette(page).getByText("Nothing matches “zzzz-nothing-here”")).toBeVisible();
	await expect(palette(page).getByRole("option", { name: title })).toHaveCount(0);
});

test("a search that fails can be asked again from the palette", async ({ page }) => {
	const { reference } = fixture().issues[0];
	let asked = 0;

	await page.route(search, async (route) => {
		asked += 1;

		if (asked > 1) return route.fallback();

		await route.fulfill({ status: 503, body: "{}" });
	});

	await page.goto(at("/my-tasks"));
	await openPalette(page);
	await input(page).fill(reference);

	await palette(page).getByRole("button", { name: "Try again" }).click();
	await expect(palette(page).getByRole("option", { name: new RegExp(`${reference}(?!\\d)`) }).first()).toBeVisible();
});

test("the search page keeps what is typed while an earlier search is still loading", async ({ page }) => {
	await page.goto(at("/search"));
	await page.waitForLoadState("networkidle");

	const release = await hold(page, /\/search\/__data\.json/, { reads: true });
	const box = page.getByRole("searchbox", { name: "Search this workspace" });

	const asked = page.waitForRequest(/\/search\/__data\.json/);

	await box.fill("first");
	await expect(page.getByRole("progressbar", { name: "Searching" })).toBeVisible();
	await asked;
	await box.fill("first then more");
	release();

	await expect(page).toHaveURL(/q=first(%20|\+)then(%20|\+)more/);
	await expect(box).toHaveValue("first then more");
	await expect(page.getByRole("progressbar", { name: "Searching" })).toBeHidden();
});

test("pressing g lists where it can go", async ({ page }) => {
	await page.goto(at("/search"));
	await page.waitForLoadState("networkidle");
	await page.locator("h1").click();
	await page.keyboard.press("g");
	await expect(page.locator("span:has(> kbd)").filter({ hasText: "My tasks" })).toBeVisible();
	await page.keyboard.press("m");
	await expect(page).toHaveURL(/\/my-tasks/);
});

test("the workspace address opens my tasks", async ({ page }) => {
	await page.goto(at(""));
	await expect(page).toHaveURL(/\/my-tasks$/);
});
