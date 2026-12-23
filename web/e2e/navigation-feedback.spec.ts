import { expect, test } from "@playwright/test";
import { at } from "./fixture";

test("a clicked destination answers before its page has loaded", async ({ page }) => {
	let release = () => {};
	const held = new Promise<void>((settle) => (release = settle));

	await page.route("**/inbox/__data.json*", async (route) => {
		await held;
		await route.continue();
	});

	await page.goto(at("/my-tasks"));

	const inbox = page.getByRole("complementary").getByRole("link", { name: /^Inbox/ });
	const progress = page.getByRole("progressbar", { name: "Loading page" });

	await expect(progress).toHaveCount(0);
	await inbox.click();

	await expect(inbox).toHaveAttribute("aria-busy", "true");
	await expect(progress).toBeVisible();
	expect(new URL(page.url()).pathname).toBe(at("/my-tasks"));

	release();

	await expect(page).toHaveURL(new RegExp(`${at("/inbox")}$`));
	await expect(inbox).toHaveAttribute("aria-current", "page");
	await expect(inbox).not.toHaveAttribute("aria-busy");
	await expect(progress).toHaveCount(0);
});
