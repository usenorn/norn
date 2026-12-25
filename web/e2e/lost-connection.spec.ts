import { expect, test } from "@playwright/test";
import { at } from "./fixture";

test("a setting changed without a connection keeps its page and says so", async ({
	page,
	context,
}) => {
	await page.goto(at("/settings/teams/BIL/triage"));

	const control = page.getByRole("button", { name: "Hold incoming issues for review" });

	await expect(control).toBeEnabled();
	await page.waitForLoadState("networkidle");
	await context.setOffline(true);
	await control.click();
	await expect(page.getByText("We could not tell whether that went through").first()).toBeVisible();
	await page.waitForTimeout(1500);
	await expect(control).toBeVisible();
	await expect(page).toHaveURL(new RegExp(`${at("/settings/teams/BIL/triage")}$`));

	await context.setOffline(false);

	const caughtUp = page.waitForResponse((answer) => answer.url().includes("__data.json"));

	await caughtUp;
	await expect(control).toBeVisible();
});
