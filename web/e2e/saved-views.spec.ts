import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;

async function saveView(page: Page, name: string) {
	const answer = await page.request.post(`/v1/workspaces/${fixture().workspaceId}/saved-views`, {
		headers: { origin, referer: `${origin}/` },
		data: { name, sharing: "personal" },
	});

	expect(answer.ok(), await answer.text()).toBe(true);
}

async function choose(page: Page, view: string, action: string) {
	await page.getByRole("button", { name: `Actions for ${view}`, exact: true }).click();
	await page.getByRole("menuitem", { name: action }).click();
}

test("saved views reorder, rename and leave at once, and come back when refused", async ({ page }) => {
	const mark = Date.now();
	const [first, second] = [`Alpha ${mark}`, `Beta ${mark}`];

	await saveView(page, first);
	await saveView(page, second);
	await page.goto(at("/views"));
	await page.waitForLoadState("networkidle");

	const main = page.getByRole("main");
	const names = () => main.getByRole("listitem").getByRole("link").allInnerTexts();
	const order = async () => {
		const held = await names();

		return held.indexOf(second) - held.indexOf(first);
	};

	expect(await order()).toBe(1);

	await page.route("**/saved-views/order", async (route) => {
		await new Promise((settle) => setTimeout(settle, 800));
		await route.continue();
	});
	await choose(page, second, "Move up");
	await expect.poll(order, { timeout: 500 }).toBe(-1);
	await page.unrouteAll({ behavior: "wait" });

	await choose(page, first, "Edit");
	await page.getByRole("textbox", { name: "Name", exact: true }).fill(`${first} renamed`);
	await page.getByRole("button", { name: "Save changes" }).click();
	await expect(main.getByRole("link", { name: `${first} renamed` })).toBeVisible();
	await expect(page.getByRole("button", { name: "Save changes" })).toHaveCount(0);

	await page.route("**/saved-views/*", (route) =>
		route.fulfill({
			status: 403,
			contentType: "application/problem+json",
			body: JSON.stringify({ title: "Forbidden", status: 403 }),
		})
	);
	await choose(page, second, "Remove");
	await page.getByRole("button", { name: "Remove view" }).click();
	await expect(
		main.getByRole("listitem").filter({ hasText: second }).getByText("Couldn’t update the saved view")
	).toBeVisible();
	await expect(main.getByRole("link", { name: second })).toBeVisible();

	await page.unrouteAll({ behavior: "wait" });
	await choose(page, second, "Remove");
	const removed = page.waitForResponse((answer) => answer.request().method() === "DELETE");

	await page.getByRole("button", { name: "Remove view" }).click();
	await expect(main.getByRole("link", { name: second })).toHaveCount(0);
	expect((await removed).ok()).toBe(true);

	await page.reload();
	await expect(main.getByRole("link", { name: `${first} renamed` })).toBeVisible();
	await expect(main.getByRole("link", { name: second })).toHaveCount(0);
});

test("a view being renamed keeps its words when the list is read again", async ({ page }) => {
	const name = `Renaming ${Date.now()}`;

	await saveView(page, name);
	await saveView(page, `Beside ${name}`);
	await page.goto(at("/views"));
	await page.waitForLoadState("networkidle");
	await choose(page, name, "Edit");

	const field = page.getByRole("textbox", { name: "Name", exact: true });

	await expect(field).toHaveValue(name);
	await field.fill("Half a name");

	const read = page.waitForResponse((answer) => answer.url().includes("__data.json"));

	await choose(page, `Beside ${name}`, "Move up");
	await read;
	await page.waitForLoadState("networkidle");
	await expect(field).toHaveValue("Half a name");
});

test("the list beside an opened issue is there before the server sends it again", async ({ page }) => {
	await page.goto(at(`/teams/${fixture().teamKey}/issues?layout=list`));

	const rows = page.locator(".issue-workspace [data-issue]");
	const row = rows.first();

	await expect(row).toBeVisible();

	const count = await rows.count();

	await page.waitForLoadState("networkidle");
	await row.locator("[data-row-anchor]").or(row).first().click();
	await expect(page.locator(".issue-detail")).toBeVisible();
	await expect(page.locator(".issue-queue [data-issue]")).toHaveCount(count);
	await expect(page.locator(".issue-queue").getByLabel("Loading the list")).toHaveCount(0);
});
