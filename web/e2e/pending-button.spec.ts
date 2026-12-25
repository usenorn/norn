import { expect, test } from "@playwright/test";

test.use({ storageState: { cookies: [], origins: [] } });

test("a button keeps the keyboard and answers once while its work is under way", async ({ page }) => {
	let sent = 0;

	await page.route("**/sign-in**", async (route) => {
		if (route.request().method() !== "POST") return route.continue();

		sent += 1;
		await new Promise((settle) => setTimeout(settle, 800));
		await route.continue();
	});
	await page.goto("/sign-in");
	await page.waitForLoadState("networkidle");
	await page.getByLabel(/email/i).fill("nobody@example.test");

	const go = page.getByRole("button", { name: /continue|sign in/i }).first();

	await go.focus();
	await page.keyboard.press("Enter");
	await expect(page.locator("button[aria-busy=true]")).toBeFocused();
	await page.keyboard.press("Enter");
	await page.waitForTimeout(1000);
	expect(sent).toBe(1);
});
