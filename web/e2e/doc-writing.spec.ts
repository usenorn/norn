import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { filedByAnother, followLink, hold, refuse, undo, writeAs } from "./queues";

type Raised = { id: string };

const saves = /\/v1\/workspaces\/[^/]+\/docs\/[^/]+$/;
const links = /\/docs\/[^/]+\/links/;

function raise(page: Page, title: string): Promise<Raised> {
	return writeAs<Raised>(page, "post", "/docs", {
		title,
		audience: { visibility: "workspace" },
		markdown: "First words.",
	});
}

async function ready(page: Page) {
	await page.locator("#svelte-announcer").waitFor({ state: "attached" });
}

async function write(page: Page, words: string) {
	await page.getByRole("textbox", { name: "Doc text" }).click();
	await page.keyboard.type(words);
}

function lettersOf(stamp: number): string {
	return `D${[...String(stamp).slice(-4)].map((digit) => String.fromCharCode(65 + Number(digit))).join("")}`;
}

test("leaving straight after typing waits for the save and shows the new words", async ({ page }) => {
	const title = `Handover ${Date.now()}`;
	const doc = await raise(page, title);

	await page.goto(at(`/docs/${doc.id}/edit`));
	await ready(page);
	await page.getByRole("textbox", { name: "Title" }).fill(`${title} again`);
	await write(page, " Last words.");

	const release = await hold(page, saves);

	await page.getByRole("link", { name: "Done" }).click();
	await expect(page.getByText("Saving", { exact: true })).toBeVisible();
	await expect(page).toHaveURL(/\/edit$/);
	release();

	await expect(page).toHaveURL(new RegExp(`/docs/${doc.id}$`));
	await expect(page.getByText(/Last words\./)).toBeVisible();
	await expect(page.getByRole("navigation", { name: "Docs" }).getByRole("link", { name: `${title} again` })).toBeVisible();
});

test("leaving with words that would not save asks before throwing them away", async ({ page }) => {
	const doc = await raise(page, `Refused ${Date.now()}`);

	await page.goto(at(`/docs/${doc.id}/edit`));
	await ready(page);
	await refuse(page, saves);
	await write(page, " Precious words.");
	await page.getByRole("link", { name: "Done" }).click();

	const asked = page.getByRole("alertdialog");

	await expect(asked.getByText("Leave without saving?")).toBeVisible();
	await asked.getByRole("button", { name: "Cancel" }).click();
	await expect(page.getByText("Precious words.")).toBeVisible();
	await expect(page).toHaveURL(/\/edit$/);

	await page.getByRole("link", { name: "Done" }).click();
	await asked.getByRole("button", { name: "Leave without saving" }).click();
	await expect(page).toHaveURL(new RegExp(`/docs/${doc.id}$`));
});

test("the doc editor offers no upload it cannot carry out", async ({ page }) => {
	const doc = await raise(page, `Commands ${Date.now()}`);

	await page.goto(at(`/docs/${doc.id}/edit`));
	await ready(page);
	await write(page, " /");
	await expect(page.getByRole("option", { name: /Heading 1/ })).toBeVisible();
	await expect(page.getByRole("option", { name: /Upload a picture/ })).toHaveCount(0);
	await expect(page.getByRole("option", { name: /Attach a file/ })).toHaveCount(0);
});

test("an issue is linked and unlinked at once, and comes back when that is refused", async ({ page, browser }) => {
	const stamp = Date.now();
	const { issues } = await filedByAnother(browser, lettersOf(stamp), [`Linkable ${stamp}`], {
		triaged: false,
		assigned: false,
	});
	const doc = await raise(page, `Links ${stamp}`);
	const row = page.getByRole("link", { name: new RegExp(`Linkable ${stamp}`) });

	await page.goto(at(`/docs/${doc.id}`));
	await ready(page);

	const release = await hold(page, links);

	await page.getByRole("button", { name: "Link an issue" }).click();
	await page.keyboard.type(`Linkable ${stamp}`);
	await page.getByRole("option", { name: new RegExp(`Linkable ${stamp}`) }).click();
	await expect(row).toBeVisible();
	release();

	const remove = page.getByRole("button", { name: `Unlink ${issues[0].reference}` });

	await row.hover();
	await expect(remove).toBeVisible();
	await page.unroute(links);
	await refuse(page, links);
	await remove.click();
	await expect(page.getByRole("alert").filter({ hasText: /./ }).first()).toBeVisible();
	await expect(row).toBeVisible();

	await page.unroute(links);
	await row.hover();
	await remove.click();
	await expect(row).toHaveCount(0);
	await undo(page);
	await expect(row).toBeVisible();
	await page.reload();
	await expect(row).toBeVisible();
});

test("the reader asks who can read a doc only when sharing opens", async ({ page }) => {
	const doc = await raise(page, `Readers ${Date.now()}`);
	const asked: string[] = [];

	page.on("request", (request) => {
		if (request.url().includes("docReaders")) asked.push(request.url());
	});

	await page.goto(at(`/docs/${doc.id}`));
	await ready(page);
	expect(asked).toHaveLength(0);

	await page.getByRole("button", { name: "More for this doc" }).click();
	await page.getByRole("menuitem", { name: "Share" }).click();
	await expect(page.getByRole("list", { name: "People who can read it" })).toBeVisible();
	expect(asked).toHaveLength(1);
});

test("picking an earlier version reads only that version", async ({ page }) => {
	const doc = await raise(page, `Versions ${Date.now()}`);

	await page.goto(at(`/docs/${doc.id}/edit`));
	await ready(page);
	await write(page, " Second words.");
	await expect(page.getByText("Saved", { exact: true })).toBeVisible();
	await page.goto(at(`/docs/${doc.id}/history`));
	await ready(page);
	await expect(page.getByText("Version 2", { exact: true })).toBeVisible();
	await page.getByRole("link", { name: /Started the doc/ }).click();
	await expect(page.getByText("Version 1", { exact: true })).toBeVisible();
	await page.getByRole("list", { name: "Versions" }).getByRole("link").first().click();
	await expect(page.getByText("Version 2", { exact: true })).toBeVisible();
	await expect(page.getByText(/Second words\./)).toBeVisible();
});

test("words typed while a save is running are saved without touching anything else", async ({ page }) => {
	const doc = await raise(page, `Mid-save ${Date.now()}`);
	const release = await hold(page, saves);
	const bodies: string[] = [];

	page.on("request", (request) => {
		if (request.method() === "PATCH") bodies.push(request.postData() ?? "");
	});

	await page.goto(at(`/docs/${doc.id}/edit`));
	await ready(page);
	await write(page, "Before the save. ");
	await expect.poll(() => bodies.length).toBe(1);
	await page.keyboard.type("During the save. ");
	release();

	await expect.poll(() => bodies.length).toBeGreaterThan(1);
	expect(bodies.at(-1)).toContain("During the save.");
	await expect(page.getByText("Saved", { exact: true })).toBeVisible();
	await expect
		.poll(async () => {
			const kept = await page.request.get(`/v1/workspaces/${fixture().workspaceId}/docs/${doc.id}`);

			return ((await kept.json()) as { markdown: string }).markdown;
		})
		.toContain("During the save.");
});

test("undoing an unlink after opening another doc links the first one again", async ({ page }) => {
	const first = await raise(page, `Linked ${Date.now()}`);
	const second = await raise(page, `Unrelated ${Date.now()}`);
	const { id, reference } = fixture().issues[0];

	await writeAs(page, "post", `/docs/${first.id}/links`, { issueId: id });
	await page.goto(at(`/docs/${first.id}`));
	await ready(page);
	await page.getByRole("button", { name: `Unlink ${reference}` }).focus();
	await page.keyboard.press("Enter");
	await expect(page.getByRole("button", { name: "Link an issue" })).toBeFocused();

	const again = page.getByRole("region", { name: /Notifications/ }).getByRole("button", { name: "Undo" });

	await expect(again).toBeVisible();
	await followLink(page, at(`/docs/${second.id}`));
	await expect(page.getByRole("heading", { name: /^Unrelated/ }).first()).toBeVisible();

	const sent = page.waitForRequest(
		(request) => request.method() === "POST" && links.test(new URL(request.url()).pathname + "/")
	);

	await again.click();
	expect((await sent).url()).toContain(first.id);
	await expect(page.getByRole("button", { name: /^Unlink / })).toHaveCount(0);
});

test("a new doc whose submission never lands gives its title back", async ({ page }) => {
	await page.goto(at("/docs/new"));
	await ready(page);

	const title = page.getByRole("textbox", { name: "Title" });

	await title.fill("Kept through a dropped connection");
	await page.route(/\/docs\/new/, (route) =>
		route.request().method() === "POST" ? route.abort("connectionfailed") : route.fallback()
	);
	await page.getByRole("button", { name: "Create doc" }).click();
	await expect(page.getByText("Couldn’t reach the server")).toBeVisible();
	await expect(title).toBeEnabled();
	await expect(title).toHaveValue("Kept through a dropped connection");

	await page.unroute(/\/docs\/new/);
	await page.getByRole("button", { name: "Create doc" }).click();
	await expect(page).toHaveURL(/\/edit$/);
});
