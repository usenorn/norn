import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { filedByAnother, freshKey, writeAs } from "./queues";

async function slowly(page: Page) {
	await page.route("**/_app/immutable/nodes/*.js", async (route) => {
		await new Promise((wake) => setTimeout(wake, 600));
		await route.continue();
	});
}

test("keys pressed while the list is still hydrating still select", async ({ page }) => {
	const held = fixture();

	await slowly(page);

	await page.goto(at(`/teams/${held.teamKey}/issues`), { waitUntil: "commit" });

	await expect(page.locator("[data-issue]").first()).toBeVisible();

	await page.keyboard.press("j");
	await page.keyboard.press("x");

	await expect(page.getByText("1 selected")).toBeVisible();
});

test("asking for a new issue before the page is ready still opens the form", async ({ page }) => {
	await slowly(page);

	await page.goto(at("/docs"), { waitUntil: "commit" });
	await expect(page.getByRole("complementary", { name: "Workspace sidebar" })).toBeVisible();
	await page.keyboard.press("c");

	await expect(page.getByRole("dialog").getByRole("textbox", { name: "Issue title" })).toBeFocused();
});

test("a name typed before the page is ready is still searched for", async ({ page }) => {
	await slowly(page);

	await page.goto(at("/settings/members"), { waitUntil: "commit" });
	await page.getByRole("searchbox").first().fill("nobodyatallhere");
	await expect(page).toHaveURL(/nobodyatallhere/);

	await page.goto(at("/projects/billing"), { waitUntil: "commit" });
	await page.getByRole("search").getByRole("searchbox").fill("nobodyatallhere");
	await expect(page.getByText(/^Nobody in .+ matches that/)).toBeVisible();
});

test("a decision key pressed before triage is ready still opens that decision", async ({
	page,
	browser,
}) => {
	const title = `Early ${Date.now()}`;

	const { issues } = await filedByAnother(browser, freshKey("E"), [title], { triaged: true, assigned: false });
	await slowly(page);
	await page.goto(at("/triage"), { waitUntil: "commit" });
	await expect(page.getByRole("main").getByRole("button", { name: /^Duplicate/ })).toBeVisible();
	await page.keyboard.press("m");

	await expect(page.getByRole("button", { name: "Search issues…" })).toBeVisible();
	await writeAs(page, "post", `/triage/${issues[0].id}/decline`, { reason: "out_of_scope" });
});

test("a property key pressed before the issue is ready still opens its picker", async ({ page }) => {
	await slowly(page);
	await page.goto(at(`/issues/${fixture().issues[0].reference}`), { waitUntil: "commit" });
	await expect(page.locator("[data-early-keys~='p']")).toBeVisible();
	await page.keyboard.press("p");

	await expect(page.getByRole("option", { name: /Urgent/ })).toBeVisible();
});

test("words typed while the editor takes over stay in the comment", async ({ page }) => {
	const typed = "Checked the ledger and nothing else moved";

	await page.addInitScript(() => {
		const ask = window.requestAnimationFrame.bind(window);

		window.requestAnimationFrame = (run) => ask(() => setTimeout(() => run(performance.now()), 300));
	});
	await page.route("**/_app/immutable/**/*.js", async (route) => {
		await new Promise((wake) => setTimeout(wake, 150));
		await route.continue();
	});
	await page.goto(at(`/issues/${fixture().issues[4].reference}`), { waitUntil: "commit" });

	const composer = page.getByRole("textbox", { name: "Write a comment" });

	await composer.click();
	await page.keyboard.type(typed, { delay: 40 });

	await expect(page.getByRole("dialog")).toHaveCount(0);
	await expect(composer).toHaveAttribute("contenteditable", "true");
	await expect(composer).toHaveText(typed);
});
