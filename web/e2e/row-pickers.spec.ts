import { expect, test } from "@playwright/test";
import { at, fixture } from "./fixture";

const popup = '[data-slot="popover-content"]';

test("one picker serves every row and hands the focus back to the row it opened from", async ({
	page,
}) => {
	const held = fixture();
	const [first, second] = held.issues;

	await page.goto(at(`/teams/${held.teamKey}/issues?layout=list&group=none&tab=all`));

	const priority = page.getByRole("button", { name: `Change priority on ${first.reference}`, exact: true });
	const status = page.getByRole("button", { name: `Change status on ${second.reference}`, exact: true });

	await expect(async () => {
		await priority.click();
		await expect(page.getByPlaceholder("Set priority…")).toBeFocused({ timeout: 1_000 });
	}).toPass();

	await expect(priority).toHaveAttribute("aria-expanded", "true");
	await page.keyboard.type("hi");

	await status.click();
	await expect(page.getByPlaceholder("Set status…")).toBeFocused();
	await expect(page.getByPlaceholder("Set status…")).toHaveValue("");
	await expect(page.locator(popup)).toHaveCount(1);
	await expect(priority).toHaveAttribute("aria-expanded", "false");
	await expect(status).toHaveAttribute("aria-expanded", "true");

	const row = await status.boundingBox();
	const panel = await page.locator(popup).boundingBox();

	expect(Math.abs((panel?.x ?? 0) - (row?.x ?? 0))).toBeLessThan(8);

	await page.keyboard.press("Escape");
	await expect(page.locator(popup)).toHaveCount(0);
	await expect(status).toBeFocused();
	await expect(status).toHaveAttribute("aria-expanded", "false");

	await page.keyboard.press("Enter");
	await expect(page.getByPlaceholder("Set status…")).toBeFocused();
	await status.click();
	await expect(page.locator(popup)).toHaveCount(0);
});
