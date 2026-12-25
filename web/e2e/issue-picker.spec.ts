import { expect, test } from "@playwright/test";
import { at } from "./fixture";
import { freshKey, writeAs, type Filed } from "./queues";

test("a relation is searched for on the server and never offered twice", async ({ page }) => {
	const stamp = Date.now();
	const team = await writeAs<{ id: string }>(page, "post", "/teams", {
		key: freshKey("P"),
		name: "Pickers",
	});
	const issue = await writeAs<Filed>(page, "post", "/issues", {
		teamId: team.id,
		title: `Picker subject ${stamp}`,
	});
	const other = await writeAs<Filed>(page, "post", "/issues", {
		teamId: team.id,
		title: `Picker counterpart ${stamp}`,
	});
	const asked: string[] = [];

	page.on("request", (request) => {
		if (request.url().includes("/issues/query")) asked.push(request.url());
	});

	await page.goto(at(`/issues/${issue.reference}`));

	const parent = page.locator('[data-property="Parent"]');

	await expect(parent).toBeVisible();
	expect(asked).toEqual([]);

	await parent.click();
	await page.getByPlaceholder("Search issues…").fill(other.reference);
	await page.getByRole("option", { name: other.title }).click();
	await expect(parent).toContainText(other.reference);

	await parent.click();
	await page.getByRole("option", { name: "No parent" }).click();
	await expect(parent).toContainText("No parent");

	await page.getByRole("button", { name: /relation|link an issue/i }).first().click();
	await page.getByRole("button", { name: "Choose an issue" }).click();
	await page.getByPlaceholder("Search issues to link…").fill(`counterpart ${stamp}`);
	await page.getByRole("option", { name: other.title }).click();
	await expect(page.getByRole("button", { name: `Unlink ${other.reference}` })).toBeVisible();

	await page.getByRole("button", { name: "Choose an issue" }).click();
	await page.getByPlaceholder("Search issues to link…").fill(`counterpart ${stamp}`);
	await expect(page.getByText("No issue matches that.")).toBeVisible();
});
