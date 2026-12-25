import { expect, test } from "@playwright/test";
import { at, fixture } from "./fixture";

test("keys pressed while the list is still hydrating still select", async ({ page }) => {
	const held = fixture();

	await page.route("**/_app/immutable/nodes/*.js", async (route) => {
		await new Promise((wake) => setTimeout(wake, 600));
		await route.continue();
	});

	await page.goto(at(`/teams/${held.teamKey}/issues`), { waitUntil: "commit" });

	await expect(page.locator("[data-issue]").first()).toBeVisible();

	await page.keyboard.press("j");
	await page.keyboard.press("x");

	await expect(page.getByText("1 selected")).toBeVisible();
});

test("asking for a new issue before the page is ready still opens the form", async ({ page }) => {
	await page.route("**/_app/immutable/nodes/*.js", async (route) => {
		await new Promise((wake) => setTimeout(wake, 600));
		await route.continue();
	});

	await page.goto(at("/docs"), { waitUntil: "commit" });
	await expect(page.getByRole("complementary", { name: "Workspace sidebar" })).toBeVisible();
	await page.keyboard.press("c");

	await expect(page.getByRole("dialog").getByRole("textbox", { name: "Issue title" })).toBeFocused();
});

test("a name typed before the page is ready is still searched for", async ({ page }) => {
	await page.route("**/_app/immutable/nodes/*.js", async (route) => {
		await new Promise((wake) => setTimeout(wake, 600));
		await route.continue();
	});

	await page.goto(at("/settings/members"), { waitUntil: "commit" });
	await page.getByRole("searchbox").first().fill("nobodyatallhere");
	await expect(page).toHaveURL(/nobodyatallhere/);

	await page.goto(at("/projects/billing"), { waitUntil: "commit" });
	await page.getByRole("search").getByRole("searchbox").fill("nobodyatallhere");
	await expect(page.getByText(/^Nobody in .+ matches that/)).toBeVisible();
});
