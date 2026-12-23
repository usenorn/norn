import { expect, test } from "@playwright/test";
import { at } from "./fixture";
import { refuse } from "./queues";

test.describe.configure({ mode: "serial" });

test("a saved preference stays without fetching the page again", async ({ page }) => {
	await page.goto(at("/settings/notifications?section=inbox"));

	const choice = page.getByRole("main").getByRole("switch").first();
	const before = await choice.getAttribute("aria-checked");
	const reads: string[] = [];

	await choice.click();
	await expect(choice).not.toHaveAttribute("aria-checked", before ?? "");
	page.on("request", (request) => {
		if (request.url().includes("__data.json")) reads.push(request.url());
	});
	await page.getByRole("button", { name: "Save changes" }).click();
	await expect(page.getByText("Your notification settings are saved.")).toBeVisible();
	await expect(page.getByRole("button", { name: "Save changes" })).toBeHidden();
	await expect(choice).not.toHaveAttribute("aria-checked", before ?? "");
	expect(reads).toEqual([]);

	await page.reload();
	await expect(choice).not.toHaveAttribute("aria-checked", before ?? "");
});

test("a refused save keeps the choice and says so in the save bar", async ({ page }) => {
	await refuse(page, /\/notification-settings$/, 400);
	await page.goto(at("/settings/notifications?section=inbox"));

	const choice = page.getByRole("main").getByRole("switch").first();
	const before = await choice.getAttribute("aria-checked");

	await choice.click();
	await page.getByRole("button", { name: "Save changes" }).click();
	await expect(page.getByRole("alert")).toHaveText(/^Couldn’t save\./);
	await expect(choice).not.toHaveAttribute("aria-checked", before ?? "");

	await page.getByRole("button", { name: "Discard" }).click();
	await expect(choice).toHaveAttribute("aria-checked", before ?? "");
	await expect(page.getByRole("alert")).toHaveCount(0);
});
