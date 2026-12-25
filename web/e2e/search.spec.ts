import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, raised } from "./queues";

function numberOf(reference: string): string {
	return reference.split("-")[1];
}

function foundIssue(page: Page, reference: string) {
	return page.locator(`[role="option"][data-group="Issues"][href$="/issues/${reference}"]`);
}

test("a bare issue number finds that issue and opens it", async ({ page }) => {
	const { reference } = await raised(page, `Numbered ${Date.now()}`);

	await page.goto(at("/my-tasks"));
	await page.getByRole("button", { name: /Search/ }).first().click();

	await page.getByRole("combobox").fill(numberOf(reference));

	const found = foundIssue(page, reference);

	await expect(found).toBeVisible();

	await found.click();

	await expect(page).toHaveURL(new RegExp(`/issues/${reference}$`));
});

test("the number with its team key in front finds the same issue", async ({ page }) => {
	const reference = fixture().issues[0].reference;
	const [key, number] = reference.split("-");

	await page.goto(at("/my-tasks"));
	await page.getByRole("button", { name: /Search/ }).first().click();

	await page.getByRole("combobox").fill(`${key.toLowerCase()}${number}`);

	await expect(foundIssue(page, reference)).toBeVisible();
});

test("opening a result while still typing goes to the result", async ({ page }) => {
	const reference = fixture().issues[0].reference;

	await page.goto(at(`/search?q=${reference}`));
	await page.waitForLoadState("networkidle");

	const result = page.locator(`a[href$="/issues/${reference}"]`).first();

	await expect(result).toBeVisible();

	const release = await hold(page, /\/issues\/.*__data\.json/, { reads: true });

	await page.getByRole("searchbox").or(page.getByRole("textbox")).first().pressSequentially(" x");
	await result.click();
	await page.waitForTimeout(700);
	release();

	await expect(page).toHaveURL(new RegExp(`/issues/${reference}$`));
});
