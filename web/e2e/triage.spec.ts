import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { filedByAnother, hold, refuse, type Filed } from "./queues";

const stamp = Date.now().toString().slice(-6);
const titles = ["Alpha", "Bravo", "Charlie", "Delta", "Echo"].map((word) => `${word} report ${stamp}`);

let filed: Filed[] = [];

test.describe.configure({ mode: "serial" });

test.beforeAll(async ({ browser }) => {
	filed = (
		await filedByAnother(browser, "TRI", titles, { triaged: true, assigned: false, labelled: true })
	).issues;
});

function entry(page: Page, index: number) {
	return page.getByRole("main").getByRole("listitem").getByRole("button", { name: titles[index] });
}

function panel(page: Page) {
	return page.getByRole("main").getByRole("dialog");
}

test("accepting from the keyboard moves on before the server answers", async ({ page }) => {
	await page.goto(at("/triage"));
	await expect(entry(page, 0)).toHaveAttribute("data-cursor", "true");

	const release = await hold(page, /\/accept$/);

	await page.keyboard.press("a");
	await expect(panel(page).getByRole("button", { name: `Accept ${filed[0].reference}` })).toBeFocused();
	await page.keyboard.press("Enter");

	await expect(entry(page, 0)).toBeHidden();
	await expect(entry(page, 1)).toHaveAttribute("data-cursor", "true");
	await expect(page).toHaveURL(new RegExp(`${at("/triage")}$`));

	release();

	await expect(page.getByText(`${filed[0].reference} is in Team TRI`)).toBeVisible();
	await expect(entry(page, 0)).toBeHidden();
});

test("a refused decline comes back with its reason and note", async ({ page }) => {
	await page.goto(at("/triage"));
	await refuse(page, /\/decline$/);

	await entry(page, 1).click();
	await page.getByRole("button", { name: "Decline" }).click();
	await panel(page).getByRole("button", { name: "Out of scope" }).click();
	await panel(page).getByRole("textbox").fill("Belongs to the vendor");
	await panel(page).getByRole("button", { name: "Decline" }).click();

	await expect(panel(page).getByRole("alert")).toBeVisible();
	await expect(entry(page, 1)).toHaveAttribute("data-cursor", "true");
	await expect(panel(page).getByRole("textbox")).toHaveValue("Belongs to the vendor");
	await expect(panel(page).getByRole("button", { name: "Out of scope" })).toHaveAttribute(
		"aria-pressed",
		"true"
	);
});

test("the original of a duplicate is found on the server, by reference", async ({ page }) => {
	const original = fixture().issues[3];

	await page.goto(at("/triage"));
	await entry(page, 1).click();
	await page.keyboard.press("m");
	await panel(page).getByRole("button", { name: "Search issues…" }).click();
	await page.getByPlaceholder("Search issues…").fill(original.reference);
	await page.getByRole("option", { name: original.title }).click();
	await panel(page).getByRole("button", { name: `Merge into ${original.reference}` }).click();

	await expect(entry(page, 1)).toBeHidden();
	await expect(page.getByText(`Merged ${filed[1].reference} into ${original.reference}`)).toBeVisible();
});

test("sending on asks first, and offers to leave behind labels that cannot travel", async ({
	page,
}) => {
	await page.goto(at("/triage"));
	await entry(page, 2).click();
	await page.keyboard.press("t");
	await page.getByRole("menuitem", { name: /^BIL/ }).click();

	await panel(page).getByRole("button", { name: `Send ${filed[2].reference}` }).click();
	await expect(panel(page).getByRole("alert")).toContainText("labels belong to this team");
	await expect(entry(page, 2)).toBeVisible();

	await panel(page).getByRole("button", { name: "Send without those labels" }).click();
	await expect(entry(page, 2)).toBeHidden();
	await expect(page.getByText(`Sent ${filed[2].reference} to Billing`)).toBeVisible();
});

test("opening the queue asks for no list of issues to pick from", async ({ page }) => {
	const asked: string[] = [];

	page.on("request", (request) => {
		if (request.url().includes("/issues/query")) asked.push(request.url());
	});

	await page.goto(at("/triage"));
	await expect(entry(page, 3)).toBeVisible();
	expect(asked).toEqual([]);

	await page.keyboard.press("m");
	await panel(page).getByRole("button", { name: "Search issues…" }).click();
	await expect(page.getByRole("option").first()).toBeVisible();
	expect(asked.length).toBeGreaterThan(0);
});
