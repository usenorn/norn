import { expect, test, type Page } from "@playwright/test";
import { at } from "./fixture";
import { hold } from "./queues";

const creates = /\/v1\/workspaces\/[^/]+\/issues$/;

function dialog(page: Page) {
	return page.getByRole("dialog");
}

function title(page: Page) {
	return dialog(page).getByRole("textbox", { name: "Issue title" });
}

async function open(page: Page) {
	await page.keyboard.press("c");
	await expect(title(page)).toBeFocused();
}

async function answer(page: Page, status: number, body: object, times: number) {
	let answered = 0;
	const keys: string[] = [];

	await page.route(creates, async (route) => {
		if (route.request().method() !== "POST") return route.fallback();

		keys.push((route.request().postDataJSON() as { idempotencyKey: string }).idempotencyKey);

		if (answered++ >= times) return route.fallback();

		await route.fulfill({
			status,
			contentType: "application/problem+json",
			body: JSON.stringify({ status, ...body }),
		});
	});

	return keys;
}

test("what is typed survives a reload without closing the form", async ({ page }) => {
	const typed = `Autosaved ${Date.now()}`;

	await page.goto(at("/my-tasks"));
	await open(page);

	const kept = page.waitForResponse(
		(response) => response.request().method() === "PUT" && response.url().endsWith("/issue-drafts")
	);

	await title(page).fill(typed);
	expect((await kept).ok()).toBe(true);

	await page.reload();
	await open(page);
	await dialog(page).getByRole("button", { name: typed, exact: true }).click();
	await expect(title(page)).toHaveValue(typed);
});

test("a screen with no list of its own says the issue is being created", async ({ page }) => {
	const typed = `Announced ${Date.now()}`;

	await page.goto(at("/docs"));
	await open(page);

	const release = await hold(page, creates);

	await title(page).fill(typed);
	await page.keyboard.press("ControlOrMeta+Enter");

	await expect(dialog(page)).toBeHidden();
	await expect(page.getByText(`Creating “${typed}”`)).toBeVisible();

	release();

	await expect(page.getByText(/^Created [A-Z]+-\d+/)).toBeVisible();
	await expect(page.getByText(`Creating “${typed}”`)).toBeHidden();
});

test("a brief outage is retried with the same key and nobody notices", async ({ page }) => {
	const typed = `Retried ${Date.now()}`;

	await page.goto(at("/docs"));
	await open(page);

	const keys = await answer(page, 503, { title: "Unavailable" }, 1);

	await title(page).fill(typed);
	await page.keyboard.press("ControlOrMeta+Enter");

	await expect(page.getByText(/^Created [A-Z]+-\d+/)).toBeVisible();
	expect(keys).toHaveLength(2);
	expect(new Set(keys).size).toBe(1);
});

test("an outage that lasts gives the form back, and trying again cannot file it twice", async ({
	page,
}) => {
	const typed = `Outlasted ${Date.now()}`;

	await page.goto(at("/docs"));
	await open(page);

	const keys = await answer(page, 503, { title: "Unavailable" }, 3);

	await title(page).fill(typed);
	await page.keyboard.press("ControlOrMeta+Enter");

	const again = dialog(page).getByRole("button", { name: "Try again" });

	await expect(again).toBeVisible({ timeout: 10_000 });
	await expect(title(page)).toHaveValue(typed);
	await expect(dialog(page).getByRole("alert").filter({ hasText: "will not be created twice" })).toBeVisible();

	await again.click();
	await expect(page.getByText(/^Created [A-Z]+-\d+/)).toBeVisible();
	await expect(dialog(page)).toBeHidden();
	expect(keys).toHaveLength(4);
	expect(new Set(keys).size).toBe(1);
});

test("a refused issue comes back with the reason beside its field", async ({ page }) => {
	const typed = `Refused ${Date.now()}`;

	await page.goto(at("/docs"));
	await open(page);
	await answer(
		page,
		422,
		{ title: "Invalid", code: "validation_failed", errors: [{ field: "title", code: "too_long" }] },
		1
	);

	await title(page).fill(typed);
	await page.keyboard.press("ControlOrMeta+Enter");

	await expect(title(page)).toHaveValue(typed);
	await expect(title(page)).toHaveAttribute("aria-invalid", "true");
});

test("statuses are ready the moment the form opens", async ({ page }) => {
	const asked: string[] = [];

	page.on("request", (request) => {
		if (/\/teams\/[^/]+\/states/.test(request.url())) asked.push(request.url());
	});

	await page.goto(at("/docs"));
	await open(page);
	await dialog(page).getByRole("button", { name: "Status" }).click();
	await expect(page.getByRole("option").nth(2)).toBeVisible();
	expect(asked).toEqual([]);
});

test("a second issue can be written and filed while the first is still being created", async ({
	page,
}) => {
	const first = `Slow ${Date.now()}`;
	const second = `Written meanwhile ${Date.now()}`;

	await page.goto(at("/docs"));
	await open(page);

	const release = await hold(page, creates);

	await title(page).fill(first);
	await page.keyboard.press("ControlOrMeta+Enter");
	await expect(dialog(page)).toBeHidden();

	await open(page);
	await expect(title(page)).toBeEnabled();
	await title(page).fill(second);
	await expect(title(page)).toHaveValue(second);

	release();
	await expect(page.getByText(/^Created [A-Z]+-\d+/)).toBeVisible();
	await expect(title(page)).toHaveValue(second);
});

test("files on an unfinished issue are still there when it is resumed", async ({ page }) => {
	const typed = `With a file ${Date.now()}`;

	await page.goto(at("/docs"));
	await open(page);
	await title(page).fill(typed);

	const chooser = page.waitForEvent("filechooser");

	await dialog(page).getByRole("button", { name: /attach/i }).click();
	await (await chooser).setFiles({
		name: "plan.txt",
		mimeType: "text/plain",
		buffer: Buffer.from("the plan"),
	});
	await expect(dialog(page).getByText("plan.txt")).toBeVisible();
	await dialog(page).getByRole("button", { name: "Cancel" }).click();
	await expect(page.getByText("Kept in your drafts")).toBeVisible();

	await open(page);
	await dialog(page).getByRole("button", { name: typed, exact: true }).click();
	await expect(dialog(page).getByText("plan.txt")).toBeVisible();
});

test("typing a title does not ask for the team's templates again", async ({ page }) => {
	let asked = 0;

	page.on("request", (request) => {
		if (request.url().includes("/issue-templates")) asked += 1;
	});

	await page.goto(at("/docs"));
	await open(page);
	await title(page).pressSequentially("Refunds stall after checkout");
	await page.waitForTimeout(300);
	expect(asked).toBeLessThanOrEqual(1);
	await title(page).fill("");
});
