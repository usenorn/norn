import { expect, test, type Page } from "@playwright/test";
import { expectBoardLive, moveCard } from "./board";
import { at, fixture } from "./fixture";
import { freshKey } from "./queues";

const flat = () => at(`/teams/${fixture().teamKey}/issues?layout=list&group=none&tab=all`);

function select(page: Page, reference: string) {
	return page.getByRole("checkbox", { name: `Select ${reference}`, exact: true });
}

test("a running bulk change holds further ones back, and its result leaves a new selection alone", async ({
	page,
}) => {
	const [first, second] = fixture().issues;
	let finished = false;
	let asked = 0;

	const answer = () => ({
		status: 200,
		contentType: "application/json",
		body: JSON.stringify({
			id: "bulk-held",
			status: finished ? "complete" : "running",
			processed: finished ? 1 : 0,
			expected: 1,
			outcomes: finished
				? [{ issueId: first.id, reference: first.reference, outcome: "applied" }]
				: [],
		}),
	});

	await page.route("**/v1/workspaces/*/issues/bulk", (route) => {
		asked += 1;

		return route.fulfill(answer());
	});
	await page.route("**/v1/workspaces/*/bulk-actions/*", (route) => route.fulfill(answer()));

	await page.goto(flat());
	await page.waitForLoadState("networkidle");

	await select(page, first.reference).click();
	await page.getByRole("button", { name: "Set status" }).click();
	await page.getByRole("option").first().click();
	await expect(page.getByText("Working through the selection")).toBeVisible();
	await expect(page.getByRole("button", { name: "Set status" })).toBeDisabled();

	await page.keyboard.press("2");
	await expect(page.getByText(/last change is still being applied/)).toBeVisible();
	expect(asked).toBe(1);

	await select(page, second.reference).click();
	finished = true;

	await expect(page.getByText("1 issue changed")).toBeVisible();
	await expect(page.getByText("1 selected")).toBeVisible();
	await expect(select(page, second.reference)).toBeChecked();

	await page.getByRole("alert").getByRole("button").last().click();
	await expect(page.getByText("1 issue changed")).toHaveCount(0);
	await expect(page.getByText("1 selected")).toBeVisible();
});

test("a bulk status set by key says why it was refused", async ({ page }) => {
	const [first] = fixture().issues;

	await page.route("**/v1/workspaces/*/issues/bulk", (route) => route.abort());
	await page.goto(flat());
	await page.waitForLoadState("networkidle");

	await expect(page.getByRole("button", { name: /^Load \d+ more/ })).toHaveCount(0);

	await select(page, first.reference).click();
	await page.keyboard.press("2");

	await expect(page.getByText(/could not tell whether that went through/)).toBeVisible();
});

test("only the newest change of a property can be put back", async ({ page }) => {
	const issue = fixture().issues[2];

	await page.goto(flat());
	await page.waitForLoadState("networkidle");

	const status = page.getByRole("button", { name: `Change status on ${issue.reference}`, exact: true });
	const undo = page.getByRole("button", { name: "Undo" });

	await status.click();
	await page.getByRole("option", { name: "In progress", exact: true }).click();
	await expect(page.getByText(`Moved ${issue.reference} to In progress`)).toBeVisible();

	await status.click();
	await page.getByRole("option", { name: "Done", exact: true }).click();
	await expect(page.getByText(`Moved ${issue.reference} to Done`)).toBeVisible();
	await expect(page.getByText(`Moved ${issue.reference} to In progress`)).toHaveCount(0);
	await expect(undo).toHaveCount(1);

	await undo.click();
	await expect(page.getByText(`Put ${issue.reference} back`)).toBeVisible();
	await expect(status.getByRole("img")).toHaveAttribute("aria-label", "In progress");
});

test("a card dropped on another team's status says why it stayed", async ({ page }) => {
	const held = fixture();
	const card = held.issues[1];
	const origin = new URL(test.info().project.use.baseURL ?? "").origin;
	const key = freshKey("O");
	const added = await page.request.post(`/v1/workspaces/${held.workspaceId}/teams`, {
		headers: { origin },
		data: { key, name: `Operations ${key}` },
	});

	expect(added.ok()).toBe(true);

	await page.goto(at("/issues?layout=board&group=state&empty=1"));
	await expect(page.locator(`[data-issue="${card.id}"]`)).toBeVisible();
	await expectBoardLive(page);

	const elsewhere = await page
		.getByRole("group", { name: new RegExp(`Operations ${key}`) })
		.first()
		.getAttribute("aria-label");

	await moveCard(page, card.id, elsewhere ?? "");
	await expect(page.getByText(`${card.reference} belongs to Billing`)).toBeVisible();
});

test.describe("on a narrow touch screen", () => {
	test.use({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true });

	test("rows can be selected without a pointer that hovers", async ({ page }) => {
		const [first] = fixture().issues;

		await page.goto(flat());
		await page.waitForLoadState("networkidle");

		await select(page, first.reference).tap();
		await expect(page.getByText("1 selected")).toBeVisible();
		await page.screenshot({ path: test.info().outputPath("selected.png") });

		expect(
			await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
		).toBeLessThanOrEqual(0);
	});
});

test("the assignee picker finds people by email and names them on the row", async ({ page }) => {
	const held = fixture();
	const issue = held.issues[3];

	await page.goto(flat());
	await page.waitForLoadState("networkidle");

	const assignee = page.getByRole("button", { name: `Change assignee on ${issue.reference}`, exact: true });

	await assignee.click();
	await page.getByPlaceholder("Assign to…").fill(held.ordinary.email);
	await page.getByRole("option", { name: held.ordinary.displayName }).click();

	await expect(page.getByText(`Assigned ${issue.reference} to ${held.ordinary.displayName}`)).toBeVisible();
	await page.reload();
	await expect(page.locator(`[data-issue="${issue.id}"]`).getByTitle(held.ordinary.displayName)).toBeVisible();
});
