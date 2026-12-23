import { expect, test } from "@playwright/test";
import { at, fixture } from "./fixture";

test("coming back from an issue lands on the list it was opened from", async ({ page }) => {
	const held = fixture();

	await page.goto(at(`/teams/${held.teamKey}/issues`));

	await page.getByRole("button", { name: "Filter" }).click();
	await page.getByRole("option", { name: "Assignee" }).click();
	await page.getByRole("option", { name: held.displayName }).click();

	const chip = page.getByText(`Assignee: ${held.displayName}`);

	await expect(chip).toBeVisible();

	const rows = page.locator('[role="listitem"][data-issue]');
	const narrowed = await rows.count();
	const filtered = new URL(page.url());

	expect(narrowed).toBeGreaterThan(0);

	await rows.first().getByRole("link").first().click();

	await expect(page.getByRole("link", { name: "Back to the list" })).toBeVisible();

	await page.getByRole("link", { name: "Back to the list" }).click();
	await expect(page).toHaveURL((url) => url.pathname === filtered.pathname);

	await expect(chip).toBeVisible();

	const back = new URL(page.url());

	expect(back.pathname).toBe(filtered.pathname);
	expect(back.searchParams.get("assignee")).toBe(filtered.searchParams.get("assignee"));

	await expect(rows).toHaveCount(narrowed);
});

test("an issue opened on its own still offers a way back to the list", async ({ page }) => {
	const held = fixture();

	await page.goto(at(`/issues/${held.issues[0].reference}`));

	await page.getByRole("link", { name: "Back to the list" }).click();

	await expect(page).toHaveURL(new RegExp(`/${held.slug}/issues$`));
});

for (const layout of ["list", "board"]) {
	test(`an issue opens beside the ${layout} and keeps a draft through expansion`, async ({ page }) => {
		await page.goto(at(`/teams/${fixture().teamKey}/issues?layout=${layout}`));
		const issue = page.locator("[data-row-anchor]").first();

		await issue.click();
		await expect(page.getByRole("button", { name: "Expand issue" })).toBeVisible();
		await expect(issue).toBeVisible();

		await page.locator('button[title="Click to rename"]').first().click();
		const title = page.locator("#issue-edit-form input").first();
		const draft = "Keep this title while switching layouts";

		await title.fill(draft);
		await page.getByRole("button", { name: "Expand issue" }).click();
		await expect(title).toHaveValue(draft);
		await expect(issue).toBeHidden();

		await page.getByRole("button", { name: "Collapse to Dock" }).click();
		await expect(title).toHaveValue(draft);
		await expect(issue).toBeVisible();

		await page.keyboard.press("Escape");
		await page.keyboard.press("Escape");
		await expect(page).toHaveURL((url) =>
			url.pathname === at(`/teams/${fixture().teamKey}/issues`) && url.searchParams.get("layout") === layout
		);
		await expect(issue).toBeFocused();
	});
}

test("preview and Dock enter from the right and settle immediately with reduced motion", async ({ page }) => {
	await page.goto(at("/issues?layout=list"));
	await page.addStyleTag({ content: ".issue-detail { animation-play-state: paused }" });
	const issue = page.locator("[data-row-anchor]").first();
	const panel = page.locator(".issue-detail");

	for (const key of ["Space", "Enter"]) {
		await page.emulateMedia({ reducedMotion: "no-preference" });
		await issue.press(key);
		await expect(panel).toBeVisible();
		const start = await panel.boundingBox();

		await page.emulateMedia({ reducedMotion: "reduce" });
		await expect(panel).toHaveCSS("animation-name", "none");
		const end = await panel.boundingBox();
		expect(start!.x).toBeGreaterThan(end!.x);
		expect(start!.y).toBeCloseTo(end!.y, 1);
		expect(start!.width).toBeCloseTo(end!.width, 1);
		expect(start!.height).toBeCloseTo(end!.height, 1);

		await page.keyboard.press("Escape");
		await expect(panel).toBeHidden();
	}
});

test("Space previews the focused task with its description and Enter opens it beside My tasks", async ({ page }) => {
	await page.goto(at("/my-tasks"));
	const task = page.locator("[data-row-anchor]").first();
	const preview = page.getByRole("complementary", { name: "Issue preview" });

	await task.focus();
	const described = page.waitForResponse(
		(answer) => /\/v1\/workspaces\/[^/]+\/issues\/[^/]+$/.test(new URL(answer.url()).pathname) && answer.ok()
	);

	await task.press("Space");
	await expect(preview).toBeVisible();
	await described;
	await expect(preview.getByRole("status")).toHaveCount(0);
	await expect(preview.getByRole("alert")).toHaveCount(0);
	await page.keyboard.press("Escape");
	await expect(preview).toBeHidden();
	await task.press("Enter");
	await expect(page.getByRole("button", { name: "Expand issue" })).toBeVisible();
	await expect(page.getByRole("heading", { name: "My tasks" })).toBeVisible();
	await page.keyboard.press("Shift+Enter");
	await expect(page.getByRole("button", { name: "Collapse to Dock" })).toBeVisible();
	await page.keyboard.press("Escape");
	await page.keyboard.press("Escape");
	await expect(page).toHaveURL((url) => url.pathname === at("/my-tasks"));
	await expect(task).toBeFocused();
});
