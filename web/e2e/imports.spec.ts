import { expect, test, type Page } from "@playwright/test";
import { at } from "./fixture";
import { freshKey, hold, refuse, writeAs } from "./queues";

test.describe.configure({ mode: "serial" });

const button = (page: Page, name: string | RegExp) =>
	page.getByRole("button", { name, exact: typeof name === "string" });

const rows = (count: number, tag: string) =>
	[
		"Title,Status,Labels",
		...Array.from({ length: count }, (_, row) => `${tag} row ${row},Todo,${tag}-label-${row}`),
	].join("\n");

const file = (name: string, text: string) => ({
	name,
	mimeType: "text/csv",
	buffer: Buffer.from(text),
});

async function started(page: Page, label: string) {
	await page.goto(at("/settings/imports"));

	const source = page.getByLabel("Where the backlog is coming from");

	if (!(await source.isVisible())) await page.locator("summary", { hasText: "Start an import" }).click();
	await source.click();
	await page.getByRole("option", { name: "CSV file" }).click();
	await page.getByLabel("Name this run").fill(label);
	await page.locator("form").getByRole("button", { name: "Start an import" }).click();
	await expect(page).toHaveURL(/settings\/imports\/[0-9a-f-]{36}/);
	await expect(page.getByRole("heading", { name: label })).toBeVisible();
}

test("a backlog comes across from a file and is taken back, each step answering in place", async ({
	page,
}) => {
	const tag = `imp${Date.now().toString(36)}`;

	await started(page, `Backlog ${tag}`);

	await page.locator("input[type=file]").setInputFiles(file("rows.csv", rows(60, tag)));

	const letUpload = await hold(page, /\/imports\/[^/]+\/file$/);

	await button(page, "Upload and read the columns").click();
	await expect(button(page, "Stop")).toBeVisible();
	letUpload();
	await expect(button(page, "Read this file into Norn")).toBeVisible();

	const letStage = await hold(page, /\/stage$/);

	await button(page, "Read this file into Norn").click();
	await expect(button(page, "Starting the read…")).toBeDisabled();
	letStage();
	await expect(page.getByRole("heading", { name: "The source has been read" })).toBeVisible({
		timeout: 30_000,
	});

	await button(page, "Decide what becomes what").click();

	const labels = page.locator("section").filter({
		has: page.getByRole("heading", { name: "Labels", exact: true }),
	});

	await expect(labels.getByRole("listitem")).toHaveCount(50);
	await button(page, /^Show 10 more of 10$/).click();
	await expect(labels.getByRole("listitem")).toHaveCount(60);

	await labels.getByRole("button", { name: "Create all remaining" }).click();
	await button(page, "Save what is decided").click();
	await expect(page.getByRole("status").filter({ hasText: /^Saved\./ })).toBeVisible();
	await expect(labels.getByText("all decided")).toBeVisible();

	const creating = button(page, "Create all remaining");

	while ((await creating.count()) > 0) await creating.first().click();

	const skipping = button(page, "Skip all remaining");

	while ((await skipping.count()) > 0) await skipping.first().click();
	await button(page, "Save and see what this would do").click();
	await expect(page.getByRole("heading", { name: "What this import would do" })).toBeVisible();

	const agree = page.getByRole("checkbox");

	if ((await agree.count()) > 0) await agree.click();
	await button(page, "Import this").click();
	await expect(page.getByText("The import finished")).toBeVisible({ timeout: 60_000 });

	await button(page, "Take this import back").click();

	const dialog = page.getByRole("alertdialog");

	await refuse(page, /\/revert$/, 409);
	await dialog.getByRole("button", { name: "Take it back" }).click();
	await expect(dialog.getByRole("alert")).toBeVisible();
	await page.unroute(/\/revert$/);
	await dialog.getByRole("button", { name: "Take it back" }).click();
	await expect(dialog).toBeHidden();
	await expect(page.getByText("This import has been taken back")).toBeVisible({ timeout: 60_000 });
});

test("a refused start keeps what was typed and the form open", async ({ page }) => {
	await page.goto(at("/settings/imports"));
	await page.locator("summary", { hasText: "Start an import" }).click();
	await page.getByLabel("Name this run").fill("Kept name");
	await page.route(/\/settings\/imports\?\/start$/, (route) => route.abort());
	await page.locator("form").getByRole("button", { name: "Start an import" }).click();
	await expect(page.getByText("That did not work")).toBeVisible();
	await expect(page.getByLabel("Name this run")).toHaveValue("Kept name");
	await page.unroute(/\/settings\/imports\?\/start$/);
	await page.locator("form").getByRole("button", { name: "Start an import" }).click();
	await expect(page.getByRole("heading", { name: "Kept name" })).toBeVisible();
});

test("a file above the limit is refused before it is sent, and an upload can be stopped", async ({
	page,
}) => {
	await started(page, "Too much");

	let sent = 0;

	page.on("request", (request) => {
		if (/\/imports\/[^/]+\/file$/.test(request.url())) sent += 1;
	});

	const chooser = page.locator("input[type=file]");

	await chooser.setInputFiles(file("huge.csv", "a".repeat((4 << 20) + 1)));
	await button(page, "Upload and read the columns").click();
	await expect(page.getByText(/This instance takes files up to/)).toBeVisible();
	expect(sent).toBe(0);

	await chooser.setInputFiles(file("rows.csv", rows(2, "stop")));

	const release = await hold(page, /\/imports\/[^/]+\/file$/);

	await button(page, "Upload and read the columns").click();
	await button(page, "Stop").click();
	await expect(button(page, "Upload and read the columns")).toBeEnabled();
	await expect(page.getByText("That did not work")).toHaveCount(0);
	release();
});

test("waiting on a run asks only for the run, and survives a poll that fails", async ({ page }) => {
	await started(page, "Watched");
	await page.locator("input[type=file]").setInputFiles(file("rows.csv", rows(2, "watch")));
	await button(page, "Upload and read the columns").click();
	await expect(button(page, "Read this file into Norn")).toBeVisible();

	const run = /\/v1\/workspaces\/[^/]+\/imports\/[^/]+$/;
	let polls = 0;

	await page.route(run, async (route) => {
		polls += 1;
		if (polls === 1) return route.abort();

		await route.fallback();
	});
	let reloads = 0;

	page.on("request", (request) => {
		if (request.url().includes("__data.json")) reloads += 1;
	});

	await button(page, "Read this file into Norn").click();
	await expect(page.getByRole("heading", { name: "Reading the source" })).toBeVisible();
	await expect(page.getByRole("heading", { name: "The source has been read" })).toBeVisible({
		timeout: 30_000,
	});
	expect(polls).toBeGreaterThan(1);
	await expect.poll(() => reloads).toBe(2);
});

test("what is typed for the next import stays while another one is working", async ({ page }) => {
	await started(page, "Long one");

	const listing = new RegExp(`${at("/settings/imports")}$`);

	await page.route(listing, async (route) => {
		const answer = await route.fetch();
		const body = await answer.text();

		expect(body).toContain('status:"draft"');
		await route.fulfill({
			response: answer,
			body: body.replace('status:"draft"', 'status:"staging"'),
		});
	});
	await page.goto(at("/settings/imports"));
	await page.locator("summary", { hasText: "Start an import" }).click();

	const source = page.getByLabel("Where the backlog is coming from");

	await source.click();
	await page.getByRole("option", { name: "CSV file" }).click();
	await page.getByLabel("Name this run").fill("Typed meanwhile");
	await page.waitForResponse((answer) => answer.url().includes("__data.json"));
	await page.waitForTimeout(500);
	await expect(page.getByLabel("Name this run")).toHaveValue("Typed meanwhile");
	await expect(source).toHaveText(/CSV file/);
});

test("states that share a name are told apart from the keyboard", async ({ page }) => {
	await writeAs(page, "post", "/teams", { key: freshKey("W"), name: "Twin" });
	await started(page, "Same names");
	await page.locator("input[type=file]").setInputFiles(file("rows.csv", rows(2, "twin")));
	await button(page, "Upload and read the columns").click();
	await button(page, "Read this file into Norn").click();
	await button(page, "Decide what becomes what").click({ timeout: 30_000 });

	await page.getByLabel("What to do with Todo", { exact: true }).click();
	await page.getByRole("option", { name: "Use one already here" }).click();
	await page.getByLabel("What Todo becomes", { exact: true }).click();
	await page.getByPlaceholder("Search").fill("Todo");

	const offered = page.getByRole("option", { name: /^Todo/ });

	expect(await offered.count()).toBeGreaterThan(1);
	await expect(page.getByRole("option", { selected: true })).toHaveCount(1);
	await page.keyboard.press("ArrowDown");
	await expect(offered.nth(1)).toHaveAttribute("aria-selected", "true");
	await expect(page.getByRole("option", { selected: true })).toHaveCount(1);
});
